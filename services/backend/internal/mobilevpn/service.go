package mobilevpn

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"bindnet/backend/internal/pairing"
	"bindnet/backend/internal/vpn"
)

const (
	// Depois de uma recusa o celular so volta a incomodar o dono passado isto.
	retryAfterDenial = 10 * time.Minute
	// De quanto em quanto tempo um canal aberto volta a provar que pode existir.
	recheckInterval = 10 * time.Second
)

var countryPattern = regexp.MustCompile(`^[A-Z]{2}$`)

// errTooSoon: pedido repetido logo a seguir a uma recusa.
var errTooSoon = errors.New("o dono recusou há pouco; volte a pedir daqui a uns minutos")

// Service guarda as permissoes e os canais abertos (no maximo um por celular).
type Service struct {
	db       *sql.DB
	pairings *pairing.Service
	egress   *vpn.Egress

	mu       sync.Mutex
	channels map[string]*channel
}

type channel struct{ close func() }

func NewService(db *sql.DB, pairings *pairing.Service, egress *vpn.Egress) *Service {
	return &Service{db: db, pairings: pairings, egress: egress, channels: map[string]*channel{}}
}

// Request regista o pedido do celular, ou muda o pais se ja estiver permitido.
func (s *Service) Request(ctx context.Context, p pairing.Pairing, country string) (Grant, error) {
	country = strings.ToUpper(strings.TrimSpace(country))
	if country != "" && !countryPattern.MatchString(country) {
		return Grant{}, errors.New("país inválido")
	}
	grant, err := loadGrant(ctx, s.db, p.ID)
	if err != nil {
		return grant, err
	}
	now := time.Now()
	if grant.State == StateDenied && grant.DecidedAt != nil && now.Sub(*grant.DecidedAt) < retryAfterDenial {
		return grant, errTooSoon
	}
	asking := grant.State == StateNone || grant.State == StateDenied
	changed := grant.Country != country
	grant.Country = country
	if asking {
		grant.State, grant.RequestedAt, grant.DecidedAt = StateRequested, &now, nil
	}
	if err := saveGrant(ctx, s.db, grant); err != nil {
		return grant, err
	}
	if asking {
		s.pairings.Notify("🛡️ Pedido de VPN", p.PeerName+" quer usar a internet pela VPN deste servidor. Decida em Bindnets › "+p.PeerName+".", true)
	}
	if changed && grant.Policy == nil {
		s.drop(p.ID) // o celular volta a ligar ja com o pais novo
	}
	return grant, nil
}

// Decide aplica a decisao do dono; policy nil deixa o celular escolher o pais.
func (s *Service) Decide(ctx context.Context, id string, allow bool, policy *vpn.Policy) (Grant, error) {
	grant, err := loadGrant(ctx, s.db, id)
	if err != nil {
		return grant, err
	}
	if allow && policy != nil {
		clean, err := policy.Normalize()
		if err != nil {
			return grant, err
		}
		if !clean.UsesVPN() {
			return grant, errors.New("escolha por onde sai a VPN")
		}
		policy = &clean
	}
	now := time.Now()
	grant.State, grant.DecidedAt = StateDenied, &now
	if allow {
		grant.State, grant.Policy = StateAllowed, policy
	}
	if err := saveGrant(ctx, s.db, grant); err != nil {
		return grant, err
	}
	s.drop(id)
	return grant, nil
}

func (s *Service) allowed(ctx context.Context, id string) bool {
	if _, live := s.pairings.MobileLive(ctx, id); !live {
		return false
	}
	grant, err := loadGrant(ctx, s.db, id)
	return err == nil && grant.State == StateAllowed
}

func (s *Service) connected(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.channels[id] != nil
}

func (s *Service) drop(id string) {
	s.mu.Lock()
	open := s.channels[id]
	s.mu.Unlock()
	if open != nil {
		open.close()
	}
}

// relay liga o celular ao vpn-egress ate um dos lados fechar ou a permissao
// acabar. Uma ligacao nova do mesmo celular substitui a anterior.
func (s *Service) relay(w http.ResponseWriter, p pairing.Pairing, upstream io.ReadWriteCloser) {
	defer upstream.Close()
	rc := http.NewResponseController(w)
	conn, buffered, err := rc.Hijack()
	if err != nil {
		log.Printf("[backend] vpn do celular %s: %v", p.PeerName, err)
		return
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Time{})
	if _, err := io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: "+vpn.MobileUpgrade+"\r\nConnection: Upgrade\r\n\r\n"); err != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	mine := &channel{close: cancel}
	s.mu.Lock()
	previous := s.channels[p.ID]
	s.channels[p.ID] = mine
	s.mu.Unlock()
	if previous != nil {
		previous.close()
	}
	defer func() {
		s.mu.Lock()
		if s.channels[p.ID] == mine {
			delete(s.channels, p.ID)
		}
		s.mu.Unlock()
	}()
	go func() { _, _ = io.Copy(upstream, buffered.Reader); cancel() }()
	go func() { _, _ = io.Copy(conn, upstream); cancel() }()
	ticker := time.NewTicker(recheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !s.allowed(ctx, p.ID) {
				return
			}
		}
	}
}

package pairing

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"bindnet/backend/internal/dns"
	"bindnet/backend/internal/platform/config"
)

// Identity e o que este no envia sobre si no pedido e na aceitacao.
type Identity struct {
	Fingerprint  string
	NodeName     string
	Gateway      string
	CA           string
	DiscoverPort string
	// Visible: localizacao ligada; desligada, os pedidos nao anunciam os
	// enderecos de rede deste no (o outro usa o endereco de onde o pedido veio).
	Visible bool
}

// Service gere os emparelhamentos deste no.
type Service struct {
	db        *sql.DB
	caPEM     string
	panelPort string
	onChange  func()
	mu        sync.Mutex
	auth      authCache
	modes     modeCache
	locate    Locator
	// locatePhones procura celulares a espera de emparelhar.
	locatePhones Locator
	reach        reachState
	notifier     Notifier
	ssh          sshRuntime
	catalog      Catalog
	signLeaf     LeafSigner
}

// NewService monta o servico; onChange e chamado quando um emparelhamento
// muda de forma que afeta tuneis e acessos (ex.: reconciliar os tuneis).
func NewService(db *sql.DB, caPEM string, onChange func()) *Service {
	return &Service{db: db, caPEM: caPEM, panelPort: directPort, onChange: onChange, auth: newAuthCache()}
}

func (s *Service) changed() {
	s.auth.clear()
	if s.onChange != nil {
		go s.onChange()
	}
}

func (s *Service) identity(ctx context.Context) (Identity, error) {
	identity := Identity{CA: s.caPEM, DiscoverPort: config.Getenv("DISCOVER_PORT", "8531")}
	if err := s.db.QueryRowContext(ctx, `SELECT fingerprint FROM discover_node_identity WHERE id = 1`).Scan(&identity.Fingerprint); err != nil {
		return identity, fmt.Errorf("identidade deste Bindnet ainda não criada pelo dns-provider: %w", err)
	}
	settings, err := dns.HostDNSConfig(ctx, s.db)
	if err != nil {
		return identity, err
	}
	identity.Visible = settings[dns.KeyVisible] != "false"
	identity.NodeName = strings.TrimSpace(settings[dns.KeyNodeName])
	if identity.NodeName == "" {
		identity.NodeName, _ = os.Hostname()
	}
	err = s.db.QueryRowContext(ctx, `SELECT public_url FROM mesh_gateway WHERE id = 1`).Scan(&identity.Gateway)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return identity, err
	}
	identity.Gateway = normalizeGateway(identity.Gateway)
	return identity, nil
}

// identity responde so com o que ja e publico na descoberta (nome e
// fingerprint): serve ao outro lado para confirmar quem esta num canal antes
// de dar um emparelhamento por terminado.
func (s *Service) publicIdentity(ctx context.Context) (identityMessage, bool) {
	me, err := s.identity(ctx)
	return identityMessage{Fingerprint: me.Fingerprint, NodeName: me.NodeName}, err == nil
}

// List devolve os emparelhamentos com o estado real.
func (s *Service) List(ctx context.Context) ([]Public, error) {
	pairings, err := listPairings(ctx, s.db)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	views := make([]Public, len(pairings))
	for i, p := range pairings {
		views[i] = p.Public(now)
	}
	return views, nil
}

// Live devolve os emparelhamentos ativos e dentro da validade.
func (s *Service) Live(ctx context.Context) ([]Pairing, error) {
	pairings, err := listPairings(ctx, s.db)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	var live []Pairing
	for _, p := range pairings {
		if p.Live(now) {
			live = append(live, p)
		}
	}
	return live, nil
}

func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// Terms e o que um lado decide ao emitir ou aceitar.
type Terms struct {
	OfferEnabled  bool     `json:"offerEnabled"`
	OfferServices []string `json:"offerServices"`
	// OfferAll (so celulares): tudo o que este computador resolve.
	OfferAll bool `json:"offerAll"`
	// OfferReshare: servicos da oferta que o outro pode repartilhar (saltos).
	OfferReshare []string   `json:"offerReshare"`
	Consume      bool       `json:"consume"`
	ExpiresAt    *time.Time `json:"expiresAt,omitempty"`
	// OfferExpiresAt: validade so dos servicos oferecidos.
	OfferExpiresAt *time.Time `json:"offerExpiresAt,omitempty"`
}

func (t *Terms) validate() error {
	services, err := cleanServices(t.OfferServices)
	if err != nil {
		return err
	}
	if !t.OfferEnabled {
		t.OfferAll = false
	}
	if !t.OfferEnabled || t.OfferAll {
		services = []string{}
	}
	reshare, err := cleanReshare(t.OfferReshare, services)
	if err != nil {
		return err
	}
	if t.OfferEnabled && !t.OfferAll && len(services) == 0 {
		return errors.New("escolha pelo menos um serviço exposto para oferecer")
	}
	// Sem servicos em nenhum sentido, o emparelhamento serve so para as sessoes
	// de controle e de ecra externo.
	if !t.OfferEnabled {
		t.OfferExpiresAt = nil
	}
	if t.OfferExpiresAt != nil && !t.OfferExpiresAt.After(time.Now()) {
		return errors.New("a validade dos serviços tem de ficar no futuro")
	}
	if t.ExpiresAt != nil && !t.ExpiresAt.After(time.Now()) {
		return errors.New("a validade tem de ficar no futuro")
	}
	t.OfferServices, t.OfferReshare = services, reshare
	return nil
}

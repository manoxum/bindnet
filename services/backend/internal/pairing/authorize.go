package pairing

import (
	"context"
	"crypto/subtle"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// O nginx pergunta aqui (auth_request) se um pedido a um servico exposto
// na malha, ou ao gateway, pode passar. Passa quando:
//   - vem deste proprio computador (o browser local, o gateway deste no a
//     reencaminhar para o site exposto, conectores locais como o Pangolin);
//     pedidos que entraram pelo gateway nunca contam como locais;
//   - traz o token de um emparelhamento ativo, dentro da validade, que
//     oferece esse nome ao outro no.
// Os vizinhos na mesma rede, sem emparelhamento, ficam de fora.

// hostFromNginx e o IP do computador na ponte "proxy": e por ele que o
// nginx ve os pedidos do browser local.
const hostFromNginx = "10.91.0.1"

const (
	headerOriginalHost = "X-Original-Host"
	headerOriginalIP   = "X-Original-IP"
	headerViaGateway   = "X-Bindnet-Via-Gateway"
	authCacheTTL       = 10 * time.Second
)

type authEntry struct {
	allowed bool
	until   time.Time
}

type authCache struct {
	mu      sync.Mutex
	entries map[string]authEntry
}

func newAuthCache() authCache { return authCache{entries: map[string]authEntry{}} }

func (c *authCache) get(key string, now time.Time) (bool, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok || now.After(entry.until) {
		return false, false
	}
	return entry.allowed, true
}

func (c *authCache) put(key string, allowed bool, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.entries) > 4096 {
		c.entries = map[string]authEntry{}
	}
	c.entries[key] = authEntry{allowed: allowed, until: now.Add(authCacheTTL)}
}

func (c *authCache) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = map[string]authEntry{}
}

var ownIPs struct {
	mu    sync.Mutex
	set   map[string]bool
	until time.Time
}

// isHostOwn e hostOwnIP (trocavel nos testes, onde os dois nos correm no
// mesmo computador).
var isHostOwn = hostOwnIP

// hostOwnIP informa se ip e deste computador (o backend corre na rede do
// host: as interfaces incluem as pontes Docker por onde o nginx ve os
// pedidos locais).
func hostOwnIP(ip net.IP) bool {
	if ip.IsLoopback() {
		return true
	}
	ownIPs.mu.Lock()
	defer ownIPs.mu.Unlock()
	if time.Now().After(ownIPs.until) {
		ownIPs.set = map[string]bool{hostFromNginx: true}
		if info, ok := lookupHost(context.Background(), ""); ok {
			for _, address := range info.Addresses {
				ownIPs.set[address] = true
			}
		}
		if addresses, err := net.InterfaceAddrs(); err == nil {
			for _, address := range addresses {
				if network, ok := address.(*net.IPNet); ok {
					ownIPs.set[network.IP.String()] = true
				}
			}
		}
		ownIPs.until = time.Now().Add(30 * time.Second)
	}
	return ownIPs.set[ip.String()]
}

// authorize decide um pedido do nginx.
func (s *Service) authorize(ctx context.Context, r *http.Request) bool {
	host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(r.Header.Get(headerOriginalHost)), "."))
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if r.Header.Get(headerViaGateway) == "" {
		if ip := net.ParseIP(strings.TrimSpace(r.Header.Get(headerOriginalIP))); ip != nil && isHostOwn(ip) {
			return true
		}
	}
	// Malha sem envio (so a receber, ou desligada): os outros Bindnets
	// deixam de usar os servicos deste no, mesmo com emparelhamento valido.
	if !s.meshMode(ctx).CanSend() {
		return false
	}
	token := strings.TrimSpace(r.Header.Get(HeaderToken))
	id, _, ok := strings.Cut(token, ".")
	if !ok || host == "" || !uuidPattern.MatchString(id) {
		return false
	}
	now := time.Now()
	key := token + "|" + host
	if allowed, ok := s.auth.get(key, now); ok {
		return allowed
	}
	allowed := false
	if p, err := getPairing(ctx, s.db, id); err == nil && p.Live(now) && p.SharedKey != "" {
		allowed = subtle.ConstantTimeCompare([]byte(Token(p.ID, p.SharedKey)), []byte(token)) == 1 && s.offers(ctx, p, host)
	}
	s.auth.put(key, allowed, now)
	return allowed
}

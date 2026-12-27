package access

import (
	"context"
	"crypto/subtle"
	"net"
	"net/http"
	"strings"
	"time"

	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/signing"
	"bindnet/backend/internal/pairing/store"
)

// O nginx pergunta aqui (auth_request) se um pedido a um servico exposto
// na malha, ou ao gateway, pode passar. Passa quando:
//   - vem deste proprio computador (o browser local, o gateway deste no a
//     reencaminhar para o site exposto, conectores locais como o Pangolin);
//     pedidos que entraram pelo gateway nunca contam como locais;
//   - traz o token de um emparelhamento ativo, dentro da validade, que
//     oferece esse nome ao outro no.
// Os vizinhos na mesma rede, sem emparelhamento, ficam de fora.

const (
	headerOriginalHost = "X-Original-Host"
	headerOriginalIP   = "X-Original-IP"
	headerViaGateway   = "X-Bindnet-Via-Gateway"
)

// authorize decide um pedido do nginx.
func (s *Gate) Authorize(ctx context.Context, r *http.Request) bool {
	host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(r.Header.Get(headerOriginalHost)), "."))
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if r.Header.Get(headerViaGateway) == "" {
		if ip := net.ParseIP(strings.TrimSpace(r.Header.Get(headerOriginalIP))); ip != nil && netaddr.IsHostOwn(ip) {
			return true
		}
	}
	// Malha sem envio (so a receber, ou desligada): os outros Bindnets
	// deixam de usar os servicos deste no, mesmo com emparelhamento valido.
	if !s.MeshMode(ctx).CanSend() {
		return false
	}
	token := strings.TrimSpace(r.Header.Get(signing.HeaderToken))
	id, _, ok := strings.Cut(token, ".")
	if !ok || host == "" || !protocol.UUIDPattern.MatchString(id) {
		return false
	}
	now := time.Now()
	key := token + "|" + host
	if allowed, ok := s.Auth.Get(key, now); ok {
		return allowed
	}
	allowed := false
	if p, err := store.Get(ctx, s.DB, id); err == nil && p.Live(now) && p.SharedKey != "" {
		allowed = subtle.ConstantTimeCompare([]byte(signing.Token(p.ID, p.SharedKey)), []byte(token)) == 1 && s.Offers(ctx, p, host)
	}
	s.Auth.Put(key, allowed, now)
	return allowed
}

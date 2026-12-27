package meshssh

import (
	"fmt"
	"net/http"
	"time"

	"bindnet/backend/internal/pairing/meshssh/records"
	"bindnet/backend/internal/pairing/model"
)

// awaitApproval avisa o dono e espera a decisao; responde ao pedido e devolve
// false se foi negado, expirou ou o outro desistiu.
func (s *SSH) awaitApproval(w http.ResponseWriter, r *http.Request, p model.Pairing, cfg records.SSHPeer, requestID int64, decision <-chan bool) bool {
	ctx := r.Context()
	s.Emit("🔐 Pedido de acesso SSH", fmt.Sprintf("%s quer abrir uma sessão SSH neste computador como %s. Aprove ou negue em Bindnets › %s (60 s).", p.PeerName, cfg.HostUser, p.PeerName), true)
	select {
	case approved := <-decision:
		if !approved {
			records.SetRequest(ctx, s.DB, requestID, "denied", "painel")
			http.Error(w, "acesso negado pelo dono", http.StatusForbidden)
			return false
		}
	case <-time.After(sshApprovalWait):
		records.SetRequest(ctx, s.DB, requestID, "expired", "")
		s.Emit("⌛ Pedido SSH expirou", fmt.Sprintf("Ninguém respondeu ao pedido de %s a tempo.", p.PeerName), false)
		http.Error(w, "sem resposta do dono a tempo", http.StatusRequestTimeout)
		return false
	case <-ctx.Done():
		records.SetRequest(ctx, s.DB, requestID, "expired", "")
		return false
	}
	return true
}

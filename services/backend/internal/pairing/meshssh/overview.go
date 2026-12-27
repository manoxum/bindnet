package meshssh

import (
	"net/http"

	"bindnet/backend/internal/pairing/meshssh/gateway"
	"bindnet/backend/internal/pairing/meshssh/records"
	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/respond"
	"bindnet/backend/internal/pairing/store"
)

// overview devolve a configuracao, os pedidos recentes e a chave do gateway.
func (s *SSH) overview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	pairings, err := store.List(ctx, s.DB)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	configured, err := records.ListPeers(ctx, s.DB)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	byID := map[string]records.SSHPeer{}
	for _, item := range configured {
		byID[item.PairingID] = item
	}
	peers := []sshView{}
	for _, p := range pairings {
		if p.State != model.StateActive {
			continue
		}
		item, ok := byID[p.ID]
		if !ok {
			item = records.SSHPeer{PairingID: p.ID, Target: records.DefaultTarget}
		}
		item.Listening = s.forwardListening(p.ID)
		peers = append(peers, sshView{SSHPeer: item, PeerName: p.PeerName})
	}
	requests, err := records.ListRequests(ctx, s.DB)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_, clientKey, err := records.Keys(ctx, s.DB)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	line, _ := gateway.AuthorizedKeyLine(clientKey)
	respond.JSON(w, http.StatusOK, map[string]any{"peers": peers, "requests": requests, "gatewayKey": line})
}

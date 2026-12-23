package pairing

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// defaultSSHUser sugere o utilizador dedicado do no: bn-<nome>.
func defaultSSHUser(peerName string) string {
	slug := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(peerName), "-"), "-")
	if slug == "" {
		slug = "no"
	}
	name := "bn-" + slug
	if len(name) > 32 {
		name = strings.TrimRight(name[:32], "-")
	}
	return name
}

type sshView struct {
	SSHPeer
	PeerName string `json:"peerName"`
}

func registerSSHRoutes(mux *http.ServeMux, admin *auth.Administrator, s *Service, aud *audit.Client) {
	record := func(r *http.Request, event, id string) {
		user, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), event, user, map[string]any{"section": "mesh-ssh", "id": id})
	}
	// Peer -> dono: abrir uma ligacao SSH (assinado, com Upgrade).
	mux.HandleFunc("GET /api/mesh/pairing/{id}/ssh", func(w http.ResponseWriter, r *http.Request) {
		s.serveSSH(w, r, r.PathValue("id"))
	})
	mux.HandleFunc("GET /api/mesh/ssh", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		pairings, err := listPairings(ctx, s.db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		configured, err := listSSHPeers(ctx, s.db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		byID := map[string]SSHPeer{}
		for _, item := range configured {
			byID[item.PairingID] = item
		}
		peers := []sshView{}
		for _, p := range pairings {
			if p.State != StateActive {
				continue
			}
			item, ok := byID[p.ID]
			if !ok {
				item = SSHPeer{PairingID: p.ID, Target: defaultSSHTarget}
			}
			item.Listening = s.forwardListening(p.ID)
			peers = append(peers, sshView{SSHPeer: item, PeerName: p.PeerName})
		}
		requests, err := listSSHRequests(ctx, s.db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, clientKey, err := sshKeys(ctx, s.db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		line, _ := authorizedKeyLine(clientKey)
		writeJSON(w, http.StatusOK, map[string]any{"peers": peers, "requests": requests, "gatewayKey": line})
	}))
	mux.HandleFunc("GET /api/mesh/ssh/host-users", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		users, available := listHostUsers()
		if users == nil {
			users = []HostUser{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"available": available, "users": users})
	}))
	mux.HandleFunc("PUT /api/mesh/pairings/{id}/ssh", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Offer       bool   `json:"offer"`
			Trusted     bool   `json:"trusted"`
			Target      string `json:"target"`
			HostUser    string `json:"hostUser"`
			StartDir    string `json:"startDir"`
			Username    string `json:"username"`
			ForwardPort int    `json:"forwardPort"`
			NewPassword bool   `json:"newPassword"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&input); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		ctx := r.Context()
		p, err := getPairing(ctx, s.db, r.PathValue("id"))
		if err != nil || p.State != StateActive {
			http.Error(w, "emparelhamento ativo desconhecido", http.StatusNotFound)
			return
		}
		item, err := getSSHPeer(ctx, s.db, p.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		item.Offer, item.Trusted = input.Offer, input.Trusted && input.Offer
		item.HostUser, item.StartDir = strings.TrimSpace(input.HostUser), strings.TrimSpace(input.StartDir)
		if target := strings.TrimSpace(input.Target); target != "" {
			item.Target = target
		}
		if item.Username = strings.TrimSpace(input.Username); item.Username == "" {
			item.Username = defaultSSHUser(p.PeerName)
		}
		if input.ForwardPort < 0 || input.ForwardPort > 65535 || (input.ForwardPort > 0 && input.ForwardPort < 1024) {
			http.Error(w, "porta local inválida (1024 a 65535, ou 0 para fechar)", http.StatusBadRequest)
			return
		}
		item.ForwardPort = input.ForwardPort
		if err := validateSSHAccount(item); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if item.Offer {
			if known, exists := hostUserExists(item.HostUser); known && !exists {
				http.Error(w, "o utilizador "+item.HostUser+" não existe no host (ou não tem sessão de login)", http.StatusBadRequest)
				return
			}
		}
		password := ""
		if item.Offer && (input.NewPassword || item.PasswordHash == "") {
			if password, err = newSSHPassword(); err == nil {
				item.PasswordHash, err = hashSSHPassword(password)
			}
			if err != nil {
				http.Error(w, "não foi possível gerar a senha", http.StatusInternalServerError)
				return
			}
		}
		if !item.Offer {
			item.PasswordHash = "" // desligar apaga a credencial
		}
		item.HasPassword = item.PasswordHash != ""
		if item.ForwardPort > 0 {
			if err := s.openForward(p.ID, item.ForwardPort); err != nil {
				http.Error(w, "não foi possível abrir a porta local "+strconv.Itoa(item.ForwardPort)+": "+err.Error(), http.StatusConflict)
				return
			}
		} else {
			s.closeForward(p.ID)
		}
		if err := saveSSHPeer(ctx, s.db, item); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		item.Listening = s.forwardListening(p.ID)
		record(r, "mesh_ssh_updated", p.ID)
		// A senha so sai aqui, uma vez: o Bindnet guarda apenas o hash.
		writeJSON(w, http.StatusOK, map[string]any{"peer": sshView{SSHPeer: item, PeerName: p.PeerName}, "password": password})
	}))
	mux.HandleFunc("POST /api/mesh/ssh/requests/{id}/decision", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		var input struct {
			Approve bool `json:"approve"`
		}
		if err != nil || json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&input) != nil {
			http.Error(w, "pedido inválido", http.StatusBadRequest)
			return
		}
		if err := s.DecideSSH(id, input.Approve); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		record(r, "mesh_ssh_decided", r.PathValue("id"))
		w.WriteHeader(http.StatusNoContent)
	}))
}

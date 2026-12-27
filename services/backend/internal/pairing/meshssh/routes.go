package meshssh

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/pairing/meshssh/gateway"
	"bindnet/backend/internal/pairing/meshssh/records"
	"bindnet/backend/internal/pairing/respond"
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
	records.SSHPeer
	PeerName string `json:"peerName"`
}

// RegisterRoutes regista as rotas do SSH pela malha.
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, s *SSH, aud *audit.Client) {
	record := func(r *http.Request, event, id string) {
		user, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), event, user, map[string]any{"section": "mesh-ssh", "id": id})
	}
	// Peer -> dono: abrir uma ligacao SSH (assinado, com Upgrade).
	mux.HandleFunc("GET /api/mesh/pairing/{id}/ssh", func(w http.ResponseWriter, r *http.Request) {
		s.serveSSH(w, r, r.PathValue("id"))
	})
	mux.HandleFunc("GET /api/mesh/ssh", auth.RequireSession(admin, s.overview))
	mux.HandleFunc("GET /api/mesh/ssh/host-users", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		users, available := gateway.ListHostUsers()
		if users == nil {
			users = []gateway.HostUser{}
		}
		respond.JSON(w, http.StatusOK, map[string]any{"available": available, "users": users})
	}))
	mux.HandleFunc("PUT /api/mesh/pairings/{id}/ssh", auth.RequireSession(admin, s.configure(record)))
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

package pairing

import (
	"encoding/json"
	"errors"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, ErrConflict):
		http.Error(w, err.Error(), http.StatusConflict)
	default:
		var refused *peerError
		if errors.As(err, &refused) {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
}

// RegisterRoutes regista a API do painel (com sessao) e a API entre nos
// (publica, em /api/mesh/pairing/*, tambem servida pelo gateway em
// /_bindnet/pairing/*).
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, s *Service, aud *audit.Client) {
	record := func(r *http.Request, event, id string) {
		user, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), event, user, map[string]any{"section": "mesh-pairing", "id": id})
	}
	registerSSHRoutes(mux, admin, s, aud)
	mux.HandleFunc("GET /api/mesh/pairings", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		views, err := s.List(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, views)
	}))
	mux.HandleFunc("POST /api/mesh/pairings", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Address  string   `json:"address"`
			Channels []string `json:"channels"`
			Terms
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&input); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		p, err := s.Issue(r.Context(), input.Address, input.Channels, input.Terms)
		if err != nil {
			writeError(w, err)
			return
		}
		record(r, "mesh_pairing_requested", p.ID)
		writeJSON(w, http.StatusCreated, p.Public(p.CreatedAt))
	}))
	mux.HandleFunc("POST /api/mesh/pairings/{id}/accept", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var terms Terms
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&terms); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		p, err := s.Accept(r.Context(), r.PathValue("id"), terms)
		if err != nil {
			writeError(w, err)
			return
		}
		record(r, "mesh_pairing_accepted", p.ID)
		writeJSON(w, http.StatusOK, p.Public(p.UpdatedAt))
	}))
	mux.HandleFunc("PUT /api/mesh/pairings/{id}/offer", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Services []string `json:"services"`
			Reshare  []string `json:"reshare"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&input); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		p, err := s.UpdateOffer(r.Context(), r.PathValue("id"), input.Services, input.Reshare)
		if err != nil {
			writeError(w, err)
			return
		}
		record(r, "mesh_pairing_offer_updated", p.ID)
		writeJSON(w, http.StatusOK, p.Public(p.UpdatedAt))
	}))
	mux.HandleFunc("POST /api/mesh/pairings/{id}/channels", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Address string `json:"address"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&input); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		p, err := s.AddChannel(r.Context(), r.PathValue("id"), input.Address)
		if err != nil {
			writeError(w, err)
			return
		}
		record(r, "mesh_pairing_channel_added", p.ID)
		writeJSON(w, http.StatusOK, p.Public(p.UpdatedAt))
	}))
	mux.HandleFunc("GET /api/mesh/pairings/{id}/channels/status", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		statuses, err := s.ProbeChannels(r.Context(), r.PathValue("id"))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, statuses)
	}))
	mux.HandleFunc("DELETE /api/mesh/pairings/{id}/channels", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		p, err := s.RemoveChannel(r.Context(), r.PathValue("id"), r.URL.Query().Get("address"))
		if err != nil {
			writeError(w, err)
			return
		}
		record(r, "mesh_pairing_channel_removed", p.ID)
		writeJSON(w, http.StatusOK, p.Public(p.UpdatedAt))
	}))
	mux.HandleFunc("POST /api/mesh/pairings/{id}/end", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		p, err := s.End(r.Context(), r.PathValue("id"))
		if err != nil {
			writeError(w, err)
			return
		}
		record(r, "mesh_pairing_ended_"+p.State, p.ID)
		writeJSON(w, http.StatusOK, p.Public(p.UpdatedAt))
	}))
	mux.HandleFunc("DELETE /api/mesh/pairings/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		if err := s.Forget(r.Context(), r.PathValue("id")); err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	registerPeerRoutes(mux, s)
}

func registerPeerRoutes(mux *http.ServeMux, s *Service) {
	mux.HandleFunc("POST /api/mesh/pairing/inbox", func(w http.ResponseWriter, r *http.Request) {
		var m requestMessage
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&m); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		identity, status, err := s.receiveRequest(r.Context(), requestSource(r), m)
		if err != nil {
			http.Error(w, err.Error(), status)
			return
		}
		writeJSON(w, status, identity)
	})
	mux.HandleFunc("POST /api/mesh/pairing/{id}/{action}", func(w http.ResponseWriter, r *http.Request) {
		body, err := readBody(w, r)
		if err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		id, action := r.PathValue("id"), r.PathValue("action")
		var status int
		switch action {
		case "accept":
			status, err = s.receiveAccept(r.Context(), r, id, body)
		case "decline", "cancel", "revoke":
			status, err = s.receiveEnd(r.Context(), r, id, action, body)
		default:
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), status)
			return
		}
		w.WriteHeader(status)
	})
	mux.HandleFunc("GET /api/mesh/pairing/{id}/status", func(w http.ResponseWriter, r *http.Request) {
		message, p, signed, status := s.status(r.Context(), r, r.PathValue("id"))
		if status != http.StatusOK {
			http.Error(w, "emparelhamento desconhecido", status)
			return
		}
		writeSignedStatus(w, r, message, p, signed)
	})
	// Aviso assinado do outro lado: algo mudou la, sincronizar ja.
	mux.HandleFunc("POST /api/mesh/pairing/{id}/changed", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(s.receiveChanged(r.Context(), r, r.PathValue("id")))
	})
	mux.HandleFunc("GET /api/mesh/pairing/identity", func(w http.ResponseWriter, r *http.Request) {
		identity, ok := s.publicIdentity(r.Context())
		if !ok {
			http.Error(w, "identidade indisponível", http.StatusServiceUnavailable)
			return
		}
		writeJSON(w, http.StatusOK, identity)
	})
	// auth_request do nginx: 204 passa, 403 recusa.
	mux.HandleFunc("GET /api/mesh/pairing/authorize", func(w http.ResponseWriter, r *http.Request) {
		if s.authorize(r.Context(), r) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(http.StatusForbidden)
	})
}

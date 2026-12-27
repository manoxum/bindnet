package vpn

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/vpn/jantit"
)

func (r *routes) registerJantit(mux *http.ServeMux) {
	r.registerJantitCatalog(mux)
	sessions := jantit.NewSessions()
	mux.HandleFunc("POST /api/vpn/jantit/sessions", auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var in struct {
			Server  string `json:"server"`
			Country string `json:"country"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, req.Body, 1024))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&in) != nil {
			http.Error(w, "servidor inválido", 400)
			return
		}
		client := jantit.NewClient()
		challenge, err := client.Prepare(req.Context(), in.Server)
		if err != nil {
			client.Close()
			http.Error(w, err.Error(), 422)
			return
		}
		session, err := sessions.New(in.Server, client, challenge)
		if err != nil {
			client.Close()
			http.Error(w, err.Error(), 429)
			return
		}
		session.Country = jantit.CountryOf(in.Country, in.Server)
		writeJSON(w, session)
	}))
	mux.HandleFunc("POST /api/vpn/jantit/sessions/{id}/complete", auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		session := sessions.Get(req.PathValue("id"))
		if session == nil {
			http.Error(w, "criação expirada; inicie novamente", 410)
			return
		}
		if !session.Lock() {
			http.Error(w, "criação já em curso", 409)
			return
		}
		defer session.Unlock()
		if result := session.Result(); result != nil {
			writeJSON(w, result)
			return
		}
		var in jantit.Completion
		decoder := json.NewDecoder(http.MaxBytesReader(w, req.Body, 20<<10))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&in) != nil {
			http.Error(w, "pedido de criação inválido", 400)
			return
		}
		profiles, err := session.Complete(req.Context(), in)
		if err != nil {
			var failure *jantit.CreationError
			if errors.As(err, &failure) {
				log.Printf("[backend] criação de conta VPN Jantit recusada: servidor=%s motivo=%s nova_tentativa=%t", session.Server, failure.Code, failure.Retryable)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnprocessableEntity)
				writeJSON(w, failure)
			} else {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnprocessableEntity)
				writeJSON(w, &jantit.CreationError{Code: "completion_failed", Message: err.Error(), AccountCreated: session.Account() != ""})
			}
			return
		}

		profile := profiles[0]
		result, err := r.importJantit(req.Context(), session, profile)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			writeJSON(w, &jantit.CreationError{Code: "import_failed", Message: "Conta criada, mas a importação falhou. Pode repetir a importação sem criar outra conta.", AccountCreated: true})
			return
		}
		session.SetResult(result)
		user, _ := auth.SessionUser(req, r.admin)
		r.aud.Record(req.Context(), "vpn_jantit_profile_added", user, map[string]any{"server": session.Server})
		writeJSON(w, result)
	}))
}

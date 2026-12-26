// Package api e a API privada do servico: Bearer, so na rede interna do stack.
package api

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"

	"bindnet/vpn-snx/internal/link"
)

// Link e o que a API precisa do supervisor.
type Link interface {
	Status() link.Status
	Configure(address, username, password string) error
	Enable(bool) error
	Trust(fingerprint string) error
	Forget() error
}

func New(token string, snx Link) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /snx", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(snx.Status())
	})
	handle := func(pattern string, act func(*json.Decoder) error) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			if err := act(json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
	}
	handle("PUT /snx", func(body *json.Decoder) error {
		var in struct{ Server, Username, Password string }
		if err := body.Decode(&in); err != nil {
			return err
		}
		return snx.Configure(in.Server, in.Username, in.Password)
	})
	handle("DELETE /snx", func(*json.Decoder) error { return snx.Forget() })
	handle("POST /snx/connect", func(*json.Decoder) error { return snx.Enable(true) })
	handle("POST /snx/disconnect", func(*json.Decoder) error { return snx.Enable(false) })
	handle("POST /snx/trust", func(body *json.Decoder) error {
		var in struct{ Fingerprint string }
		if err := body.Decode(&in); err != nil {
			return err
		}
		return snx.Trust(in.Fingerprint)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			return
		}
		given := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if token == "" || subtle.ConstantTimeCompare([]byte(given), []byte(token)) != 1 {
			http.Error(w, "nao autorizado", http.StatusUnauthorized)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

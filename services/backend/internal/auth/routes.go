package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type auditRecorder interface {
	Record(context.Context, string, string, map[string]any)
}

func RegisterRoutes(mux *http.ServeMux, admin *Administrator, aud auditRecorder) {
	limiter := &loginLimiter{}
	mux.HandleFunc("POST /api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var c credentials
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		if wait, ok := limiter.reserve(time.Now()); !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
			http.Error(w, "muitas tentativas de login; aguarde um minuto e tente de novo", http.StatusTooManyRequests)
			return
		}
		if c.Username != admin.Username || !admin.validPassword(c.Password) {
			http.Error(w, "usuario ou senha invalidos", http.StatusUnauthorized)
			return
		}
		limiter.reset()
		token, err := issueToken(admin.Username, admin.secret())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		setSessionCookie(w, token)
		aud.Record(r.Context(), "login", admin.Username, nil)
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("POST /api/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		username, _ := SessionUser(r, admin)
		http.SetCookie(w, &http.Cookie{Name: sessionCookieName, Value: "", Path: "/", MaxAge: -1})
		aud.Record(r.Context(), "logout", username, nil)
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("GET /api/auth/me", func(w http.ResponseWriter, r *http.Request) {
		username, ok := SessionUser(r, admin)
		if !ok {
			http.Error(w, "nao autenticado", http.StatusUnauthorized)
			return
		}
		// Renova o armazenamento no navegador e migra sessoes legadas ainda validas.
		token, err := issueToken(username, admin.secret())
		if err != nil {
			http.Error(w, "falha ao renovar sessao", http.StatusInternalServerError)
			return
		}
		setSessionCookie(w, token)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]string{"username": username})
	})
}

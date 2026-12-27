package vpn

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/vpn/policies"
)

func (r *routes) registerProxy(mux *http.ServeMux) {
	proxy := func(pattern, method string, path func(*http.Request) (string, bool), action string) {
		mux.HandleFunc(pattern, auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
			target, ok := path(req)
			if !ok {
				http.Error(w, "identificador invalido", http.StatusBadRequest)
				return
			}
			var body io.Reader
			if method != http.MethodGet && method != http.MethodDelete {
				data, err := io.ReadAll(http.MaxBytesReader(w, req.Body, 256<<10))
				if err != nil {
					http.Error(w, "corpo invalido", http.StatusBadRequest)
					return
				}
				body = bytes.NewReader(data)
			}
			status, ctype, data, err := r.egress.Raw(req.Context(), method, target, body)
			if err != nil {
				http.Error(w, "vpn-egress indisponivel", http.StatusBadGateway)
				return
			}
			if action != "" && status < 300 {
				user, _ := auth.SessionUser(req, r.admin)
				r.aud.Record(req.Context(), action, user, map[string]any{"path": target})
			}
			if ctype != "" {
				w.Header().Set("Content-Type", ctype)
			}
			w.WriteHeader(status)
			_, _ = w.Write(data)
		}))
	}
	fixed := func(p string) func(*http.Request) (string, bool) {
		return func(*http.Request) (string, bool) { return p, true }
	}
	withID := func(format string, names ...string) func(*http.Request) (string, bool) {
		return func(req *http.Request) (string, bool) {
			parts := make([]any, len(names))
			for i, n := range names {
				v := req.PathValue(n)
				if !policies.IDPattern.MatchString(v) || strings.Contains(v, "..") {
					return "", false
				}
				parts[i] = v
			}
			return fmt.Sprintf(format, parts...), true
		}
	}
	proxy("GET /api/vpn/overview", http.MethodGet, fixed("/vpn/overview"), "")
	proxy("GET /api/vpn/discovery", http.MethodGet, fixed("/vpn/discovery"), "")
	proxy("GET /api/vpn/status", http.MethodGet, fixed("/vpn/status"), "")
	proxy("GET /api/vpn/profiles", http.MethodGet, fixed("/vpn/profiles"), "")
	proxy("POST /api/vpn/profiles", http.MethodPost, fixed("/vpn/profiles"), "vpn_profile_added")
	proxy("DELETE /api/vpn/profiles/{id}", http.MethodDelete, withID("/vpn/profiles/%s", "id"), "vpn_profile_removed")
	proxy("POST /api/vpn/profiles/{id}/test", http.MethodPost, withID("/vpn/profiles/%s/test", "id"), "")
	proxy("POST /api/vpn/providers/refresh", http.MethodPost, fixed("/vpn/providers/refresh"), "vpn_providers_refreshed")
	proxy("POST /api/vpn/providers/{id}", http.MethodPost, withID("/vpn/providers/%s", "id"), "vpn_provider_toggled")
	proxy("POST /api/vpn/servers/{id}/retry", http.MethodPost, withID("/vpn/servers/%s/retry", "id"), "")
	proxy("POST /api/vpn/workers/{id}/{action}", http.MethodPost, func(req *http.Request) (string, bool) {
		if a := req.PathValue("action"); a != "rotate" && a != "stop" {
			return "", false
		}
		return withID("/vpn/workers/%s/%s", "id", "action")(req)
	}, "vpn_worker_managed")
}

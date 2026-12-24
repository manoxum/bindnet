package vpn

import (
	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
)

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

type routes struct {
	admin  *auth.Administrator
	db     *sql.DB
	egress *Egress
	steer  *Steerer
	aud    *audit.Client
}

// RegisterRoutes expoe /api/vpn/*: o catalogo, perfis e tuneis passam ao
// vpn-egress por uma lista FECHADA de rotas (nunca um proxy generico), e a
// politica do hotspot vive no Postgres.
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, egress *Egress, steer *Steerer, aud *audit.Client) {
	r := &routes{admin: admin, db: db, egress: egress, steer: steer, aud: aud}
	r.registerProxy(mux)
	r.registerPolicy(mux)
	r.registerDynamic(mux)
	r.registerUse(mux)
	r.registerJantit(mux)
}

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
				if !idPattern.MatchString(v) || strings.Contains(v, "..") {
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

func (r *routes) registerPolicy(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/vpn/settings", auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
		s, err := LoadSettings(req.Context(), r.db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, s)
	}))
	mux.HandleFunc("PUT /api/vpn/settings", auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
		var s Settings
		if json.NewDecoder(http.MaxBytesReader(w, req.Body, 4096)).Decode(&s) != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		s, err := s.validate()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := saveSettings(req.Context(), r.db, s); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		user, _ := auth.SessionUser(req, r.admin)
		r.aud.Record(req.Context(), "vpn_settings_changed", user, map[string]any{"enabled": s.Enabled, "mode": s.DefaultPolicy.Mode})
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("GET /api/vpn/devices", auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
		overrides, err := DeviceOverrides(req.Context(), r.db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{"overrides": overrides, "live": r.steer.States()})
	}))
	mux.HandleFunc("PUT /api/vpn/devices/{mac}", auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
		mac, ok := parseMAC(w, req)
		if !ok {
			return
		}
		var p Policy
		if json.NewDecoder(http.MaxBytesReader(w, req.Body, 4096)).Decode(&p) != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		p, err := p.Normalize()
		if err == nil {
			err = saveOverride(req.Context(), r.db, mac, p)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		r.recordDevice(req.Context(), req, "vpn_device_policy_set", mac, p.Mode)
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("DELETE /api/vpn/devices/{mac}", auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
		mac, ok := parseMAC(w, req)
		if !ok {
			return
		}
		if err := deleteOverride(req.Context(), r.db, mac); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		r.recordDevice(req.Context(), req, "vpn_device_policy_cleared", mac, "")
		w.WriteHeader(http.StatusNoContent)
	}))
}

func (r *routes) recordDevice(ctx context.Context, req *http.Request, action, mac, mode string) {
	user, _ := auth.SessionUser(req, r.admin)
	r.aud.Record(ctx, action, user, map[string]any{"mac": mac, "mode": mode})
}

func parseMAC(w http.ResponseWriter, req *http.Request) (string, bool) {
	hw, err := net.ParseMAC(req.PathValue("mac"))
	if err != nil || len(hw) != 6 {
		http.Error(w, "MAC invalido", http.StatusBadRequest)
		return "", false
	}
	return strings.ToLower(hw.String()), true
}

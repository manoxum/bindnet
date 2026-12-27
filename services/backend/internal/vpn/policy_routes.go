package vpn

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strings"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/vpn/policies"
	"bindnet/backend/internal/vpn/store"
)

func (r *routes) registerPolicy(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/vpn/settings", auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
		s, err := store.LoadSettings(req.Context(), r.db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, s)
	}))
	mux.HandleFunc("PUT /api/vpn/settings", auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
		var s store.Settings
		if json.NewDecoder(http.MaxBytesReader(w, req.Body, 4096)).Decode(&s) != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		s, err := s.Validate()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := store.SaveSettings(req.Context(), r.db, s); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		user, _ := auth.SessionUser(req, r.admin)
		r.aud.Record(req.Context(), "vpn_settings_changed", user, map[string]any{"enabled": s.Enabled, "mode": s.DefaultPolicy.Mode})
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("GET /api/vpn/devices", auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
		overrides, err := store.DeviceOverrides(req.Context(), r.db)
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
		var p policies.Policy
		if json.NewDecoder(http.MaxBytesReader(w, req.Body, 4096)).Decode(&p) != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		p, err := p.Normalize()
		if err == nil {
			err = store.SaveOverride(req.Context(), r.db, mac, p)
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
		if err := store.DeleteOverride(req.Context(), r.db, mac); err != nil {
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

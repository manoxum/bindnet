package snx

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

const maxDevices = 256

// RegisterRoutes expoe /api/vpn/snx. Ao vpn-snx so passam as rotas desta lista; a
// palavra-passe atravessa sem ser guardada nem registada aqui.
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, service service, steer *Steerer, aud *audit.Client) {
	handle := func(pattern string, h http.HandlerFunc) {
		mux.HandleFunc(pattern, auth.RequireSession(admin, h))
	}
	record := func(req *http.Request, action string, details map[string]any) {
		user, _ := auth.SessionUser(req, admin)
		aud.Record(req.Context(), action, user, details)
	}

	handle("GET /api/vpn/snx", func(w http.ResponseWriter, req *http.Request) {
		access, err := Store(db)(req.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		reply := map[string]any{"access": access, "status": nil}
		code, _, data, err := service.Raw(req.Context(), http.MethodGet, "/snx", nil)
		if err == nil && code == http.StatusOK && json.Valid(data) {
			reply["status"] = json.RawMessage(data)
		}
		reply["conflicts"], reply["problem"] = steer.Result()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(reply)
	})

	forward := func(pattern, method, path, action string) {
		handle(pattern, func(w http.ResponseWriter, req *http.Request) {
			data, err := io.ReadAll(http.MaxBytesReader(w, req.Body, 4096))
			if err != nil {
				http.Error(w, "corpo invalido", http.StatusBadRequest)
				return
			}
			var body io.Reader
			if len(data) > 0 {
				body = bytes.NewReader(data)
			}
			code, _, reply, err := service.Raw(req.Context(), method, path, body)
			if err != nil {
				http.Error(w, "servico SNX indisponivel", http.StatusBadGateway)
				return
			}
			if code >= 300 {
				http.Error(w, strings.TrimSpace(string(reply)), code)
				return
			}
			record(req, action, nil)
			steer.Wake()
			w.WriteHeader(http.StatusNoContent)
		})
	}
	forward("PUT /api/vpn/snx/connection", http.MethodPut, "/snx", "snx_configured")
	forward("DELETE /api/vpn/snx/connection", http.MethodDelete, "/snx", "snx_removed")
	forward("POST /api/vpn/snx/connect", http.MethodPost, "/snx/connect", "snx_connect")
	forward("POST /api/vpn/snx/disconnect", http.MethodPost, "/snx/disconnect", "snx_disconnect")
	forward("POST /api/vpn/snx/trust", http.MethodPost, "/snx/trust", "snx_certificate_trusted")

	handle("PUT /api/vpn/snx/access", func(w http.ResponseWriter, req *http.Request) {
		var in Access
		if json.NewDecoder(http.MaxBytesReader(w, req.Body, 32<<10)).Decode(&in) != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		access, ok := normalize(in)
		if !ok {
			http.Error(w, "lista de dispositivos invalida", http.StatusBadRequest)
			return
		}
		if err := saveAccess(req.Context(), db, access); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		record(req, "snx_access_changed", map[string]any{"host": access.Host, "devices": len(access.MACs)})
		steer.Wake()
		w.WriteHeader(http.StatusNoContent)
	})
}

// normalize poe os MAC no formato do hotspot, sem repetidos.
func normalize(in Access) (Access, bool) {
	out := Access{Host: in.Host, MACs: []string{}}
	if len(in.MACs) > maxDevices {
		return out, false
	}
	for _, raw := range in.MACs {
		hw, err := net.ParseMAC(raw)
		if err != nil || len(hw) != 6 {
			return out, false
		}
		out.MACs = append(out.MACs, strings.ToLower(hw.String()))
	}
	slices.Sort(out.MACs)
	out.MACs = slices.Compact(out.MACs)
	return out, true
}

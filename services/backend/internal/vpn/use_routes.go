package vpn

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/vpn/policies"
	"bindnet/backend/internal/vpn/store"
)

// useRequest aplica um servidor a um ou mais destinos do hotspot de uma vez:
// o padrão do hotspot (quem não tem política própria), clientes concretos, ou
// todos (padrão + remover as políticas próprias, para ninguém ficar de fora).
type useRequest struct {
	ServerID string `json:"serverId"`
	// ProfileID usa um perfil .ovpn importado em vez de um servidor do catálogo.
	ProfileID string   `json:"profileId"`
	Hotspot   bool     `json:"hotspot"`
	All       bool     `json:"all"`
	MACs      []string `json:"macs"`
}

func (r *routes) registerUse(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/vpn/use", auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
		var in useRequest
		if json.NewDecoder(http.MaxBytesReader(w, req.Body, 16<<10)).Decode(&in) != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		wanted := policies.Policy{Mode: "server", ServerID: in.ServerID}
		if in.ProfileID != "" {
			wanted = policies.Policy{Mode: "profile", ProfileID: in.ProfileID}
		}
		policy, err := wanted.Normalize()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if len(in.MACs) > 512 {
			http.Error(w, "demasiados dispositivos", http.StatusBadRequest)
			return
		}
		macs := make([]string, 0, len(in.MACs))
		for _, raw := range in.MACs {
			hw, err := net.ParseMAC(raw)
			if err != nil || len(hw) != 6 {
				http.Error(w, "MAC invalido", http.StatusBadRequest)
				return
			}
			macs = append(macs, strings.ToLower(hw.String()))
		}
		if !in.Hotspot && !in.All && len(macs) == 0 {
			http.Error(w, "escolha onde usar o servidor", http.StatusBadRequest)
			return
		}
		ctx := req.Context()
		settings, err := store.LoadSettings(ctx, r.db)
		if err == nil && (in.Hotspot || in.All) {
			// Usar a VPN pelo hotspot só tem efeito com a VPN ligada: liga-a.
			settings.Enabled, settings.DefaultPolicy = true, policy
			err = store.SaveSettings(ctx, r.db, settings)
		} else if err == nil && !settings.Enabled {
			settings.Enabled = true
			err = store.SaveSettings(ctx, r.db, settings)
		}
		if err == nil && in.All {
			_, err = r.db.ExecContext(ctx, `DELETE FROM hotspot_device_vpn`)
		}
		for _, mac := range macs {
			if err != nil || in.All {
				break
			}
			err = store.SaveOverride(ctx, r.db, mac, policy)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		user, _ := auth.SessionUser(req, r.admin)
		r.aud.Record(ctx, "vpn_server_used", user, map[string]any{"server": in.ServerID, "profile": in.ProfileID, "hotspot": in.Hotspot || in.All, "all": in.All, "devices": len(macs)})
		w.WriteHeader(http.StatusNoContent)
	}))
}

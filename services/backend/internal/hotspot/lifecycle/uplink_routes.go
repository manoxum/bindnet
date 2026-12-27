package lifecycle

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/store/settings"
)

// RegisterUplinkRoute troca SO a fonte de internet
// (INTERNET_INTERFACE) sem reiniciar o hotspot: grava a chave no banco
// e deixa o monitor de uplink do runner
// (services/worker/hotspot/uplink.sh) detectar a mudanca e alternar o
// NAT ao vivo em ate UPLINK_MONITOR_INTERVAL segundos - clientes
// conectados nao caem. Com o hotspot parado, o valor simplesmente vale
// no proximo start. Usada pelo quick-switch do card de resumo do
// painel; o formulario completo ("Salvar e aplicar") continua
// reiniciando, porque as demais chaves (SSID, senha, canal...) exigem
// subir o hostapd de novo.
func RegisterUplinkRoute(mux *http.ServeMux, admin *auth.Administrator, audit *audit.Client, db *sql.DB) {
	mux.HandleFunc("POST /api/hotspot/uplink", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Interface string `json:"interface"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Interface) == "" {
			http.Error(w, "campo 'interface' obrigatorio", http.StatusBadRequest)
			return
		}
		if err := settings.Save(r.Context(), db, map[string]string{"INTERNET_INTERFACE": req.Interface}); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "hotspot_uplink_switched", username, map[string]any{"interface": req.Interface})
		w.WriteHeader(http.StatusNoContent)
	}))
}

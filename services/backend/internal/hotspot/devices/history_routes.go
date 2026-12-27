// devices/history_routes.go expoe a listagem de dispositivos que ja se
// conectaram ao hotspot alguma vez (diferente da lista de "conectados
// agora" em devices/routes.go e da de "bloqueados" em
// blocklist/routes.go) - alimentada por devicestore.RecordDeviceSeen a cada vez
// que um MAC aparece nos clientes ao vivo.
package devices

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/blocklist"
	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/credit/ledger"
	"bindnet/backend/internal/hotspot/store/devicestore"
	"bindnet/backend/internal/hotspot/store/quotastore"
	"bindnet/backend/internal/workerapi"
)

type hotspotKnownDeviceResponse struct {
	MAC         string                  `json:"mac"`
	Vendor      string                  `json:"vendor,omitempty"`
	DeviceName  string                  `json:"deviceName,omitempty"`
	OSName      string                  `json:"osName,omitempty"`
	Alias       string                  `json:"alias,omitempty"`
	FirstSeenAt string                  `json:"firstSeenAt,omitempty"`
	LastSeenAt  string                  `json:"lastSeenAt,omitempty"`
	Connected   bool                    `json:"connected"`
	Blocked     bool                    `json:"blocked"`
	BlockReason devicestore.BlockReason `json:"blockReason,omitempty"`
}

func RegisterHistoryRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client) {
	mux.HandleFunc("GET /api/hotspot/devices/known", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		devices, err := devicestore.ListKnownDevices(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		online := map[string]bool{}
		if iface, err := connected.WifiInterface(r.Context(), db); err == nil {
			if live, err := connected.List(r.Context(), worker, iface); err == nil {
				for _, client := range live {
					online[client.MAC] = true
				}
			}
		}

		// Mesmas 3 fontes de bloqueio + resolucao de prioridade usadas em
		// ListEnriched (devices/routes.go) - sem isso, um
		// dispositivo bloqueado por credito/cota mas desconectado no
		// momento aparecia como "so desconectado" pro frontend, ja que
		// devicestore.BlockReason so vinha resolvido em /api/hotspot/clients (que so
		// lista quem esta conectado agora).
		blocked, err := blocklist.BlockedSet(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		blockedByCredit, err := ledger.BlockedSet(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		blockedByQuota, err := quotastore.BlockedSet(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		response := make([]hotspotKnownDeviceResponse, 0, len(devices))
		for _, device := range devices {
			reason := devicestore.DeviceBlockReason(device.MACAddress, blocked, blockedByCredit, blockedByQuota)
			response = append(response, knownDeviceResponse(device, online[device.MACAddress], reason))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}))
}

func knownDeviceResponse(device devicestore.KnownDevice, connected bool, reason devicestore.BlockReason) hotspotKnownDeviceResponse {
	response := hotspotKnownDeviceResponse{
		MAC:         device.MACAddress,
		Connected:   connected,
		Blocked:     reason != devicestore.BlockReasonNone,
		BlockReason: reason,
	}
	if device.Vendor.Valid {
		response.Vendor = device.Vendor.String
	}
	if device.DeviceName.Valid {
		response.DeviceName = device.DeviceName.String
	}
	if device.OSName.Valid {
		response.OSName = device.OSName.String
	}
	if device.Alias.Valid {
		response.Alias = device.Alias.String
	}
	if device.FirstSeenAt.Valid {
		response.FirstSeenAt = device.FirstSeenAt.Time.Format(time.RFC3339)
	}
	if device.LastSeenAt.Valid {
		response.LastSeenAt = device.LastSeenAt.Time.Format(time.RFC3339)
	}
	return response
}

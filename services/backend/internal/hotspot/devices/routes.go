// Package devices lista e identifica os dispositivos do hotspot.
package devices

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strings"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/blocklist"
	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/credit/ledger"
	"bindnet/backend/internal/hotspot/devices/identify"
	"bindnet/backend/internal/hotspot/store/devicestore"
	"bindnet/backend/internal/hotspot/store/profilestore"
	"bindnet/backend/internal/hotspot/store/quotastore"
	"bindnet/backend/internal/workerapi"
)

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client) {
	mux.HandleFunc("POST /api/hotspot/clients/{mac}/identify", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, err := connected.NormalizeMAC(r.PathValue("mac"))
		if err != nil {
			http.Error(w, "mac invalido", http.StatusBadRequest)
			return
		}
		hostname := connected.HostnameOf(r, db, worker, mac)
		info, err := identify.Client(r.Context(), db, worker, mac, hostname)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(infoToClientFields(mac, info, devicestore.BlockReasonNone))
	}))

	registerIdentityRoute(mux, admin, db)
}

func ListEnriched(r *http.Request, db *sql.DB, worker *workerapi.Client) ([]hotspotClientResponse, error) {
	iface, err := connected.WifiInterface(r.Context(), db)
	if err != nil {
		return nil, err
	}
	var live []connected.Client
	if err := worker.Call(r.Context(), http.MethodGet, "/hotspot/clients?interface="+url.QueryEscape(iface), nil, &live); err != nil {
		return nil, err
	}

	info, err := devicestore.DeviceInfoMap(db)
	if err != nil {
		return nil, err
	}
	blocked, err := blocklist.BlockedSet(db)
	if err != nil {
		return nil, err
	}
	blockedByCredit, err := ledger.BlockedSet(db)
	if err != nil {
		return nil, err
	}
	blockedByQuota, err := quotastore.BlockedSet(db)
	if err != nil {
		return nil, err
	}
	profiles, err := profilestore.DeviceRefs(db)
	if err != nil {
		return nil, err
	}

	clients := make([]hotspotClientResponse, 0, len(live))
	for _, client := range live {
		mac, err := connected.NormalizeMAC(client.MAC)
		if err != nil {
			mac = strings.ToLower(strings.TrimSpace(client.MAC))
		}
		if err := devicestore.RecordDeviceSeen(db, mac); err != nil {
			log.Printf("[backend] falha ao registrar %s como visto: %v", mac, err)
		}
		enriched := infoToClientFields(mac, info[mac], devicestore.DeviceBlockReason(mac, blocked, blockedByCredit, blockedByQuota))
		enriched.IP = client.IP
		enriched.Hostname = client.Hostname
		enriched.SignalDBM = client.SignalDBM
		if ref, found := profiles[mac]; found {
			enriched.ProfileID = ref.ID
			enriched.ProfileName = ref.Name
		}
		clients = append(clients, enriched)
	}
	return clients, nil
}

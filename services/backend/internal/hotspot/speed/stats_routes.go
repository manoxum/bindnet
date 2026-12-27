package speed

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/shaping"
	"bindnet/backend/internal/hotspot/store/settings"
	"bindnet/backend/internal/workerapi"
)

type hotspotDeviceStatsResponse struct {
	DownloadBps float64 `json:"downloadBps"`
	UploadBps   float64 `json:"uploadBps"`
}

type hotspotClientStatsEntry struct {
	MAC string `json:"mac"`
	hotspotDeviceStatsResponse
}

func RegisterStatsRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client) {
	mux.HandleFunc("GET /api/hotspot/devices/{mac}/stats", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, err := connected.NormalizeMAC(r.PathValue("mac"))
		if err != nil {
			http.Error(w, "mac invalido", http.StatusBadRequest)
			return
		}
		response, err := deviceLiveStats(r.Context(), db, worker, mac)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}))

	mux.HandleFunc("GET /api/hotspot/clients/stats", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		entries, err := allClientsLiveStats(r.Context(), db, worker)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(entries)
	}))

	mux.HandleFunc("GET /api/hotspot/stats/global", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		response, err := globalLiveStats(r.Context(), worker)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}))
}

// globalLiveStats devolve a taxa agregada de todo o hotspot (nao um
// dispositivo) desde a ultima leitura - mesmo cache em memoria
// (computeLiveRate) que trackedDeviceRate usa por MAC, so que sob a
// chave sentinela GlobalKey. Ao contrario de
// trackedDeviceRate, nao chama shaping.EnsureDevice: a contagem global
// (mangle "bn-global-*") ja fica de pe via shaping.ApplyGlobal desde que
// o hotspot sobe (shaping.Reapply), sem depender de nenhum
// dispositivo especifico estar conectado.
func globalLiveStats(ctx context.Context, worker *workerapi.Client) (hotspotDeviceStatsResponse, error) {
	download, upload, err := shaping.ReadStats(ctx, worker, "")
	if err != nil {
		return hotspotDeviceStatsResponse{}, err
	}
	return computeLiveRate(GlobalKey, download, upload), nil
}

// deviceLiveStats garante a regra de contagem do dispositivo (se ele
// estiver conectado agora) e devolve a taxa calculada desde a ultima
// leitura - devolve zero, sem erro, se o dispositivo nao estiver
// conectado (nada para medir ainda).
func deviceLiveStats(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac string) (hotspotDeviceStatsResponse, error) {
	iface, err := settings.WifiInterface(ctx, db)
	if err != nil {
		return hotspotDeviceStatsResponse{}, err
	}
	ip, found := connected.IPOf(ctx, worker, iface, mac)
	if !found {
		return hotspotDeviceStatsResponse{}, nil
	}
	return trackedDeviceRate(ctx, db, worker, iface, mac, ip)
}

// allClientsLiveStats calcula a taxa de todos os clientes conectados
// agora numa unica passada (uma so listagem de clientes ao worker, em
// vez de N requisicoes separadas como a pagina de detalhe faria) -
// usada pela tela de clientes conectados, que mostra um velocimetro
// por linha.
func allClientsLiveStats(ctx context.Context, db *sql.DB, worker *workerapi.Client) ([]hotspotClientStatsEntry, error) {
	iface, err := settings.WifiInterface(ctx, db)
	if err != nil {
		return nil, err
	}
	clients, err := connected.List(ctx, worker, iface)
	if err != nil {
		return nil, err
	}
	entries := make([]hotspotClientStatsEntry, 0, len(clients))
	for _, client := range clients {
		rate, err := trackedDeviceRate(ctx, db, worker, iface, client.MAC, client.IP)
		if err != nil {
			log.Printf("[backend] falha ao ler velocidade de %s: %v", client.MAC, err)
			continue
		}
		entries = append(entries, hotspotClientStatsEntry{MAC: client.MAC, hotspotDeviceStatsResponse: rate})
	}
	return entries, nil
}

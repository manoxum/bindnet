// Package diagnostics expoe ao painel a captura de pacotes de um
// dispositivo do hotspot. A gravacao e feita pelo worker (tcpdump com
// limites fixos); o backend so resolve o IP atual do dispositivo e
// repassa o ficheiro .pcap ao browser.
package diagnostics

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/store"
	"bindnet/backend/internal/workerapi"
)

var idPattern = regexp.MustCompile(`^[0-9a-f]{16}$`)

func RegisterCaptureRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, aud *audit.Client) {
	mux.HandleFunc("GET /api/diagnostics/captures", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var captures []map[string]any
		if err := worker.Call(r.Context(), http.MethodGet, "/capture/list", nil, &captures); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		writeJSON(w, captures)
	}))

	mux.HandleFunc("POST /api/diagnostics/captures", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			IP      string `json:"ip"`
			Label   string `json:"label"`
			Seconds int    `json:"seconds"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&req); err != nil {
			http.Error(w, "pedido invalido", http.StatusBadRequest)
			return
		}
		if req.IP != "" && net.ParseIP(req.IP) == nil {
			http.Error(w, "IP invalido", http.StatusBadRequest)
			return
		}
		wifiIface, err := store.HotspotWifiInterface(r.Context(), db)
		if err != nil || wifiIface == "" {
			http.Error(w, "WIFI_INTERFACE do hotspot nao configurada", http.StatusConflict)
			return
		}
		var capture map[string]any
		payload := map[string]any{"wifiInterface": wifiIface, "ip": req.IP, "label": strings.TrimSpace(req.Label), "seconds": req.Seconds}
		if err := worker.Call(r.Context(), http.MethodPost, "/capture/start", payload, &capture); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "packet_capture_started", username, map[string]any{"ip": req.IP, "seconds": req.Seconds})
		writeJSON(w, capture)
	}))

	mux.HandleFunc("GET /api/diagnostics/captures/{id}/file", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !idPattern.MatchString(id) {
			http.Error(w, "captura invalida", http.StatusBadRequest)
			return
		}
		if err := streamCapture(r.Context(), worker, id, w); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
		}
	}))

	mux.HandleFunc("DELETE /api/diagnostics/captures/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !idPattern.MatchString(id) {
			http.Error(w, "captura invalida", http.StatusBadRequest)
			return
		}
		if err := worker.Call(r.Context(), http.MethodDelete, "/capture/"+id, nil, nil); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
}

// streamCapture copia o .pcap do worker para a resposta, sem o carregar
// inteiro em memoria.
func streamCapture(ctx context.Context, worker *workerapi.Client, id string, w http.ResponseWriter) error {
	resp, err := worker.Get(ctx, "/capture/"+id+"/file")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("worker retornou %d: %s", resp.StatusCode, strings.TrimSpace(string(message)))
	}
	w.Header().Set("Content-Type", "application/vnd.tcpdump.pcap")
	w.Header().Set("Content-Disposition", `attachment; filename="bindnet-captura-`+id+`.pcap"`)
	_, err = io.Copy(w, resp.Body)
	return err
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

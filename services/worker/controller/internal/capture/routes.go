package capture

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
)

var idPattern = regexp.MustCompile(`^[0-9a-f]{16}$`)

// ResolveInterface traduz a WIFI_INTERFACE configurada na interface real do
// AP (injetada pelo main para nao acoplar este pacote ao shaping).
type ResolveInterface func(wifiIface string) (string, error)

func RegisterRoutes(mux *http.ServeMux, manager *Manager, resolve ResolveInterface) {
	mux.HandleFunc("POST /capture/start", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			WifiInterface string `json:"wifiInterface"`
			IP            string `json:"ip"`
			Label         string `json:"label"`
			Seconds       int    `json:"seconds"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&req); err != nil || req.WifiInterface == "" {
			http.Error(w, "pedido invalido", http.StatusBadRequest)
			return
		}
		iface, err := resolve(req.WifiInterface)
		if err != nil {
			http.Error(w, "hotspot nao esta ativo: "+err.Error(), http.StatusConflict)
			return
		}
		label := strings.TrimSpace(req.Label)
		if len(label) > 80 {
			label = label[:80]
		}
		c, err := manager.Start(iface, req.IP, label, req.Seconds)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, c)
	})
	mux.HandleFunc("GET /capture/list", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, manager.List())
	})
	mux.HandleFunc("GET /capture/{id}/file", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		path, ok := manager.File(id)
		if !idPattern.MatchString(id) || !ok {
			http.Error(w, "captura inexistente ou em curso", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/vnd.tcpdump.pcap")
		http.ServeFile(w, r, path)
	})
	mux.HandleFunc("DELETE /capture/{id}", func(w http.ResponseWriter, r *http.Request) {
		if id := r.PathValue("id"); idPattern.MatchString(id) {
			manager.Delete(id)
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

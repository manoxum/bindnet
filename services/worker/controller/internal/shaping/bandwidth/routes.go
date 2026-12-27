// Package bandwidth conta e limita o trafego por dispositivo (iptables mangle + tc HTB).
package bandwidth

import (
	"encoding/json"
	"net/http"

	"bindnet/worker/internal/shaping/interfaces"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /hotspot/shaping/global", handleShapingGlobal)
	mux.HandleFunc("POST /hotspot/shaping/device", handleShapingDevice)
	mux.HandleFunc("GET /hotspot/shaping/stats", handleShapingStats)
	mux.HandleFunc("POST /hotspot/shaping/teardown", handleShapingTeardown)
}

type shapingGlobalRequest struct {
	Interface string `json:"interface"`
}

type shapingDeviceRequest struct {
	Interface string `json:"interface"`
	MAC       string `json:"mac"`
	IP        string `json:"ip"`
	Fwmark    int    `json:"fwmark"`
	// Taxa aceita valor fracionario (1.5MB/s, 17.5KB/s), por isso *float64
	// e nao *int - o tc parseia decimal no argumento de taxa (ver rate() em
	// rates.go). nil = sem limite.
	DownloadRateValue *float64 `json:"downloadRateValue"`
	DownloadRateUnit  string   `json:"downloadRateUnit"`
	UploadRateValue   *float64 `json:"uploadRateValue"`
	UploadRateUnit    string   `json:"uploadRateUnit"`
}

// handleShapingGlobal garante so a contagem agregada de todo o hotspot
// (regras iptables bn-global-up/down, sem casar por MAC/IP) - nao existe
// mais teto de banda global (removido, taxa/cota agora e so por dispositivo
// ou perfil, ver RULE.md e handleShapingDevice). Reaplicada todo ciclo pelo
// backend (reconcileGlobal) so pra alimentar o velocimetro/grafico geral do
// frontend (useGlobalStats/useGlobalSpeedHistory), que le esses contadores
// via GET /hotspot/shaping/stats sem mac.
func handleShapingGlobal(w http.ResponseWriter, r *http.Request) {
	var req shapingGlobalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Interface == "" {
		http.Error(w, "campo 'interface' obrigatorio", http.StatusBadRequest)
		return
	}

	apIface, uplinkIface, err := interfaces.Resolve(req.Interface)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	if err := ensureShapingChain(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := applyGlobalMarkRules(apIface, uplinkIface); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleShapingDevice garante a contagem (sempre) e a classe HTB dedicada
// do dispositivo (so quando ha taxa configurada) - reenviado a cada ciclo
// de reconciliacao do backend, inclusive so pra atualizar o IP atual quando
// o dispositivo renova o DHCP.
func handleShapingDevice(w http.ResponseWriter, r *http.Request) {
	var req shapingDeviceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Interface == "" || req.MAC == "" || req.Fwmark == 0 {
		http.Error(w, "campos 'interface', 'mac' e 'fwmark' obrigatorios", http.StatusBadRequest)
		return
	}

	apIface, uplinkIface, err := interfaces.Resolve(req.Interface)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	if err := ensureShapingChain(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := ensureDeviceMarkRules(apIface, uplinkIface, req.MAC, req.IP, req.Fwmark); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if req.DownloadRateValue == nil && req.UploadRateValue == nil {
		removeDeviceClass(apIface, req.Fwmark)
		removeDeviceClass(uplinkIface, req.Fwmark)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err := ensureRootQdisc(apIface); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := ensureRootQdisc(uplinkIface); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := ensureDownloadClass(apIface, req); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if req.UploadRateValue != nil {
		if err := ensureDeviceClass(uplinkIface, req.Fwmark, *req.UploadRateValue, req.UploadRateUnit); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		removeDeviceClass(uplinkIface, req.Fwmark)
	}
	w.WriteHeader(http.StatusNoContent)
}

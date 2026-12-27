package hotspot

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"bindnet/worker/internal/compose"
	"bindnet/worker/internal/network/hostdns"
)

// RegisterServiceRoutes expoe o ciclo de vida do hotspot e o reinicio do
// dns-provider. Os servicos leem a configuracao operacional direto do banco
// quando iniciam; o worker nao transporta WIFI_/HOTSPOT_ por env.
func RegisterServiceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /hotspot/apply", handleHotspotServiceAction("restart"))
	mux.HandleFunc("POST /hotspot/start", handleHotspotServiceAction("start"))
	mux.HandleFunc("POST /hotspot/stop", handleHotspotServiceAction("stop"))
	mux.HandleFunc("GET /hotspot/status", handleHotspotServiceStatus)
	mux.HandleFunc("POST /dns/apply", handleDNSApply)
}

func handleDNSApply(w http.ResponseWriter, r *http.Request) {
	var config map[string]string
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, "configuracao DNS invalida", http.StatusBadRequest)
		return
	}
	if err := compose.ApplyServices([]string{"dns-provider"}); err != nil {
		log.Printf("[worker] erro ao reiniciar dns-provider: %v", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	if err := hostdns.SyncHostDNSRoutes(config); err != nil {
		log.Printf("[worker] erro ao sincronizar rotas DNS do host: %v", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func handleHotspotServiceAction(action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var config map[string]string
		_ = json.NewDecoder(r.Body).Decode(&config)

		if action != "stop" {
			if err := compose.EnsureHotspotContainer(); err != nil {
				log.Printf("[worker] erro ao garantir container do hotspot: %v", err)
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
			if err := compose.ApplyServices([]string{"dns-provider"}); err != nil {
				log.Printf("[worker] erro ao reiniciar dns-provider: %v", err)
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
			// Checa a associacao Wi-Fi cliente o mais tarde possivel,
			// imediatamente antes do "docker exec ... start" abaixo -
			// minimiza a janela entre esta checagem e a checagem
			// equivalente que try_create_ap (entrypoint.sh) faz sozinho
			// alguns segundos depois. Um round-trip a mais aqui (ex.:
			// checar a partir do backend, bem antes do /hotspot/apply e do
			// restart do dns-provider) da tempo de sobra pra uma associacao
			// Wi-Fi marginal cair entre as duas checagens e as duas
			// discordarem - foi exatamente essa janela que expos o bug do
			// NetworkManager brigando pela placa com o hostapd (ver
			// unmanageWifiInterface em internal/network).
			if err := unmanageWifiInterfaceIfIdle(config["WIFI_INTERFACE"], config["INTERNET_INTERFACE"], config["WIFI_AP_MODE"]); err != nil {
				log.Printf("[worker] erro ao preparar interfaces do hotspot: %v", err)
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
		}

		// startReason distingue "o operador clicou Iniciar no painel" de
		// "o backend religou sozinho" (autostart de boot ou
		// auto-recuperacao). So o primeiro autoriza o entrypoint a
		// desbloquear o radio via rfkill - ver
		// ensure_wifi_radio_unblocked em
		// services/worker/hotspot/regulatory.sh. Qualquer valor que nao
		// seja exatamente "manual" e tratado como automatico (o mais
		// conservador: na duvida, nao mexe no radio do usuario).
		startReason := "auto"
		if config["_START_REASON"] == "manual" {
			startReason = "manual"
		}

		output, err := compose.ExecHotspotEntrypoint(action, "HOTSPOT_START_REASON="+startReason)
		if err != nil {
			log.Printf("[worker] erro ao executar hotspot %s: %v (%s)", action, err, output)
			http.Error(w, strings.TrimSpace(string(output)), http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleHotspotServiceStatus(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	containerID, running, err := compose.ServiceContainerRunning("hotspot")
	if err != nil || containerID == "" || !running {
		_ = json.NewEncoder(w).Encode(compose.ContainerStatus{Name: "hotspot", Running: false, Status: "stopped"})
		return
	}
	output, err := compose.ServiceCommand(context.Background(), containerID, nil, "/usr/local/bin/hotspot-entrypoint.sh", "status").CombinedOutput()
	if err != nil {
		log.Printf("[worker] erro ao ler status do hotspot: %v (%s)", err, output)
		_ = json.NewEncoder(w).Encode(compose.ContainerStatus{Name: "hotspot", Running: false, Status: "unknown"})
		return
	}
	_, _ = w.Write(output)
}

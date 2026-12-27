package settings

import (
	"strings"
)

var hotspotConfigKeys = []string{
	"WIFI_INTERFACE",
	"INTERNET_INTERFACE",
	"WIFI_SSID",
	"WIFI_PASSWORD",
	"WIFI_OPEN",
	"WIFI_COUNTRY",
	"WIFI_CHANNEL",
	"WIFI_FREQ_BAND",
	"WIFI_CHANNEL_CANDIDATES",
	"WIFI_AP_MODE",
	"WIFI_ANCHOR_SSID",
	"WIFI_ANCHOR_CHANNEL",
	"HOTSPOT_GATEWAY",
	"HOTSPOT_CIDR",
	"HOTSPOT_DNS_FALLBACKS",
	"BINDNET_UPLINK_INTERFACE",
	"UPLINK_MONITOR_INTERVAL",
	"CLIENT_ISOLATION",
	"FW_WAN_POLICY",
	"FW_LOCAL_POLICY",
}

var hotspotConfigDefaults = map[string]string{
	"INTERNET_INTERFACE": "auto",
	"WIFI_OPEN":          "false",
	"WIFI_COUNTRY":       "ST",
	"WIFI_CHANNEL":       "auto",
	"WIFI_FREQ_BAND":     "auto",
	// WIFI_AP_MODE decide se o AP sobe numa interface virtual (ap0) ou
	// toma a placa fisica inteira (--no-virt). "auto" mantem o
	// comportamento historico: virtual so quando ja existe uma
	// associacao Wi-Fi cliente a preservar. "virtual" forca a ap0
	// sempre, deixando a placa fisica gerenciada pelo NetworkManager e
	// visivel no menu de rede do sistema - ver try_create_ap em
	// services/worker/hotspot/entrypoint.sh e RULE.md.
	"WIFI_AP_MODE": "auto",
	// WIFI_ANCHOR_SSID: rede Wi-Fi em cujo canal o AP deve subir. Vazio
	// (padrao) mantem a escolha por menor interferencia. Num radio unico
	// o AP e a associacao de estacao dividem a MESMA frequencia
	// ("#channels <= 1"), entao o canal mais vazio - justamente onde nao
	// ha rede nenhuma - e o pior possivel para quem quer continuar
	// conectado a uma rede com o hotspot no ar. WIFI_ANCHOR_CHANNEL
	// guarda o ultimo canal conhecido dessa rede, para o hotspot subir
	// certo mesmo quando ela nao esta no ar no momento. Ver RULE.md.
	"WIFI_ANCHOR_SSID":         "",
	"WIFI_ANCHOR_CHANNEL":      "",
	"HOTSPOT_GATEWAY":          "192.168.12.1",
	"HOTSPOT_CIDR":             "192.168.12.0/24",
	"HOTSPOT_DNS_FALLBACKS":    "1.1.1.1,8.8.8.8",
	"BINDNET_UPLINK_INTERFACE": "bn-uplink",
	"UPLINK_MONITOR_INTERVAL":  "10",
	// Interruptor geral do isolamento de clientes (ap_isolate no
	// create_ap + chain BINDNET-ISOLATION no worker) - mudar exige
	// reiniciar o hotspot, ver isolation/routes.go.
	"CLIENT_ISOLATION": "false",
	// Politica padrao das zonas wan (cliente->internet) e local
	// (cliente->gateway) do firewall. Default 'allow' de proposito: com
	// o firewall vazio nada muda (internet e painel seguem acessiveis) -
	// so regras explicitas restringem. Aplicadas ao vivo, sem reiniciar
	// o hotspot (ver firewall/apply.go).
	"FW_WAN_POLICY":   "allow",
	"FW_LOCAL_POLICY": "allow",
}

// requiredHotspotRuntimeKeys nao inclui WIFI_PASSWORD: quando
// WIFI_OPEN=true (hotspot livre, sem autenticacao) o create_ap sobe sem
// passphrase de proposito (ver try_create_ap em
// services/worker/hotspot/entrypoint.sh) - a senha so e obrigatoria no
// caso contrario, checado a parte por MissingRuntimeKey.
var requiredHotspotRuntimeKeys = []string{
	"WIFI_INTERFACE",
	"INTERNET_INTERFACE",
	"WIFI_SSID",
}

// MissingRuntimeKey devolve o nome da primeira chave obrigatoria
// ausente num config ja resolvido (com defaults aplicados, ver
// Get), ou "" se completo. Compartilhada por
// Runtime (usada antes de start/apply) e hotspotConfigPresent
// (services/backend/setup.go, tela de configuracao inicial) para as duas
// nunca divergirem sobre o que conta como "hotspot configurado".
func MissingRuntimeKey(config map[string]string) string {
	for _, key := range requiredHotspotRuntimeKeys {
		if strings.TrimSpace(config[key]) == "" {
			return key
		}
	}
	if config["WIFI_OPEN"] != "true" && strings.TrimSpace(config["WIFI_PASSWORD"]) == "" {
		return "WIFI_PASSWORD"
	}
	return ""
}

func hotspotConfigAllowedSet() map[string]bool {
	allowed := make(map[string]bool, len(hotspotConfigKeys))
	for _, key := range hotspotConfigKeys {
		allowed[key] = true
	}
	return allowed
}

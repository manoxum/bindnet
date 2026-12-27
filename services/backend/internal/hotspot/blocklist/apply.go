// blocklist/apply.go aplica ao vivo (worker) o bloqueio
// persistido em hotspot_blocked_devices - separado de
// blocklist/routes.go (rotas HTTP + CRUD no Postgres) so pra manter
// cada arquivo focado numa responsabilidade.
package blocklist

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/enforcement"
	"bindnet/backend/internal/hotspot/store/settings"
	"bindnet/backend/internal/workerapi"
)

// Reapply reaplica todo bloqueio persistido depois que
// o hotspot sobe - a ACL do hostapd (modo "deauth") so existe na
// memoria do processo, e as regras DROP do modo "traffic" ficam no
// chain BINDNET-HOTSPOT, que o proprio hotspot recria (flush) a cada
// start/apply - nenhum dos dois sobrevive a um restart sozinho.
func Reapply(ctx context.Context, db *sql.DB, worker *workerapi.Client, iface string) {
	blocked, err := listHotspotBlockedDevices(db)
	if err != nil {
		log.Printf("[backend] falha ao listar blocklist do hotspot: %v", err)
		return
	}
	for _, device := range blocked {
		var lastErr error
		for attempt := 0; attempt < 6; attempt++ {
			lastErr = applyLiveBlockRequest(ctx, worker, iface, device.MACAddress, device.Mode, true)
			if lastErr == nil {
				break
			}
			time.Sleep(time.Second)
		}
		if lastErr != nil {
			log.Printf("[backend] bloqueio de %s persistido, mas aplicacao ao vivo falhou: %v", device.MACAddress, lastErr)
		}
	}
}

// applyLiveBlockForMode escolhe o mecanismo certo conforme o modo:
// "deauth" usa hostapd (deny_acl+deauth, derruba do Wi-Fi); "traffic"
// usa DROP via iptables (ver services/worker/controller/traffic_block.go),
// dispositivo continua associado. So loga em caso de falha - a
// blocklist ja foi persistida no Postgres de qualquer forma.
func applyLiveBlockForMode(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac, mode string, block bool) {
	iface, err := settings.WifiInterface(ctx, db)
	if err != nil {
		log.Printf("[backend] blocklist persistida, mas nao foi possivel ler WIFI_INTERFACE: %v", err)
		return
	}
	if err := applyLiveBlockRequest(ctx, worker, iface, mac, mode, block); err != nil {
		log.Printf("[backend] blocklist persistida, mas aplicacao ao vivo de %s falhou: %v", mac, err)
	}
}

// applyLiveBlockRequest e o nivel baixo compartilhado por
// applyLiveBlockForMode (best-effort, so loga) e Reapply
// (com retry, precisa do erro). Resolve o IP atual quando
// mode="traffic" e block=true (a regra de download precisa dele) - se
// o dispositivo nao estiver conectado agora, o upload ja bloqueado
// basta por enquanto; o proximo ciclo de reconciliacao completa o
// download assim que ele reconectar.
func applyLiveBlockRequest(ctx context.Context, worker *workerapi.Client, iface, mac, mode string, block bool) error {
	if mode == "traffic" {
		ip := ""
		if block {
			ip, _ = connected.IPOf(ctx, worker, iface, mac)
		}
		return enforcement.ApplyTrafficBlockRequest(ctx, worker, iface, mac, ip, block)
	}
	path := "/hotspot/unblock"
	if block {
		path = "/hotspot/block"
	}
	return worker.Call(ctx, http.MethodPost, path, map[string]string{"interface": iface, "mac": mac}, nil)
}

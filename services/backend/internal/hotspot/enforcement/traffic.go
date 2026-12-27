// Package enforcement aplica no worker o corte de trafego e o desvio para o portal cativo.
package enforcement

import (
	"context"
	"database/sql"
	"log"
	"net/http"

	"bindnet/backend/internal/hotspot/store/settings"
	"bindnet/backend/internal/workerapi"
)

// ApplyTrafficBlock aplica (ou remove) o bloqueio de trafego -
// diferente do modo "deauth" (hostapd deny_acl+deauth, ver
// applyLiveBlockRequest), aqui o dispositivo continua associado ao
// Wi-Fi, so o trafego para de passar (DROP via iptables no worker, ver
// services/worker/controller/traffic_block.go). Usado tanto pelo
// bloqueio manual em modo "traffic" quanto pelo bloqueio automatico
// por falta de credito (reconcile/loop.go/credit/recharge.go).
// ip so e necessario para block=true (a regra de download precisa do
// IP atual); no unblock a remocao e so por comentario, sem IP.
func ApplyTrafficBlock(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac, ip string, block bool) {
	iface, err := settings.WifiInterface(ctx, db)
	if err != nil {
		log.Printf("[backend] bloqueio de trafego persistido, mas nao foi possivel ler WIFI_INTERFACE: %v", err)
		return
	}
	if err := ApplyTrafficBlockRequest(ctx, worker, iface, mac, ip, block); err != nil {
		log.Printf("[backend] bloqueio de trafego persistido, mas aplicacao ao vivo de %s falhou: %v", mac, err)
	}
}

func ApplyTrafficBlockRequest(ctx context.Context, worker *workerapi.Client, iface, mac, ip string, block bool) error {
	path := "/hotspot/trafficunblock"
	payload := map[string]string{"interface": iface, "mac": mac}
	if block {
		path = "/hotspot/trafficblock"
		payload["ip"] = ip
	}
	return worker.Call(ctx, http.MethodPost, path, payload, nil)
}

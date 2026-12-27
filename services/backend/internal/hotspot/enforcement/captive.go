package enforcement

import (
	"context"
	"database/sql"
	"log"
	"net/http"

	"bindnet/backend/internal/hotspot/store/settings"
	"bindnet/backend/internal/workerapi"
)

// ApplyCaptiveRedirect liga/desliga o redirecionamento
// automatico do portal cativo para um MAC bloqueado por falta de
// credito (nunca para o bloqueio manual do admin, ver
// services/worker/controller/captive_portal.go) - best-effort, so
// loga em falha, ja que o bloqueio de trafego em si (ApplyTrafficBlock)
// e a garantia principal e ja foi aplicado separadamente.
func ApplyCaptiveRedirect(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac string, enable bool) {
	iface, err := settings.WifiInterface(ctx, db)
	if err != nil {
		return
	}
	if !enable {
		if err := worker.Call(ctx, http.MethodPost, "/hotspot/captiveportal/disable", map[string]string{"interface": iface, "mac": mac}, nil); err != nil {
			log.Printf("[backend] falha ao desligar portal cativo de %s: %v", mac, err)
		}
		return
	}
	portalURL := hotspotPortalURL()
	if err := worker.Call(ctx, http.MethodPost, "/hotspot/captiveportal/enable",
		map[string]string{"interface": iface, "mac": mac, "portalUrl": portalURL}, nil); err != nil {
		log.Printf("[backend] falha ao ligar portal cativo de %s: %v", mac, err)
	}
}

// hotspotPortalURL devolve o endereco publico dedicado do portal. O
// redirect deve passar pelo nginx-ui/gateway com este Host, nunca pela
// porta direta do frontend: e o hostname que separa o portal da area
// administrativa.
func hotspotPortalURL() string {
	return "http://bindnet.local.com/"
}

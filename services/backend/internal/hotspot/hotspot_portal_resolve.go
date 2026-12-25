package hotspot

import (
	"bindnet/backend/internal/hotspot/store"
	"bindnet/backend/internal/platform/requestip"
	"bindnet/backend/internal/workerapi"
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"
)

func resolvePortalMAC(ctx context.Context, r *http.Request, db *sql.DB, worker *workerapi.Client) (string, error) {
	return portalMACByIP(ctx, clientIPFromRequest(r), db, worker, 3)
}

func portalMACByIP(ctx context.Context, ip string, db *sql.DB, worker *workerapi.Client, attempts int) (string, error) {
	if ip == "" {
		log.Printf("[backend] portal: nao foi possivel ler o IP de origem da requisicao (X-Forwarded-For/RemoteAddr ausentes)")
		return "", errPortalDeviceNotIdentified
	}

	iface, err := store.HotspotWifiInterface(ctx, db)
	if err != nil {
		log.Printf("[backend] portal: falha ao ler WIFI_INTERFACE para identificar %s: %v", ip, err)
		return "", errPortalDeviceNotIdentified
	}

	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Second)
		}
		clients, err := liveHotspotClients(ctx, worker, iface)
		if err != nil {
			lastErr = err
			continue
		}
		lastErr = nil
		for _, client := range clients {
			if client.IP == ip {
				return client.MAC, nil
			}
		}
	}
	if lastErr != nil {
		log.Printf("[backend] portal: falha ao listar clientes do hotspot ao identificar %s: %v", ip, lastErr)
	} else {
		log.Printf("[backend] portal: IP %s nao encontrado na lista de clientes ao vivo do hotspot apos %d tentativas", ip, attempts)
	}
	return "", errPortalDeviceNotIdentified
}

// hotspotPortalURL devolve o endereco publico dedicado do portal. O
// redirect deve passar pelo nginx-ui/gateway com este Host, nunca pela
// porta direta do frontend: e o hostname que separa o portal da area
// administrativa.
func hotspotPortalURL() string {
	return "http://bindnet.local.com/"
}

func clientIPFromRequest(r *http.Request) string {
	return requestip.ClientIP(r)
}

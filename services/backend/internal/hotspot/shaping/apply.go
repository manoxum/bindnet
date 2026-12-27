// Package shaping aplica as taxas e a contagem de trafego no worker.
package shaping

import (
	"context"
	"log"
	"net/http"
	"time"

	"bindnet/backend/internal/workerapi"
)

type shapingGlobalPayload struct {
	Interface string `json:"interface"`
}

// ApplyGlobal garante so a contagem agregada de todo o hotspot
// (regras iptables bn-global-up/down) - nao existe mais teto/cota
// global (removido, ver RULE.md), o admin so configura taxa/cota por
// dispositivo ou perfil (profiles/device_limit_routes.go/profiles/routes.go).
// Mantida (chamada todo ciclo por reconcileGlobal e no boot do hotspot
// por Reapply) so para alimentar o velocimetro/grafico
// geral (useGlobalStats/useGlobalSpeedHistory no frontend) - sem essa
// reaplicacao periodica, se as regras se perdessem uma vez (ex.:
// container do hotspot reiniciado), o painel travava em 0bps
// indefinidamente.
func ApplyGlobal(ctx context.Context, worker *workerapi.Client, iface string) error {
	return worker.Call(ctx, http.MethodPost, "/hotspot/shaping/global", shapingGlobalPayload{Interface: iface}, nil)
}

// Reapply recria a contagem agregada global (chain/regras
// bn-global-up/down) depois que o hotspot sobe (mesmo retry com backoff
// de blocklist.Reapply, ja que ap0/bn-uplink podem demorar alguns
// segundos para existir). As classes por dispositivo sao recriadas
// naturalmente pelo loop de reconciliacao assim que cada cliente
// conectado reaparecer.
func Reapply(ctx context.Context, worker *workerapi.Client, iface string) {
	var lastErr error
	for attempt := 0; attempt < 6; attempt++ {
		lastErr = ApplyGlobal(ctx, worker, iface)
		if lastErr == nil {
			break
		}
		time.Sleep(time.Second)
	}
	if lastErr != nil {
		log.Printf("[backend] reaplicacao da contagem global falhou: %v", lastErr)
	}
}

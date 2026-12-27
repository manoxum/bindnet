// Package lifecycle liga, para e reaplica o servico do hotspot.
package lifecycle

import (
	"context"
	"database/sql"
	"net/http"

	"bindnet/backend/internal/hotspot/store/settings"
	"bindnet/backend/internal/workerapi"
)

// StartReasonManual/StartReasonAuto viajam junto com a configuracao no
// corpo de /hotspot/start e /hotspot/apply (chave interna
// _START_REASON, nunca gravada no banco) so pra o entrypoint do hotspot
// saber se pode desbloquear o radio via rfkill: religar um radio que o
// usuario acabou de desligar no sistema faria o interruptor de Wi-Fi
// dele parar de funcionar enquanto o hotspot estivesse ligado. Ver
// ensure_wifi_radio_unblocked em
// services/worker/hotspot/regulatory.sh.
const (
	StartReasonManual = "manual"
	StartReasonAuto   = "auto"
)

func ApplyRuntimeConfig(ctx context.Context, db *sql.DB, worker *workerapi.Client, reason string) error {
	config, err := hotspotConfigWithStartReason(ctx, db, worker, reason)
	if err != nil {
		return err
	}
	return worker.Call(ctx, http.MethodPost, "/hotspot/apply", config, nil)
}

func startHotspotRuntimeConfig(ctx context.Context, db *sql.DB, worker *workerapi.Client, reason string) error {
	config, err := hotspotConfigWithStartReason(ctx, db, worker, reason)
	if err != nil {
		return err
	}
	return worker.Call(ctx, http.MethodPost, "/hotspot/start", config, nil)
}

func hotspotConfigWithStartReason(ctx context.Context, db *sql.DB, worker *workerapi.Client, reason string) (map[string]string, error) {
	// Antes de ler a configuracao: e na subida que o canal da rede
	// ancora importa, e e o unico momento em que da pra corrigi-lo sem
	// derrubar clientes (ver refreshAnchorChannel em lifecycle/anchor.go).
	refreshAnchorChannel(ctx, db, worker)

	config, err := settings.Runtime(ctx, db)
	if err != nil {
		return nil, err
	}
	config["_START_REASON"] = reason
	return config, nil
}

package shaping

import (
	"context"
	"database/sql"
	"log"
	"net/http"

	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
	"bindnet/backend/internal/hotspot/store/settings"
	"bindnet/backend/internal/hotspot/store/trafficstore"
	"bindnet/backend/internal/workerapi"
)

// rateLimit e um par valor+unidade de taxa, o shape que trafega do
// Postgres ate o tc no worker sem normalizar pra uma unidade comum -
// Value nil = sem limite (Unit e ignorada nesse caso).
type rateLimit struct {
	Value *float64            `json:"value"`
	Unit  limitstore.RateUnit `json:"unit"`
}

// effectiveDeviceRates decide a taxa que deve valer agora para um
// dispositivo: sempre a taxa configurada (download/upload), Value nil
// (sem classe HTB dedicada, so contagem) se nao houver nenhuma. Taxa e
// independente do limitstore.LimitType (requisito confirmado com o admin) - cota
// de dispositivo/perfil nunca throttla: estourar um periodo
// configurado e bloqueio rigido (ver quota.ReconcileDevice em
// quota/reconcile.go), nao reducao de taxa.
func effectiveDeviceRates(limits limitstore.Limits) (download, upload rateLimit) {
	return rateLimit{limits.DownloadRateValue, limits.DownloadRateUnit},
		rateLimit{limits.UploadRateValue, limits.UploadRateUnit}
}

type shapingDevicePayload struct {
	Interface         string              `json:"interface"`
	MAC               string              `json:"mac"`
	IP                string              `json:"ip"`
	Fwmark            int                 `json:"fwmark"`
	DownloadRateValue *float64            `json:"downloadRateValue"`
	DownloadRateUnit  limitstore.RateUnit `json:"downloadRateUnit"`
	UploadRateValue   *float64            `json:"uploadRateValue"`
	UploadRateUnit    limitstore.RateUnit `json:"uploadRateUnit"`
}

// EnsureDevice calcula a taxa efetiva do dispositivo e manda o
// worker garantir contagem + (se houver taxa) classe HTB dedicada -
// chamada tanto ao salvar um limite quanto a cada ciclo do loop de
// reconciliacao (reenviar o IP atual resolve renovacao de DHCP sem o
// worker guardar estado).
func EnsureDevice(ctx context.Context, db *sql.DB, worker *workerapi.Client, iface, mac, ip string) error {
	fwmark, err := trafficstore.GetOrCreateDeviceFwmark(db, mac)
	if err != nil {
		return err
	}
	limits, err := profilestore.EffectiveDeviceLimits(db, mac)
	if err != nil {
		return err
	}
	download, upload := effectiveDeviceRates(limits)
	return worker.Call(ctx, http.MethodPost, "/hotspot/shaping/device", shapingDevicePayload{
		Interface:         iface,
		MAC:               mac,
		IP:                ip,
		Fwmark:            fwmark,
		DownloadRateValue: download.Value,
		DownloadRateUnit:  download.Unit,
		UploadRateValue:   upload.Value,
		UploadRateUnit:    upload.Unit,
	}, nil)
}

// ApplyDeviceLive e o equivalente de applyGlobalShapingLive
// para um dispositivo especifico - so age se ele estiver conectado
// agora (senao nao ha IP pra aplicar; o loop de reconciliacao cuida
// quando ele aparecer).
func ApplyDeviceLive(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac string) {
	iface, err := settings.WifiInterface(ctx, db)
	if err != nil {
		log.Printf("[backend] limite do dispositivo %s persistido, mas nao foi possivel ler WIFI_INTERFACE: %v", mac, err)
		return
	}
	ip, found := connected.IPOf(ctx, worker, iface, mac)
	if !found {
		return
	}
	if err := EnsureDevice(ctx, db, worker, iface, mac, ip); err != nil {
		log.Printf("[backend] limite do dispositivo %s persistido, mas aplicacao ao vivo falhou: %v", mac, err)
	}
}

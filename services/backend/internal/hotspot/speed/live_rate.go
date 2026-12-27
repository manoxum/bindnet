package speed

import (
	"context"
	"database/sql"
	"sync"
	"time"

	"bindnet/backend/internal/hotspot/shaping"
	"bindnet/backend/internal/workerapi"
)

// liveStatsCache guarda a ultima leitura de contadores por dispositivo
// (em memoria, nunca no Postgres - o poll de 2-3s da pagina de detalhe
// nao deve gerar escrita a cada request; so o loop de reconciliacao
// persiste o acumulado do periodo).
var (
	liveStatsMu    sync.Mutex
	liveStatsCache = map[string]liveStatsEntry{}
)

type liveStatsEntry struct {
	at       time.Time
	download uint64
	upload   uint64
}

// trackedDeviceRate garante a regra de contagem do dispositivo e
// devolve a taxa calculada desde a ultima leitura.
func trackedDeviceRate(ctx context.Context, db *sql.DB, worker *workerapi.Client, iface, mac, ip string) (hotspotDeviceStatsResponse, error) {
	if err := shaping.EnsureDevice(ctx, db, worker, iface, mac, ip); err != nil {
		return hotspotDeviceStatsResponse{}, err
	}
	download, upload, err := shaping.ReadStats(ctx, worker, mac)
	if err != nil {
		return hotspotDeviceStatsResponse{}, err
	}
	return computeLiveRate(mac, download, upload), nil
}

// computeLiveRate compara a leitura atual com a anterior (cache em
// memoria) e devolve bytes/segundo - primeira leitura de um
// dispositivo sempre devolve zero, pois ainda nao ha uma leitura
// anterior para comparar.
func computeLiveRate(key string, download, upload uint64) hotspotDeviceStatsResponse {
	now := time.Now()
	liveStatsMu.Lock()
	defer liveStatsMu.Unlock()
	previous, found := liveStatsCache[key]
	liveStatsCache[key] = liveStatsEntry{at: now, download: download, upload: upload}
	if !found {
		return hotspotDeviceStatsResponse{}
	}
	elapsed := now.Sub(previous.at).Seconds()
	if elapsed <= 0 {
		return hotspotDeviceStatsResponse{}
	}
	return hotspotDeviceStatsResponse{
		DownloadBps: float64(diffUint64(previous.download, download)) / elapsed,
		UploadBps:   float64(diffUint64(previous.upload, upload)) / elapsed,
	}
}

// diffUint64 trata um contador atual menor que o anterior (regra de
// contagem recriada) como zero de diferenca em vez de "negativo" -
// evita um pico de taxa artificial na leitura seguinte a um reset.
func diffUint64(previous, current uint64) uint64 {
	if current < previous {
		return 0
	}
	return current - previous
}

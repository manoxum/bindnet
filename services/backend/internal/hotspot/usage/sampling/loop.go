// Package sampling le os contadores a cada segundo e debita credito, tempo e cota.
package sampling

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/speed"
	"bindnet/backend/internal/hotspot/store/credittrace"
	"bindnet/backend/internal/hotspot/store/settings"
	"bindnet/backend/internal/workerapi"
)

// StartLoop mede o trafego de cada dispositivo
// conectado numa cadencia bem mais curta que reconcile.StartLoop
// (services/backend/internal/hotspot/reconcile/loop.go, 15s - la o custo e reaplicar
// shaping/blocklist, que nao precisa de mais que isso). O grafico de
// velocidade do dispositivo (DeviceSpeedChart.tsx) so mostra uma
// tendencia real se cada ponto vier de uma amostra curta - com uma
// leitura a cada 15s, uma rajada breve de trafego se dissolvia na
// media do intervalo inteiro. Roda para sempre (goroutine de fundo,
// iniciada em main.go); erros por dispositivo so logam e nao abortam o
// ciclo inteiro.
func StartLoop(db *sql.DB, worker *workerapi.Client, creditTrace *credittrace.Client, speedHistory *speed.HistoryStore, interval time.Duration) {
	ctx := context.Background()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	var gate usageSamplingGate
	for now := range ticker.C {
		if !gate.due(now) {
			continue
		}
		gate.observe(now, sampleHotspotUsageOnce(ctx, db, worker, creditTrace, speedHistory))
	}
}

// usageSamplingIdleRecheck e de quanto em quanto tempo a amostragem volta
// a perguntar pelo hotspot enquanto ele esta parado (ou o worker nao
// responde). Cada pergunta custa ao worker tres processos "docker"
// (ps/inspect/exec) mais um script dentro do contentor; a 1s isso
// mantinha o dockerd ocupado o tempo todo sem haver nada para medir.
const usageSamplingIdleRecheck = 5 * time.Second

// usageSamplingGate so deixa passar um tick depois do intervalo de
// repouso quando a ultima amostra encontrou o hotspot parado. Com o
// hotspot no ar nao ha repouso: cada tick amostra, como antes.
type usageSamplingGate struct {
	idleUntil time.Time
}

func (g *usageSamplingGate) due(now time.Time) bool { return !now.Before(g.idleUntil) }

func (g *usageSamplingGate) observe(now time.Time, running bool) {
	if running {
		g.idleUntil = time.Time{}
		return
	}
	g.idleUntil = now.Add(usageSamplingIdleRecheck)
}

// sampleHotspotUsageOnce devolve se o hotspot estava no ar.
func sampleHotspotUsageOnce(ctx context.Context, db *sql.DB, worker *workerapi.Client, creditTrace *credittrace.Client, speedHistory *speed.HistoryStore) bool {
	var status struct {
		Running bool `json:"running"`
	}
	if err := worker.Call(ctx, http.MethodGet, "/hotspot/status", nil, &status); err != nil || !status.Running {
		// Sem log aqui de proposito: com o hotspot desligado isso
		// dispara a cada tick desta amostragem curta, o que inundaria o
		// log sem trazer nada novo - reconcile.StartLoop ja
		// loga o mesmo tipo de falha na sua propria cadencia (15s).
		return false
	}

	if err := reconcileGlobalUsage(db, worker, speedHistory); err != nil {
		log.Printf("[backend] amostragem de trafego global falhou: %v", err)
	}

	iface, err := settings.WifiInterface(ctx, db)
	if err != nil {
		return true
	}
	clients, err := connected.List(ctx, worker, iface)
	if err != nil {
		return true
	}

	for _, client := range clients {
		if err := reconcileDeviceUsage(ctx, db, worker, creditTrace, speedHistory, client.MAC, client.IP); err != nil {
			log.Printf("[backend] amostragem de trafego do dispositivo %s falhou: %v", client.MAC, err)
		}
	}
	return true
}

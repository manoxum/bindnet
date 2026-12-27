// Package speed mede a velocidade ao vivo e guarda o historico recente em memoria.
//
// speed/history.go guarda, em memoria do proprio
// processo, uma amostra de velocidade (bytes/s) por dispositivo a cada
// ciclo de reconciliacao - alimenta o grafico de linha do detalhe do
// dispositivo (janela selecionavel, de 1 min a 1 dia). Deliberadamente
// nao persistido (Postgres/Mongo): nao ha motivo pra sobreviver a um
// restart do backend, e o stack roda como instalacao unica (sem
// multiplas replicas do backend, poucos dispositivos) - estado em
// memoria de processo e seguro e barato aqui, mesma logica que ja vale
// pra nao usar Redis como fonte de verdade (ver RULE.md). Sem
// downsampling de proposito: 1 amostra/s por 24h sao ~86400 pontos por
// MAC rastreado, tranquilo pra memoria numa instalacao unica - o
// frontend e quem reduz a cadencia de poll pra janelas longas (ver
// useDeviceSpeedHistory em useHotspotQueries.ts), nao o backend.
package speed

import (
	"sync"
	"time"
)

const deviceSpeedHistoryRetention = 24 * time.Hour

// GlobalKey e a chave sentinela usada pra guardar a
// amostra de velocidade GLOBAL (todo trafego do hotspot, nao um
// dispositivo) no mesmo HistoryStore usado por dispositivo -
// nunca colide com um MAC real (connected.NormalizeMAC nunca devolve esse
// formato). Gravada por reconcileGlobalUsage (usage/sampling/loop.go),
// lida pela rota /api/hotspot/limits/global/speed-history abaixo.
const GlobalKey = "__global__"

type speedSample struct {
	At          time.Time `json:"at"`
	DownloadBps float64   `json:"downloadBps"`
	UploadBps   float64   `json:"uploadBps"`
}

type macSpeedHistory struct {
	lastAt  time.Time
	samples []speedSample
}

// HistoryStore e seguro para uso concorrente: o loop de
// reconciliacao escreve (goroutine unica, sequencial por dispositivo)
// enquanto handlers HTTP leem (uma goroutine por requisicao).
type HistoryStore struct {
	mu      sync.Mutex
	history map[string]*macSpeedHistory
}

func NewHistoryStore() *HistoryStore {
	return &HistoryStore{history: map[string]*macSpeedHistory{}}
}

// record calcula a taxa a partir do tempo real decorrido desde a
// ultima amostra deste MAC (nao de um intervalo fixo assumido - mais
// robusto a ciclos de reconciliacao que atrasam). A primeira amostra de
// um MAC nunca tem uma taxa valida ainda (sem baseline) - so guarda o
// instante, sem plotar ponto nenhum. Aproveita a chamada pra podar
// amostras e MACs inteiros que passaram da retencao, evitando
// crescimento sem limite do mapa em instalacoes de longa duracao.
func (s *HistoryStore) Record(mac string, deltaDownloadBytes, deltaUploadBytes int64, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	h, found := s.history[mac]
	if !found {
		h = &macSpeedHistory{}
		s.history[mac] = h
	}
	if !h.lastAt.IsZero() {
		elapsed := at.Sub(h.lastAt).Seconds()
		if elapsed > 0 {
			h.samples = append(h.samples, speedSample{
				At:          at,
				DownloadBps: float64(deltaDownloadBytes) / elapsed,
				UploadBps:   float64(deltaUploadBytes) / elapsed,
			})
		}
	}
	h.lastAt = at

	cutoff := at.Add(-deviceSpeedHistoryRetention)
	h.samples = pruneOldSamples(h.samples, cutoff)
	for m, entry := range s.history {
		if entry.lastAt.Before(cutoff) {
			delete(s.history, m)
		}
	}
}

func pruneOldSamples(samples []speedSample, cutoff time.Time) []speedSample {
	firstValid := 0
	for firstValid < len(samples) && samples[firstValid].At.Before(cutoff) {
		firstValid++
	}
	return samples[firstValid:]
}

// snapshot devolve uma copia das amostras dentro da janela pedida (do
// mais antigo pro mais recente, mesma ordem cronologica ja usada por
// SessionConsumptionChart.tsx no frontend).
func (s *HistoryStore) snapshot(mac string, window time.Duration) []speedSample {
	s.mu.Lock()
	defer s.mu.Unlock()

	h, found := s.history[mac]
	if !found {
		return []speedSample{}
	}
	cutoff := time.Now().Add(-window)
	result := make([]speedSample, 0, len(h.samples))
	for _, sample := range h.samples {
		if !sample.At.Before(cutoff) {
			result = append(result, sample)
		}
	}
	return result
}

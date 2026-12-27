// Package reconcile e o laco que mantem o hotspot e os dispositivos no estado desejado.
package reconcile

import (
	"context"
	"database/sql"
	"log"
	"time"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/hotspot/blocklist"
	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/content/effective"
	"bindnet/backend/internal/hotspot/credit/ledger"
	"bindnet/backend/internal/hotspot/enforcement"
	"bindnet/backend/internal/hotspot/firewall"
	"bindnet/backend/internal/hotspot/isolation"
	"bindnet/backend/internal/hotspot/shaping"
	"bindnet/backend/internal/hotspot/store/sessionstore"
	"bindnet/backend/internal/hotspot/store/settings"
	"bindnet/backend/internal/hotspot/timelimit/budget"
	"bindnet/backend/internal/workerapi"
)

// StartLoop e o unico lugar que decide "quando"
// aplicar shaping/cota/credito - o worker so executa comandos
// idempotentes sob demanda, mesma filosofia de blocklist.Reapply.
// Roda para sempre (goroutine de fundo, iniciada em main.go); erros por
// dispositivo so logam e nao abortam o ciclo inteiro.
func StartLoop(db *sql.DB, worker *workerapi.Client, audit *audit.Client, interval time.Duration) {
	ctx := context.Background()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	// Zero = nao esta em "starting" agora. Estado local do laco, nao do
	// pacote: so este laco observa a transicao.
	var startingSince time.Time
	for range ticker.C {
		reconcileHotspotOnce(ctx, db, worker, audit, &startingSince)
	}
}

func reconcileHotspotOnce(ctx context.Context, db *sql.DB, worker *workerapi.Client, audit *audit.Client, startingSince *time.Time) {
	// Estado do servico primeiro: nao ha o que reconciliar por dispositivo
	// enquanto o AP nao estiver realmente no ar.
	if !reconcileHotspotService(ctx, db, worker, audit, startingSince) {
		return
	}

	iface, err := settings.WifiInterface(ctx, db)
	if err != nil {
		log.Printf("[backend] reconciliacao: falha ao ler WIFI_INTERFACE: %v", err)
		return
	}
	clients, err := connected.List(ctx, worker, iface)
	if err != nil {
		log.Printf("[backend] reconciliacao: falha ao listar clientes do hotspot: %v", err)
		return
	}

	liveMacs := make([]string, len(clients))
	for i, client := range clients {
		liveMacs[i] = client.MAC
	}
	if err := sessionstore.CloseStale(db, liveMacs); err != nil {
		log.Printf("[backend] reconciliacao: falha ao fechar sessoes desconectadas: %v", err)
	}

	for _, client := range clients {
		if err := reconcileDeviceShaping(ctx, db, worker, iface, client.MAC, client.IP); err != nil {
			log.Printf("[backend] reconciliacao do dispositivo %s falhou: %v", client.MAC, err)
		}
	}

	if err := reconcileGlobal(ctx, worker, iface); err != nil {
		log.Printf("[backend] reconciliacao global falhou: %v", err)
	}
	// Reaplica o isolamento todo ciclo, mesmo espirito do shaping: e o
	// que cobre cliente novo conectando, renovacao de DHCP e regra
	// perdida por reinicio do container - tudo idempotente no worker.
	isolation.ApplyLive(ctx, db, worker)
	// VPN por dispositivo (pacote vpn, via gancho): mesmo retrato de clientes.
	runReconcileHooks(ctx, db, iface, clients)
	// Zonas wan/local do firewall: mesmo ciclo, tambem idempotentes.
	firewall.ApplyLive(ctx, db, worker)
	// Mapa IP->plano de conteudo (lido pelo dns-provider) - cobre
	// cliente novo conectando e renovacao de DHCP, mesmo ciclo.
	if err := effective.PublishBindings(ctx, db, worker); err != nil {
		log.Printf("[backend] publicacao do mapa IP->plano de conteudo falhou: %v", err)
	}
	// Reforco de DNS (forcar :53 + DoH/DoT) - ligado so quando ha plano
	// de conteudo em uso; idempotente no worker.
	effective.ApplyDNSForceLive(ctx, db, worker)
	if err := ledger.ApplyAutomaticRecharges(db); err != nil {
		log.Printf("[backend] recarga automatica de credito falhou: %v", err)
	}
	if err := budget.ApplyAutomaticRecharges(db); err != nil {
		log.Printf("[backend] recarga automatica de tempo falhou: %v", err)
	}
}

// reconcileDeviceShaping reaplica shaping (resolve renovacao de DHCP
// sozinho, reenviando o IP atual) e ativa/desativa bloqueio manual em
// modo "traffic" - roda no ciclo de 15s (StartLoop).
// A leitura de trafego/velocidade/cota/credito, que precisa de cadencia
// bem mais curta pra alimentar o grafico "ao vivo", roda separada em
// reconcileDeviceUsage (usage/sampling/loop.go).
func reconcileDeviceShaping(ctx context.Context, db *sql.DB, worker *workerapi.Client, iface, mac, ip string) error {
	if err := sessionstore.EnsureOpen(db, mac); err != nil {
		return err
	}
	if err := shaping.EnsureDevice(ctx, db, worker, iface, mac, ip); err != nil {
		return err
	}

	// Auto-cura do bloqueio manual em modo "traffic": reforca a cada
	// ciclo pelo mesmo motivo do bloqueio por credito (a regra de
	// download some se o hotspot reiniciar, e o IP pode mudar numa
	// renovacao de DHCP sem restart nenhum).
	if mode, blocked, err := blocklist.BlockedMode(db, mac); err != nil {
		return err
	} else if blocked && mode == "traffic" {
		enforcement.ApplyTrafficBlock(ctx, db, worker, mac, ip, true)
	}
	return nil
}

// reconcileGlobal reaplica todo ciclo as regras de contagem agregada
// global (bn-global-up/down) - unica reaplicacao periodica delas: sem
// isso, se elas se perdessem uma vez (ex.: container do hotspot
// reiniciado), o velocimetro/grafico geral (useGlobalStats/
// useGlobalSpeedHistory) travava em 0bps indefinidamente.
// shaping.ApplyGlobal/ensureGlobalCounterRule ja sao idempotentes, mesmo
// espirito de shaping.EnsureDevice (chamada todo ciclo por dispositivo,
// ver reconcileDeviceShaping acima). Nao existe mais teto/cota global
// aqui (removido, ver RULE.md) - o acumulado por dispositivo continua
// sendo gravado separado, a 1s, em reconcileGlobalUsage
// (usage/sampling/loop.go), so pra alimentar a velocidade ao vivo.
func reconcileGlobal(ctx context.Context, worker *workerapi.Client, iface string) error {
	return shaping.ApplyGlobal(ctx, worker, iface)
}

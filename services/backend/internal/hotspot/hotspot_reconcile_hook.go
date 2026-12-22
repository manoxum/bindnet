package hotspot

import (
	"bindnet/backend/internal/hotspot/store"
	"context"
	"database/sql"
	"log"
	"sync"
)

// LiveClient e um cliente do hotspot ligado agora (MAC normalizado + IP).
type LiveClient struct {
	MAC string
	IP  string
}

type reconcileHook func(ctx context.Context, iface string, clients []LiveClient)

// Funcoes de outros pacotes (ex.: VPN) que precisam do mesmo retrato de
// clientes ligados a cada ciclo de reconciliacao, sem que o pacote delas
// importe o hotspot (evita ciclo de import). O laco ja corre quando o
// registo acontece, dai o mutex.
var (
	hooksMu        sync.Mutex
	reconcileHooks []reconcileHook
)

// RegisterReconcileHook regista uma funcao chamada em todo ciclo (15 s) com o
// hotspot no ar.
func RegisterReconcileHook(hook func(ctx context.Context, iface string, clients []LiveClient)) {
	hooksMu.Lock()
	defer hooksMu.Unlock()
	reconcileHooks = append(reconcileHooks, hook)
}

func runReconcileHooks(ctx context.Context, db *sql.DB, iface string, clients []workerHotspotClient) {
	hooksMu.Lock()
	hooks := append([]reconcileHook(nil), reconcileHooks...)
	hooksMu.Unlock()
	if len(hooks) == 0 {
		return
	}
	live, err := unblockedClients(db, clients)
	if err != nil {
		// Sem saber quem esta bloqueado nao se encaminha ninguem: os clientes
		// ficam no caminho direto, onde os bloqueios do hotspot se aplicam.
		log.Printf("[backend] ganchos de reconciliacao: falha ao ler bloqueios, sem encaminhar ninguem: %v", err)
		live = nil
	}
	for _, hook := range hooks {
		hook(ctx, iface, live)
	}
}

// unblockedClients tira os dispositivos bloqueados (manual, credito, cota ou
// tempo). Os bloqueios do hotspot casam "-o <uplink>": o trafego que sai por
// outro lado (VPN) nao seria travado por eles, por isso um dispositivo bloqueado
// nunca e encaminhado - fica no caminho direto, onde o DROP vale.
func unblockedClients(db *sql.DB, clients []workerHotspotClient) ([]LiveClient, error) {
	manual, err := hotspotBlockedSet(db)
	if err != nil {
		return nil, err
	}
	credit, err := hotspotCreditBlockedSet(db)
	if err != nil {
		return nil, err
	}
	quota, err := store.HotspotQuotaBlockedSet(db)
	if err != nil {
		return nil, err
	}
	timed, err := timeBlockedSet(db)
	if err != nil {
		return nil, err
	}
	live := make([]LiveClient, 0, len(clients))
	for _, c := range clients {
		if store.DeviceBlockReason(c.MAC, manual, credit, quota) != store.BlockReasonNone || timed[c.MAC] {
			continue
		}
		live = append(live, LiveClient{MAC: c.MAC, IP: c.IP})
	}
	return live, nil
}

func timeBlockedSet(db *sql.DB) (map[string]bool, error) {
	rows, err := db.Query(`SELECT mac_address FROM hotspot_device_time WHERE blocked_by_time`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var mac string
		if err := rows.Scan(&mac); err != nil {
			return nil, err
		}
		out[mac] = true
	}
	return out, rows.Err()
}

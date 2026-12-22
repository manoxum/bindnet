package inventory

import (
	"context"
	"database/sql"
	"log"
	"time"

	"bindnet/backend/internal/hotspot"
	"bindnet/backend/internal/notify"
	"bindnet/backend/internal/workerapi"
)

type neighbor struct {
	IP        string `json:"ip"`
	MAC       string `json:"mac"`
	Interface string `json:"interface"`
}

// StartSamplingLoop le a tabela ARP do host pelo worker a cada intervalo e
// atualiza o inventario. So leitura: nao faz varrimento ativo da rede.
func StartSamplingLoop(ctx context.Context, db *sql.DB, worker *workerapi.Client, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := sampleOnce(ctx, db, worker); err != nil {
			log.Printf("[backend] inventario: falha ao ler vizinhos da rede: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func sampleOnce(ctx context.Context, db *sql.DB, worker *workerapi.Client) error {
	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var neighbors []neighbor
	if err := worker.Call(callCtx, "GET", "/lan/neighbors", nil, &neighbors); err != nil {
		return err
	}
	// Inventario vazio = primeira leitura: tudo seria "novo", por isso nao
	// avisa (evita uma rajada de notificacoes na instalacao).
	var known int
	if err := db.QueryRowContext(callCtx, `SELECT count(*) FROM lan_devices`).Scan(&known); err != nil {
		return err
	}
	for _, n := range neighbors {
		vendor := hotspot.LocalMACVendor(n.MAC)
		inserted, err := upsertSeen(callCtx, db, n.MAC, n.IP, n.Interface, vendor)
		if err != nil {
			return err
		}
		if inserted && known > 0 {
			notifyNewDevice(ctx, db, n, vendor)
		}
	}
	return nil
}

// notifyNewDevice avisa (se ligado nas notificacoes) que um MAC nunca visto
// apareceu na rede.
func notifyNewDevice(ctx context.Context, db *sql.DB, n neighbor, vendor string) {
	cfg, err := notify.Load(ctx, db)
	if err != nil || !cfg.AlertNewDevice {
		return
	}
	if vendor == "" {
		vendor = "fabricante desconhecido"
	}
	notify.Send(ctx, db, "📶 Dispositivo novo na rede", n.MAC+" ("+vendor+") com o IP "+n.IP+" em "+n.Interface+".")
}

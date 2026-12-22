package querylog

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"
)

const (
	batchInterval  = 2 * time.Second
	maxBatch       = 500
	configInterval = 10 * time.Second
	pruneInterval  = 5 * time.Minute
	// maxRows limita a tabela mesmo dentro da retencao (rede muito ativa).
	maxRows = 200000
)

// Start le a configuracao periodicamente, grava lotes e apaga o que passou
// da retencao. Bloqueia; chamar numa goroutine.
func (r *Recorder) Start(db *sql.DB) {
	batch := make([]Entry, 0, maxBatch)
	flush := time.NewTicker(batchInterval)
	config := time.NewTicker(configInterval)
	prune := time.NewTicker(pruneInterval)
	defer flush.Stop()
	defer config.Stop()
	defer prune.Stop()
	retention := r.loadConfig(db)
	for {
		select {
		case entry := <-r.entries:
			batch = append(batch, entry)
			if len(batch) >= maxBatch {
				batch = r.flush(db, batch)
			}
		case <-flush.C:
			batch = r.flush(db, batch)
		case <-config.C:
			retention = r.loadConfig(db)
		case <-prune.C:
			pruneOld(db, retention)
		}
	}
}

func (r *Recorder) loadConfig(db *sql.DB) int {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var enabled bool
	retention := 24
	err := db.QueryRowContext(ctx, `SELECT enabled, retention_hours FROM dns_query_log_config WHERE id = 1`).Scan(&enabled, &retention)
	if err != nil && err != sql.ErrNoRows {
		log.Printf("[dns-provider] registo de consultas: falha ao ler configuracao: %v", err)
		return retention
	}
	if r.enabled.Swap(enabled) != enabled {
		log.Printf("[dns-provider] registo de consultas %s", map[bool]string{true: "ligado", false: "desligado"}[enabled])
	}
	return retention
}

func (r *Recorder) flush(db *sql.DB, batch []Entry) []Entry {
	if len(batch) == 0 {
		return batch
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	query, args := insertQuery(batch)
	if _, err := db.ExecContext(ctx, query, args...); err != nil {
		log.Printf("[dns-provider] registo de consultas: falha ao gravar %d entradas: %v", len(batch), err)
	}
	if dropped := r.dropped.Swap(0); dropped > 0 {
		log.Printf("[dns-provider] registo de consultas: %d entradas descartadas (buffer cheio)", dropped)
	}
	return batch[:0]
}

func insertQuery(batch []Entry) (string, []any) {
	var sb strings.Builder
	sb.WriteString(`INSERT INTO dns_query_log (at, client_ip, view, name, qtype, rcode, kind, duration_ms) VALUES `)
	args := make([]any, 0, len(batch)*8)
	for i, e := range batch {
		if i > 0 {
			sb.WriteString(",")
		}
		n := i * 8
		fmt.Fprintf(&sb, "($%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d)", n+1, n+2, n+3, n+4, n+5, n+6, n+7, n+8)
		args = append(args, e.At, e.ClientIP, e.View, e.Name, e.QType, e.RCode, e.Kind, e.DurationMS)
	}
	return sb.String(), args
}

func pruneOld(db *sql.DB, retentionHours int) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, `DELETE FROM dns_query_log WHERE at < CURRENT_TIMESTAMP - make_interval(hours => $1)`, retentionHours); err != nil {
		log.Printf("[dns-provider] registo de consultas: falha ao apagar antigas: %v", err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM dns_query_log WHERE id <= (SELECT max(id) FROM dns_query_log) - $1`, maxRows); err != nil {
		log.Printf("[dns-provider] registo de consultas: falha ao limitar tamanho: %v", err)
	}
}

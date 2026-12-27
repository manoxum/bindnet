package backup

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"bindnet/backend/internal/backup/settings"
	"bindnet/backend/internal/backup/targets"
	"bindnet/backend/internal/notify"
)

// RunNow cria uma copia com a frase-passe guardada e envia-a a todos os
// destinos ligados, aplicando a retencao em cada um.
func (s *Service) RunNow(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg, err := settings.Load(ctx, s.db)
	if err != nil {
		return err
	}
	if cfg.Passphrase == "" {
		return errors.New("defina a frase-passe das copias automaticas")
	}
	dests := s.destinations(cfg)
	if len(dests) == 0 {
		return errors.New("nenhum destino ligado")
	}
	data, err := s.Build(ctx, cfg.Passphrase)
	if err != nil {
		settings.RecordRunResult(ctx, s.db, err.Error())
		return err
	}
	name := fileName(time.Now())
	var failures []string
	for _, dest := range dests {
		ref, err := dest.Upload(ctx, name, data)
		if err != nil {
			failures = append(failures, dest.Name()+": "+err.Error())
			continue
		}
		_, _ = s.db.ExecContext(ctx, `INSERT INTO backup_runs (destination, name, ref, size_bytes) VALUES ($1, $2, $3, $4)`,
			dest.Name(), name, ref, len(data))
		s.prune(ctx, dest, cfg.KeepCount)
	}
	errText := strings.Join(failures, "; ")
	settings.RecordRunResult(ctx, s.db, errText)
	if errText != "" {
		notify.Send(ctx, s.db, "⚠️ Cópia de segurança com falhas", errText)
		return errors.New(errText)
	}
	return nil
}

// prune apaga, no destino, as copias alem das keep mais recentes.
func (s *Service) prune(ctx context.Context, dest targets.Destination, keep int) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, ref FROM backup_runs WHERE destination = $1 ORDER BY created_at DESC OFFSET $2`, dest.Name(), keep)
	if err != nil {
		return
	}
	type old struct {
		id  int64
		ref string
	}
	var olds []old
	for rows.Next() {
		var o old
		if rows.Scan(&o.id, &o.ref) == nil {
			olds = append(olds, o)
		}
	}
	rows.Close()
	for _, o := range olds {
		if err := dest.Remove(ctx, o.ref); err != nil {
			log.Printf("[backend] copias: falha ao apagar copia antiga em %s: %v", dest.Name(), err)
			continue
		}
		_, _ = s.db.ExecContext(ctx, `DELETE FROM backup_runs WHERE id = $1`, o.id)
	}
}

// RunSchedule verifica a cada tick se o intervalo ja passou.
func (s *Service) RunSchedule(ctx context.Context, tick time.Duration) {
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cfg, err := settings.Load(ctx, s.db)
			if err != nil || !cfg.ScheduleEnabled || cfg.Passphrase == "" {
				continue
			}
			if cfg.LastRunAt != nil && time.Since(*cfg.LastRunAt) < time.Duration(cfg.IntervalHours)*time.Hour {
				continue
			}
			if err := s.RunNow(ctx); err != nil {
				log.Printf("[backend] copia de seguranca agendada: %v", err)
			} else {
				log.Println("[backend] copia de seguranca agendada concluida")
			}
		}
	}
}

package backup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"bindnet/backend/internal/blobstore"
	"bindnet/backend/internal/notify"
)

// Igual ao client_max_body_size do location /api/backup do nginx do frontend.
const maxBackupBytes = 64 << 20

// Service junta exportacao, cifra e destinos.
type Service struct {
	db    *sql.DB
	local localDestination
	mu    sync.Mutex // uma copia de cada vez
}

func NewService(db *sql.DB, blobs *blobstore.Store) *Service {
	return &Service{db: db, local: localDestination{blobs: blobs}}
}

func fileName(now time.Time) string {
	return "bindnet-" + now.UTC().Format("20060102-150405") + ".bnbk"
}

// Build exporta e cifra com a frase-passe dada.
func (s *Service) Build(ctx context.Context, passphrase string) ([]byte, error) {
	snap, err := Export(ctx, s.db)
	if err != nil {
		return nil, err
	}
	return Seal(passphrase, snap)
}

func (s *Service) destinations(cfg Config) []destination {
	var list []destination
	if cfg.LocalEnabled {
		list = append(list, s.local)
	}
	if cfg.WebDAVURL != "" {
		list = append(list, webdavDestination{baseURL: cfg.WebDAVURL, user: cfg.WebDAVUser, password: cfg.WebDAVPassword})
	}
	if cfg.GDriveRefreshToken != "" {
		list = append(list, gdriveDestination{clientID: cfg.GDriveClientID, clientSecret: cfg.GDriveClientSecret, refreshToken: cfg.GDriveRefreshToken})
	}
	return list
}

// RunNow cria uma copia com a frase-passe guardada e envia-a a todos os
// destinos ligados, aplicando a retencao em cada um.
func (s *Service) RunNow(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg, err := loadConfig(ctx, s.db)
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
		recordRunResult(ctx, s.db, err.Error())
		return err
	}
	name := fileName(time.Now())
	var failures []string
	for _, dest := range dests {
		ref, err := dest.upload(ctx, name, data)
		if err != nil {
			failures = append(failures, dest.name()+": "+err.Error())
			continue
		}
		_, _ = s.db.ExecContext(ctx, `INSERT INTO backup_runs (destination, name, ref, size_bytes) VALUES ($1, $2, $3, $4)`,
			dest.name(), name, ref, len(data))
		s.prune(ctx, dest, cfg.KeepCount)
	}
	errText := strings.Join(failures, "; ")
	recordRunResult(ctx, s.db, errText)
	if errText != "" {
		notify.Send(ctx, s.db, "⚠️ Cópia de segurança com falhas", errText)
		return errors.New(errText)
	}
	return nil
}

// prune apaga, no destino, as copias alem das keep mais recentes.
func (s *Service) prune(ctx context.Context, dest destination, keep int) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, ref FROM backup_runs WHERE destination = $1 ORDER BY created_at DESC OFFSET $2`, dest.name(), keep)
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
		if err := dest.remove(ctx, o.ref); err != nil {
			log.Printf("[backend] copias: falha ao apagar copia antiga em %s: %v", dest.name(), err)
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
			cfg, err := loadConfig(ctx, s.db)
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

// localBackups lista as copias guardadas em disco no servidor.
func (s *Service) localBackups(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, size_bytes, created_at FROM backup_runs WHERE destination = 'local' ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []map[string]any{}
	for rows.Next() {
		var id, size int64
		var name string
		var created time.Time
		if err := rows.Scan(&id, &name, &size, &created); err != nil {
			return nil, err
		}
		list = append(list, map[string]any{"id": fmt.Sprint(id), "name": name, "sizeBytes": size, "createdAt": created})
	}
	return list, rows.Err()
}

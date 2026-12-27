package backup

import (
	"context"
	"fmt"
	"log"
	"time"

	"bindnet/backend/internal/backup/archive"
	"bindnet/backend/internal/backup/settings"
)

// RestoreWithSafetyCopy guarda primeiro uma copia do estado atual em disco
// local (cifrada com a frase-passe das copias automaticas, ou com a do
// ficheiro a restaurar se ainda nao houver) e so depois restaura. Sem a
// copia de seguranca, nao restaura. A CA fica em memoria no backend:
// quem restaura tem de reiniciar o backend (o painel avisa).
func (s *Service) RestoreWithSafetyCopy(ctx context.Context, snap archive.Snapshot, restorePassphrase string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg, err := settings.Load(ctx, s.db)
	if err != nil {
		return "", err
	}
	passphrase := cfg.Passphrase
	if passphrase == "" {
		passphrase = restorePassphrase
	}
	data, err := s.Build(ctx, passphrase)
	if err != nil {
		return "", fmt.Errorf("copia do estado atual falhou, restauro cancelado: %w", err)
	}
	name := "antes-do-restauro-" + fileName(time.Now())
	ref, err := s.local.Upload(ctx, name, data)
	if err != nil {
		return "", fmt.Errorf("copia do estado atual falhou (disco), restauro cancelado: %w", err)
	}
	_, _ = s.db.ExecContext(ctx, `INSERT INTO backup_runs (destination, name, ref, size_bytes) VALUES ('local', $1, $2, $3)`, name, ref, len(data))
	if err := archive.Restore(ctx, s.db, snap); err != nil {
		return name, err
	}
	log.Printf("[backend] configuracao restaurada da copia de %s (estado anterior em %s)", snap.CreatedAt.Format(time.RFC3339), name)
	return name, nil
}

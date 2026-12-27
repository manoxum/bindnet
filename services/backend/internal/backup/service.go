// Package backup exporta e restaura a configuracao do Bindnet (tabelas de
// configuracao, segredos e saldos - nunca telemetria nem historico) num
// ficheiro cifrado com uma frase-passe, e envia copias agendadas para o
// disco local, WebDAV e/ou Google Drive.
package backup

import (
	"context"
	"database/sql"
	"sync"
	"time"

	"bindnet/backend/internal/backup/archive"
	"bindnet/backend/internal/backup/settings"
	"bindnet/backend/internal/backup/targets"
	"bindnet/backend/internal/blobstore"
)

// Service junta exportacao, cifra e destinos.
type Service struct {
	db    *sql.DB
	local targets.Local
	mu    sync.Mutex // uma copia de cada vez
}

func NewService(db *sql.DB, blobs *blobstore.Store) *Service {
	return &Service{db: db, local: targets.Local{Blobs: blobs}}
}

func fileName(now time.Time) string {
	return "bindnet-" + now.UTC().Format("20060102-150405") + ".bnbk"
}

// Build exporta e cifra com a frase-passe dada.
func (s *Service) Build(ctx context.Context, passphrase string) ([]byte, error) {
	snap, err := archive.Export(ctx, s.db)
	if err != nil {
		return nil, err
	}
	return archive.Seal(passphrase, snap)
}

func (s *Service) destinations(cfg settings.Config) []targets.Destination {
	var list []targets.Destination
	if cfg.LocalEnabled {
		list = append(list, s.local)
	}
	if cfg.WebDAVURL != "" {
		list = append(list, targets.WebDAV{BaseURL: cfg.WebDAVURL, User: cfg.WebDAVUser, Password: cfg.WebDAVPassword})
	}
	if cfg.GDriveRefreshToken != "" {
		list = append(list, targets.GDrive{ClientID: cfg.GDriveClientID, ClientSecret: cfg.GDriveClientSecret, RefreshToken: cfg.GDriveRefreshToken})
	}
	return list
}

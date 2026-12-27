// Package targets sao os destinos das copias: disco local, WebDAV e Google Drive.
package targets

import (
	"context"
	"net/http"
	"time"
)

// MaxBytes e o tamanho maximo de uma copia: igual ao client_max_body_size do
// location /api/backup do nginx do frontend.
const MaxBytes = 64 << 20

// Destination recebe copias e apaga as antigas pela referencia guardada
// em backup_runs.
type Destination interface {
	Name() string
	Upload(ctx context.Context, fileName string, data []byte) (ref string, err error)
	Remove(ctx context.Context, ref string) error
}

var httpClient = &http.Client{Timeout: 2 * time.Minute}

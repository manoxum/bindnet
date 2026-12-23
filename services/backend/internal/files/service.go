package files

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"bindnet/backend/internal/blobstore"
)

const (
	bucket = "bindnet-files"
	// Igual ao client_max_body_size do nginx de borda (128m): acima disso o
	// pedido nem chegaria ao backend pelos dominios do painel/portal.
	maxFileSize = 128 << 20
	maxBoxFiles = 200
)

// Service junta metadados (Postgres) e conteudo (disco).
type Service struct {
	db    *sql.DB
	blobs *blobstore.Store
	host  HostDir
	// relay: partilhas servidas em fluxo a partir do browser de quem partilha.
	relay *Hub
	// notifier: centro de notificacoes do painel (opcional).
	notifier Notifier
}

func NewService(db *sql.DB, blobs *blobstore.Store) *Service {
	return &Service{db: db, blobs: blobs, relay: newHub()}
}

// Store grava o corpo em disco, em fluxo, e os metadados no Postgres.
func (s *Service) Store(ctx context.Context, name string, size int64, body io.Reader, boxID string) (File, error) {
	name = cleanName(name)
	if name == "" || size <= 0 || size > maxFileSize {
		return File{}, fmt.Errorf("ficheiro invalido (nome obrigatorio, ate 128 MB, tamanho conhecido)")
	}
	contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(name)))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	// So data + token na chave: o nome do utilizador fica no Postgres e no
	// Content-Disposition, nunca no caminho em disco.
	key := time.Now().UTC().Format("2006/01/02/") + newToken()
	if err := s.blobs.Put(bucket, key, io.LimitReader(body, size)); err != nil {
		return File{}, err
	}
	return insertFile(ctx, s.db, File{Name: name, SizeBytes: size, ContentType: contentType, objectKey: key, BoxID: boxID})
}

// Serve transmite o ficheiro do disco para o browser.
func (s *Service) Serve(ctx context.Context, w http.ResponseWriter, f File) error {
	file, err := s.blobs.Open(bucket, f.objectKey)
	if err != nil {
		return err
	}
	defer file.Close()
	_, _ = s.db.ExecContext(ctx, `UPDATE shared_files SET downloads = downloads + 1 WHERE id = $1`, f.ID)
	w.Header().Set("Content-Type", f.ContentType)
	w.Header().Set("Content-Length", fmt.Sprint(f.SizeBytes))
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": f.Name}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, err = io.Copy(w, file)
	return err
}

func (s *Service) Delete(ctx context.Context, f File) error {
	if err := s.blobs.Delete(bucket, f.objectKey); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM shared_files WHERE id = $1`, f.ID)
	return err
}

// cleanName tira caminhos e caracteres de controlo do nome enviado.
func cleanName(name string) string {
	name = filepath.Base(strings.ReplaceAll(strings.TrimSpace(name), "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 || r == '/' {
			return -1
		}
		return r
	}, name)
	if name == "." || name == ".." {
		return ""
	}
	if len(name) > 200 {
		name = name[len(name)-200:]
	}
	return name
}

// Notifier regista um evento no centro de notificacoes do painel.
type Notifier func(kind, title, message, link string, external bool)

// SetNotifier liga as notificacoes (feito no arranque).
func (s *Service) SetNotifier(n Notifier) { s.notifier = n }

// emit avisa o painel; ficheiros nunca vao para os canais externos (ntfy,
// Telegram): uma caixa pode receber dezenas de ficheiros de seguida.
func (s *Service) emit(title, message, link string) {
	if s.notifier != nil {
		s.notifier("files", title, message, link, false)
	}
}

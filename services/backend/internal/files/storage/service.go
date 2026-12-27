package storage

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"mime"
	"net/http"
	"time"

	"bindnet/backend/internal/blobstore"
	"bindnet/backend/internal/files/naming"
)

const (
	Bucket = "bindnet-files"
	// Igual ao client_max_body_size do nginx de borda (128m): acima disso o
	// pedido nem chegaria ao backend pelos dominios do painel/portal.
	MaxFileSize = 128 << 20
	MaxBoxFiles = 200
)

// Service junta metadados (Postgres) e conteudo (disco).
type Service struct {
	DB    *sql.DB
	Blobs *blobstore.Store
	// notifier: centro de notificacoes do painel (opcional).
	notifier Notifier
}

func NewService(db *sql.DB, blobs *blobstore.Store) *Service {
	return &Service{DB: db, Blobs: blobs}
}

// Store grava o corpo em disco, em fluxo, e os metadados no Postgres.
func (s *Service) Store(ctx context.Context, name string, size int64, body io.Reader, boxID string) (File, error) {
	name = naming.CleanName(name)
	if name == "" || size <= 0 || size > MaxFileSize {
		return File{}, fmt.Errorf("ficheiro invalido (nome obrigatorio, ate 128 MB, tamanho conhecido)")
	}
	contentType := naming.ContentTypeOf(name)
	// So data + token na chave: o nome do utilizador fica no Postgres e no
	// Content-Disposition, nunca no caminho em disco.
	key := time.Now().UTC().Format("2006/01/02/") + naming.NewToken()
	if err := s.Blobs.Put(Bucket, key, io.LimitReader(body, size)); err != nil {
		return File{}, err
	}
	return InsertFile(ctx, s.DB, File{Name: name, SizeBytes: size, ContentType: contentType, ObjectKey: key, BoxID: boxID})
}

// Serve transmite o ficheiro do disco para o browser.
func (s *Service) Serve(ctx context.Context, w http.ResponseWriter, f File) error {
	file, err := s.Blobs.Open(Bucket, f.ObjectKey)
	if err != nil {
		return err
	}
	defer file.Close()
	_, _ = s.DB.ExecContext(ctx, `UPDATE shared_files SET downloads = downloads + 1 WHERE id = $1`, f.ID)
	w.Header().Set("Content-Type", f.ContentType)
	w.Header().Set("Content-Length", fmt.Sprint(f.SizeBytes))
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": f.Name}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, err = io.Copy(w, file)
	return err
}

func (s *Service) Delete(ctx context.Context, f File) error {
	if err := s.Blobs.Delete(Bucket, f.ObjectKey); err != nil {
		return err
	}
	_, err := s.DB.ExecContext(ctx, `DELETE FROM shared_files WHERE id = $1`, f.ID)
	return err
}

// Notifier regista um evento no centro de notificacoes do painel.
type Notifier func(kind, title, message, link string, external bool)

// SetNotifier liga as notificacoes (feito no arranque).
func (s *Service) SetNotifier(n Notifier) { s.notifier = n }

// Emit avisa o painel; ficheiros nunca vao para os canais externos (ntfy,
// Telegram): uma caixa pode receber dezenas de ficheiros de seguida.
func (s *Service) Emit(title, message, link string) {
	if s.notifier != nil {
		s.notifier("files", title, message, link, false)
	}
}

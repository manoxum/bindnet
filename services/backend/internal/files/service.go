package files

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"bindnet/backend/internal/objstore"
)

const (
	bucket = "bindnet-files"
	// Igual ao client_max_body_size do nginx de borda (128m): acima disso o
	// pedido nem chegaria ao backend pelos dominios do painel/portal.
	maxFileSize = 128 << 20
	maxBoxFiles = 200
)

// Service junta metadados (Postgres) e conteudo (MinIO).
type Service struct {
	db *sql.DB
	s3 *objstore.Client
}

func NewService(db *sql.DB, s3 *objstore.Client) *Service {
	return &Service{db: db, s3: s3}
}

// EnsureBucket cria o bucket no arranque (ja existir nao e erro).
func (s *Service) EnsureBucket(ctx context.Context) {
	resp, err := s.s3.Do(ctx, http.MethodPut, bucket, "", nil, 0, "")
	if err != nil {
		log.Printf("[backend] ficheiros: bucket %s indisponivel: %v", bucket, err)
		return
	}
	resp.Body.Close()
}

// Store envia o corpo para o MinIO em fluxo e grava os metadados.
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
	// Content-Disposition, longe da assinatura SigV4 (caracteres como & ou
	// = no caminho complicam o URI canonico).
	key := time.Now().UTC().Format("2006/01/02/") + newToken()
	resp, err := s.s3.Do(ctx, http.MethodPut, bucket, key, io.LimitReader(body, size), size, contentType)
	if err != nil {
		return File{}, err
	}
	resp.Body.Close()
	return insertFile(ctx, s.db, File{Name: name, SizeBytes: size, ContentType: contentType, objectKey: key, BoxID: boxID})
}

// Serve transmite o ficheiro do MinIO para o browser.
func (s *Service) Serve(ctx context.Context, w http.ResponseWriter, f File) error {
	resp, err := s.s3.Do(ctx, http.MethodGet, bucket, f.objectKey, nil, 0, "")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = s.db.ExecContext(ctx, `UPDATE shared_files SET downloads = downloads + 1 WHERE id = $1`, f.ID)
	w.Header().Set("Content-Type", f.ContentType)
	w.Header().Set("Content-Length", fmt.Sprint(f.SizeBytes))
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": f.Name}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, err = io.Copy(w, resp.Body)
	return err
}

func (s *Service) Delete(ctx context.Context, f File) error {
	resp, err := s.s3.Do(ctx, http.MethodDelete, bucket, f.objectKey, nil, 0, "")
	if err != nil {
		return err
	}
	resp.Body.Close()
	_, err = s.db.ExecContext(ctx, `DELETE FROM shared_files WHERE id = $1`, f.ID)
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

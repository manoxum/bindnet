package backup

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"bindnet/backend/internal/objstore"
)

const localBucket = "bindnet-backups"

// destination recebe copias e apaga as antigas pela referencia guardada
// em backup_runs.
type destination interface {
	name() string
	upload(ctx context.Context, fileName string, data []byte) (ref string, err error)
	remove(ctx context.Context, ref string) error
}

// minioDestination guarda no MinIO do stack (protege de erros no painel e
// de um banco corrompido, nao da perda do disco: use tambem um remoto).
type minioDestination struct{ s3 *objstore.Client }

func (minioDestination) name() string { return "local" }

func (d minioDestination) upload(ctx context.Context, fileName string, data []byte) (string, error) {
	if resp, err := d.s3.Do(ctx, http.MethodPut, localBucket, "", nil, 0, ""); err == nil {
		resp.Body.Close()
	}
	resp, err := d.s3.Do(ctx, http.MethodPut, localBucket, fileName, bytes.NewReader(data), int64(len(data)), "application/octet-stream")
	if err != nil {
		return "", err
	}
	resp.Body.Close()
	return fileName, nil
}

func (d minioDestination) remove(ctx context.Context, ref string) error {
	resp, err := d.s3.Do(ctx, http.MethodDelete, localBucket, ref, nil, 0, "")
	if err == nil {
		resp.Body.Close()
	}
	return err
}

// read devolve uma copia guardada no MinIO (restauro a partir da lista).
func (d minioDestination) read(ctx context.Context, ref string) ([]byte, error) {
	resp, err := d.s3.Do(ctx, http.MethodGet, localBucket, ref, nil, 0, "")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(io.LimitReader(resp.Body, maxBackupBytes))
}

// webdavDestination envia por PUT para uma pasta WebDAV (Nextcloud,
// ownCloud, NAS...), com autenticacao basica.
type webdavDestination struct {
	baseURL, user, password string
}

var httpClient = &http.Client{Timeout: 2 * time.Minute}

func (webdavDestination) name() string { return "webdav" }

func (d webdavDestination) upload(ctx context.Context, fileName string, data []byte) (string, error) {
	target := strings.TrimRight(d.baseURL, "/") + "/" + fileName
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, target, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(d.user, d.password)
	req.Header.Set("Content-Type", "application/octet-stream")
	return target, doStatus(req, "WebDAV")
}

func (d webdavDestination) remove(ctx context.Context, ref string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, ref, nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth(d.user, d.password)
	return doStatus(req, "WebDAV")
}

func doStatus(req *http.Request, what string) error {
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%s inacessivel: %w", what, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 && !(req.Method == http.MethodDelete && resp.StatusCode == http.StatusNotFound) {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return fmt.Errorf("%s respondeu %d: %s", what, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

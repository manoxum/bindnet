package backup

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"bindnet/backend/internal/blobstore"
)

const localBucket = "bindnet-backups"

// destination recebe copias e apaga as antigas pela referencia guardada
// em backup_runs.
type destination interface {
	name() string
	upload(ctx context.Context, fileName string, data []byte) (ref string, err error)
	remove(ctx context.Context, ref string) error
}

// localDestination guarda num volume do stack (protege de erros no painel e
// de um banco corrompido, nao da perda do disco: use tambem um remoto).
type localDestination struct{ blobs *blobstore.Store }

func (localDestination) name() string { return "local" }

func (d localDestination) upload(ctx context.Context, fileName string, data []byte) (string, error) {
	if err := d.blobs.Put(localBucket, fileName, bytes.NewReader(data)); err != nil {
		return "", err
	}
	return fileName, nil
}

func (d localDestination) remove(ctx context.Context, ref string) error {
	return d.blobs.Delete(localBucket, ref)
}

// read devolve uma copia guardada em disco (restauro a partir da lista).
func (d localDestination) read(ctx context.Context, ref string) ([]byte, error) {
	file, err := d.blobs.Open(localBucket, ref)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(io.LimitReader(file, maxBackupBytes))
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

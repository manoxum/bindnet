package targets

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// WebDAV envia por PUT para uma pasta WebDAV (Nextcloud,
// ownCloud, NAS...), com autenticacao basica.
type WebDAV struct {
	BaseURL, User, Password string
}

func (WebDAV) Name() string { return "webdav" }

func (d WebDAV) Upload(ctx context.Context, fileName string, data []byte) (string, error) {
	target := strings.TrimRight(d.BaseURL, "/") + "/" + fileName
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, target, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(d.User, d.Password)
	req.Header.Set("Content-Type", "application/octet-stream")
	return target, doStatus(req, "WebDAV")
}

func (d WebDAV) Remove(ctx context.Context, ref string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, ref, nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth(d.User, d.Password)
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

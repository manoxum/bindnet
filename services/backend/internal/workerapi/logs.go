package workerapi

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// callText busca uma resposta em texto puro (nao JSON) - usado para
// buscar um trecho de logs para analise (ex.: extrair canal/banda
// resolvidos automaticamente pelo hotspot).
func (c *Client) CallText(ctx context.Context, path string, dest *strings.Builder) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://worker"+path, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, err = io.Copy(dest, resp.Body)
	return err
}

// streamLogs repassa ao ResponseWriter o stream de logs que o worker
// devolve, em tempo real (usado pelos paineis de log do frontend).
// since, quando nao vazio, e um timestamp RFC3339: o worker repassa
// como "--since" para o "docker compose logs", devolvendo so logs a
// partir dali (usado pelo "Limpar logs" do hotspot, ver
// hotspot_logs.go).
func (c *Client) StreamLogs(ctx context.Context, w http.ResponseWriter, container string, follow bool, since string) error {
	endpoint := fmt.Sprintf("http://worker/containers/%s/logs?tail=200", container)
	if follow {
		endpoint += "&follow=true"
	}
	if since != "" {
		endpoint += "&since=" + url.QueryEscape(since)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	flusher, _ := w.(http.Flusher)
	buffer := make([]byte, 4096)
	for {
		n, err := resp.Body.Read(buffer)
		if n > 0 {
			if _, werr := w.Write(buffer[:n]); werr != nil {
				return werr
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

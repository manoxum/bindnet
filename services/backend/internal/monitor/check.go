// Package monitor verifica periodicamente alvos HTTP/TCP definidos no
// painel e notifica (pacote notify) quando um muda de estado.
package monitor

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"time"
)

const checkTimeout = 10 * time.Second

// Checker faz as verificacoes. Os pedidos HTTPS confiam nas raizes do
// sistema e tambem na CA local do Bindnet (sites .local com certificado
// emitido pelo painel).
type Checker struct {
	http *http.Client
}

func NewChecker(localCAPEM string) *Checker {
	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}
	pool.AppendCertsFromPEM([]byte(localCAPEM))
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}
	return &Checker{http: &http.Client{
		Timeout:   checkTimeout,
		Transport: transport,
		// Redirecionamentos contam como resposta: um 301/302 e "no ar".
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// Check devolve a latencia ou o erro. HTTP: qualquer resposta < 500 conta
// como no ar (um 401/404 ainda prova que o servico responde).
func (c *Checker) Check(ctx context.Context, kind, target string) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	start := time.Now()
	switch kind {
	case "tcp":
		conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", target)
		if err != nil {
			return 0, err
		}
		conn.Close()
	default:
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return 0, err
		}
		req.Header.Set("User-Agent", "bindnet-monitor")
		resp, err := c.http.Do(req)
		if err != nil {
			return 0, err
		}
		resp.Body.Close()
		if resp.StatusCode >= 500 {
			return 0, fmt.Errorf("HTTP %d", resp.StatusCode)
		}
	}
	return time.Since(start), nil
}

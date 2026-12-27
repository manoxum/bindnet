// Package egress fala com a API privada do vpn-egress.
package egress

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"bindnet/backend/internal/vpn/policies"
)

// Client fala com a API privada do vpn-egress (Bearer, so rede interna).
type Client struct {
	origin, token string
	http          *http.Client
}

func New(origin, token string) *Client {
	return &Client{origin: origin, token: token, http: &http.Client{Timeout: 20 * time.Second}}
}

// Raw reenvia um pedido e devolve estado, tipo e corpo (para o proxy do painel).
func (e *Client) Raw(ctx context.Context, method, path string, body io.Reader) (int, string, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, e.origin+path, body)
	if err != nil {
		return 0, "", nil, err
	}
	req.Header.Set("Authorization", "Bearer "+e.token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := e.http.Do(req)
	if err != nil {
		return 0, "", nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	return res.StatusCode, res.Header.Get("Content-Type"), data, err
}

// Call envia JSON e le JSON; qualquer estado >= 300 e erro.
func (e *Client) Call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	status, _, data, err := e.Raw(ctx, method, path, body)
	if err != nil {
		return err
	}
	if status >= 300 {
		return fmt.Errorf("vpn-egress respondeu %d: %s", status, bytes.TrimSpace(data))
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

// DialMobile abre no vpn-egress o canal de pacotes de um celular, preso a uma
// politica (ver services/vpn-egress/internal/mobile).
func (e *Client) DialMobile(ctx context.Context, policy policies.Policy) (io.ReadWriteCloser, error) {
	raw, err := json.Marshal(policy)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.origin+"/vpn/mobile", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+e.token)
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", MobileUpgrade)
	req.Header.Set("X-Vpn-Policy", string(raw))
	client := &http.Client{Transport: &http.Transport{
		DisableKeepAlives:     true,
		DialContext:           (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		ResponseHeaderTimeout: 10 * time.Second,
	}}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	stream, ok := res.Body.(io.ReadWriteCloser)
	if res.StatusCode != http.StatusSwitchingProtocols || !ok {
		defer res.Body.Close()
		data, _ := io.ReadAll(io.LimitReader(res.Body, 2<<10))
		return nil, fmt.Errorf("vpn-egress respondeu %d: %s", res.StatusCode, bytes.TrimSpace(data))
	}
	return stream, nil
}

// MobileUpgrade e o protocolo do canal de pacotes dos celulares.
const MobileUpgrade = "bindnet-vpn"

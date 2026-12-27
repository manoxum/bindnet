package channel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"bindnet/backend/internal/pairing"
)

// Sem tempo-limite global (um ficheiro de 128 MB demora): o contexto manda.
var HTTPClient = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// PeerRequest assina e envia um pedido ao outro no, tentando os canais por
// ordem. Uma resposta 4xx encerra a tentativa (os outros canais levam ao
// mesmo no); um erro de rede ou 5xx passa ao canal seguinte.
func (p *Channel) PeerRequest(ctx context.Context, pr pairing.Pairing, method, suffix string, query url.Values, sigBody []byte, open func() (io.Reader, int64, error)) (*http.Response, error) {
	bases := p.Pairing.PeerBases(pr)
	if len(bases) == 0 {
		return nil, errors.New("nenhum canal conhecido para o outro Bindnet")
	}
	var failures []string
	for _, base := range bases {
		var body io.Reader
		var size int64
		if open != nil {
			var err error
			if body, size, err = open(); err != nil {
				return nil, err
			}
		}
		target := base + suffix
		if len(query) > 0 {
			target += "?" + query.Encode()
		}
		req, err := http.NewRequestWithContext(ctx, method, target, body)
		if err != nil {
			return nil, err
		}
		pairing.ApplyHost(req)
		if open != nil {
			req.ContentLength = size
			req.Header.Set("Content-Type", "application/octet-stream")
		}
		ts := time.Now().Unix()
		req.Header.Set(pairing.HeaderPairingID, pr.ID)
		req.Header.Set(pairing.HeaderTimestamp, strconv.FormatInt(ts, 10))
		req.Header.Set(pairing.HeaderSignature, pairing.Sign(pr.SharedKey, method, "/api/mesh/pairing"+suffix, ts, sigBody))
		resp, err := HTTPClient.Do(req)
		if err != nil {
			failures = append(failures, err.Error())
			continue
		}
		if resp.StatusCode >= 500 {
			failures = append(failures, fmt.Sprintf("respondeu %d", resp.StatusCode))
			resp.Body.Close()
			continue
		}
		return resp, nil
	}
	return nil, fmt.Errorf("o outro Bindnet não respondeu (%s)", strings.Join(failures, "; "))
}

func refused(resp *http.Response) error {
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	return fmt.Errorf("o outro Bindnet recusou (%d): %s", resp.StatusCode, strings.TrimSpace(string(data)))
}

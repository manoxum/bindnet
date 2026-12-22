package workerapi

import (
	"context"
	"net/http"
)

// Get faz um GET a API do worker e devolve a resposta crua (o chamador
// fecha o corpo) - para ficheiros grandes, como capturas .pcap, que nao
// devem ser decodificados nem carregados inteiros em memoria. Usa o prazo
// de slowTimeout.
func (c *Client) Get(ctx context.Context, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://worker"+path, nil)
	if err != nil {
		return nil, err
	}
	return c.Slow().http.Do(req)
}

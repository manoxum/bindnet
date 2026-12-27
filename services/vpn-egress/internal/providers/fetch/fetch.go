// Package fetch le recursos HTTPS publicos dos provedores, com limite de tamanho.
package fetch

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

func Read(ctx context.Context, c *http.Client, raw string, limit int64) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", raw, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Bindnet public VPN profile discovery")
	res, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", fmt.Errorf("public provider HTTP %d", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || int64(len(b)) > limit {
		return "", fmt.Errorf("public provider response exceeds limit")
	}
	return string(b), nil
}

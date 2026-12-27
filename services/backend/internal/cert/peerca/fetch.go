package peerca

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"time"
)

// validateRemoteCA aceita so um certificado PEM de CA.
func validateRemoteCA(body []byte) error {
	block, _ := pem.Decode(body)
	if block == nil || block.Type != "CERTIFICATE" {
		return errors.New("a resposta não é um certificado PEM")
	}
	certificate, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return err
	}
	if !certificate.IsCA {
		return errors.New("o certificado devolvido não é uma CA")
	}
	return nil
}

func fetchRemoteCA(ctx context.Context, host string, port int) ([]byte, error) {
	return fetchCA(ctx, fmt.Sprintf("http://%s/api/mesh/ca", net.JoinHostPort(host, strconv.Itoa(port))))
}

// fetchCA busca a CA num endereco ja validado (canal direto em HTTP ou
// gateway em HTTPS, com o certificado publico verificado).
func fetchCA(ctx context.Context, url string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s respondeu %d", url, response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	if err != nil {
		return nil, err
	}
	if err := validateRemoteCA(body); err != nil {
		return nil, fmt.Errorf("%s: %w", url, err)
	}
	return body, nil
}

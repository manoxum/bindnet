// Package jantit integra contas OpenVPN gratuitas com confirmação do CAPTCHA.
package jantit

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"time"

	"bindnet/backend/internal/vpn/jantit/outcome"
)

const origin = "https://www.vpnjantit.com"

var serverPattern = regexp.MustCompile(`^[A-Za-z0-9]{1,24}$`)

type Client struct{ http *http.Client }

type Challenge struct {
	URL      string `json:"url"`
	SiteKey  string `json:"siteKey"`
	fields   url.Values
	download string
}

func NewClient() *Client {
	jar, _ := cookiejar.New(nil)
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return &Client{http: &http.Client{Jar: jar, Transport: transport, Timeout: 12 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 || req.URL.Scheme != "https" || req.URL.Host != "www.vpnjantit.com" || req.URL.User != nil {
				return fmt.Errorf("redirecionamento do Jantit recusado")
			}
			return nil
		}}}
}

func (c *Client) Close() { c.http.CloseIdleConnections() }

func (c *Client) read(ctx context.Context, method, target string, values url.Values, limit int64) ([]byte, error) {
	var body io.Reader
	if values != nil {
		body = strings.NewReader(values.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Bindnet VPN account integration")
	if values != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", origin)
		req.Header.Set("Referer", target)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("não foi possível contactar o VPN Jantit")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("VPN Jantit respondeu HTTP %d", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, fmt.Errorf("resposta do VPN Jantit inválida ou demasiado grande")
	}
	return data, nil
}

func (c *Client) Prepare(ctx context.Context, server string) (Challenge, error) {
	if !serverPattern.MatchString(server) {
		return Challenge{}, fmt.Errorf("identificador de servidor inválido")
	}
	target := origin + "/create-free-account?" + url.Values{"server": {server}, "type": {"OpenVPN"}}.Encode()
	data, err := c.read(ctx, "GET", target, nil, 2<<20)
	if err != nil {
		return Challenge{}, err
	}
	return parseChallenge(string(data), target, server)
}

func (c *Client) Create(ctx context.Context, ch *Challenge, user, password, token string) (string, error) {
	if token == "" || len(token) > 16384 {
		return "", fmt.Errorf("resolva o CAPTCHA antes de continuar")
	}
	fields := url.Values{}
	for key, value := range ch.fields {
		fields[key] = append([]string(nil), value...)
	}
	fields.Set("user", user)
	fields.Set("pass", password)
	fields.Set("h-captcha-response", token)
	// A API do hCaptcha usada no formulário oficial também envia o campo
	// de compatibilidade com reCAPTCHA. Preservamos o mesmo contrato.
	fields.Set("g-recaptcha-response", token)
	data, err := c.read(ctx, "POST", ch.URL, fields, 2<<20)
	if err != nil {
		return "", &outcome.CreationError{Code: "creation_uncertain", Message: "Resultado da criação incerto; verifique no Jantit antes de repetir."}
	}
	account, resultErr := outcome.CreatedUsername(string(data), user)
	if failure, ok := resultErr.(*outcome.CreationError); ok && failure.Code == "captcha_rejected" {
		target, _ := url.Parse(ch.URL)
		if fresh, err := parseChallenge(string(data), ch.URL, target.Query().Get("server")); err == nil {
			*ch = fresh
		}
	}
	return account, resultErr
}

func (c *Client) Download(ctx context.Context, ch Challenge) ([]byte, error) {
	return c.read(ctx, "GET", ch.download, nil, 2<<20)
}

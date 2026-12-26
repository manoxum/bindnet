// Package bindnet fala com a API do painel de um Bindnet.
package bindnet

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const cookieName = "bindnet_session"

// MaxFileBytes é o limite do servidor por ficheiro.
const MaxFileBytes = 128 << 20

// Error traz um texto para a pessoa; Status é 0 quando não houve resposta.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return e.Message }

// Unauthorized diz se a sessão deixou de valer.
func Unauthorized(err error) bool {
	var failure *Error
	return errors.As(err, &failure) && failure.Status == http.StatusUnauthorized
}

// Client guarda o endereço e a sessão, que podem mudar enquanto há pedidos em curso.
type Client struct {
	mu     sync.RWMutex
	server string
	token  string
	http   *http.Client
}

func New(server, token string) *Client {
	return &Client{server: server, token: token, http: &http.Client{
		// Um redirecionamento levaria a sessão, ou a senha, para outro endereço.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (c *Client) Session() (server, token string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.server, c.token
}

func (c *Client) SetSession(server, token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.server, c.token = server, token
}

// Restore usa a sessão guardada se ainda não houver outra; devolve se a usou.
func (c *Client) Restore(server, token string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" || c.server != server {
		return false
	}
	c.token = token
	return true
}

// Drop esquece a sessão, se ainda for a indicada.
func (c *Client) Drop(token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token == token {
		c.token = ""
	}
}

// ServerURL valida o endereço escrito pela pessoa.
func ServerURL(text string) (string, error) {
	text = strings.TrimSpace(text)
	if !strings.Contains(text, "://") {
		text = "https://" + text
	}
	u, err := url.Parse(text)
	if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return "", errors.New("O endereço do Bindnet não é válido.")
	}
	return u.Scheme + "://" + u.Host, nil
}

// Login entra com as credenciais do painel e devolve o cookie da sessão.
func (c *Client) Login(ctx context.Context, server, username, password string) (string, error) {
	body, _ := json.Marshal(map[string]string{"username": username, "password": password})
	response, err := c.send(ctx, server, "", http.MethodPost, "/auth/login", bytes.NewReader(body), int64(len(body)), "application/json")
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	for _, cookie := range response.Cookies() {
		if cookie.Name == cookieName && cookie.Value != "" {
			return cookie.Value, nil
		}
	}
	return "", &Error{Message: "O Bindnet não devolveu uma sessão."}
}

// Call troca JSON; result pode ser nil.
func (c *Client) Call(ctx context.Context, method, path string, body, result any) error {
	var reader io.Reader
	var size int64
	kind := ""
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader, size, kind = bytes.NewReader(data), int64(len(data)), "application/json"
	}
	if _, limited := ctx.Deadline(); !limited {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
		defer cancel()
	}
	server, token := c.Session()
	response, err := c.send(ctx, server, token, method, path, reader, size, kind)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if result == nil || response.StatusCode == http.StatusNoContent {
		return nil
	}
	if err := json.NewDecoder(response.Body).Decode(result); err != nil {
		return &Error{Message: "O Bindnet deu uma resposta inesperada."}
	}
	return nil
}

// Upload envia um ficheiro como corpo cru.
func (c *Client) Upload(ctx context.Context, path, name string, source io.Reader, size int64, result any) error {
	server, token := c.Session()
	response, err := c.send(ctx, server, token, http.MethodPost, path+"?name="+url.QueryEscape(name), source, size, "application/octet-stream")
	if err != nil {
		return err
	}
	defer response.Body.Close()
	_ = json.NewDecoder(response.Body).Decode(result)
	return nil
}

// Download escreve um ficheiro guardado no Bindnet em target.
func (c *Client) Download(ctx context.Context, id string, target io.Writer) error {
	server, token := c.Session()
	response, err := c.send(ctx, server, token, http.MethodGet, "/files/item/"+url.PathEscape(id)+"/download", nil, 0, "")
	if err != nil {
		return err
	}
	defer response.Body.Close()
	written, err := io.Copy(target, response.Body)
	if err == nil && response.ContentLength >= 0 && written != response.ContentLength {
		err = io.ErrUnexpectedEOF
	}
	return err
}

func (c *Client) send(ctx context.Context, server, token, method, path string, body io.Reader, size int64, kind string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, method, server+"/api"+path, body)
	if err != nil {
		return nil, err
	}
	request.ContentLength = size
	if kind != "" {
		request.Header.Set("Content-Type", kind)
	}
	if token != "" {
		request.AddCookie(&http.Cookie{Name: cookieName, Value: token})
	}
	response, err := c.http.Do(request)
	if err != nil {
		var authority x509.UnknownAuthorityError
		switch {
		case errors.Is(err, context.Canceled):
			return nil, context.Canceled
		case errors.As(err, &authority):
			return nil, &Error{Message: "Este computador não confia no certificado do Bindnet. Instale a CA local."}
		}
		return nil, &Error{Message: "O Bindnet não respondeu. Confirme que está ligado."}
	}
	if response.StatusCode >= 300 {
		defer response.Body.Close()
		text, _ := io.ReadAll(io.LimitReader(response.Body, 2048))
		return nil, &Error{response.StatusCode, explain(response.StatusCode, strings.TrimSpace(string(text)), token == "")}
	}
	return response, nil
}

func explain(status int, text string, login bool) string {
	switch {
	case status == http.StatusUnauthorized && login:
		return "Utilizador ou senha inválidos."
	case status == http.StatusUnauthorized:
		return "A sessão terminou. Entre de novo."
	case status == http.StatusRequestEntityTooLarge:
		return "Ficheiro maior do que 128 MB."
	// Sem texto do backend, é o nginx a dizer que o painel ainda não responde.
	case status >= http.StatusBadGateway && status <= http.StatusGatewayTimeout && (text == "" || strings.HasPrefix(text, "<")):
		return "O Bindnet está a reiniciar ou indisponível. A tentar de novo…"
	case text == "" || strings.HasPrefix(text, "<") || status < 400:
		return fmt.Sprintf("O Bindnet respondeu com o erro %d.", status)
	}
	return text
}

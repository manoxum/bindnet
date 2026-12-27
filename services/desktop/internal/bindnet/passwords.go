package bindnet

import (
	"context"
	"net/http"
	"net/url"
)

// Password é uma senha de acesso central; o segredo nunca vem do servidor.
type Password struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Screen bool     `json:"screen"`
	Nodes  []string `json:"nodes"`
}

// PasswordInput cria ou altera uma senha; Password vazia mantém a atual.
type PasswordInput struct {
	Name     string   `json:"name"`
	Password string   `json:"password"`
	Screen   bool     `json:"screen"`
	Nodes    []string `json:"nodes"`
}

const passwordsPath = "/remote-control/passwords"

// Passwords lista as senhas e os nós ligados a cada uma.
func (c *Client) Passwords(ctx context.Context) ([]Password, error) {
	found := []Password{}
	return found, c.Call(ctx, http.MethodGet, passwordsPath, nil, &found)
}

// SavePassword cria (id vazio) ou altera uma senha.
func (c *Client) SavePassword(ctx context.Context, id string, input PasswordInput) error {
	if id == "" {
		return c.Call(ctx, http.MethodPost, passwordsPath, input, nil)
	}
	return c.Call(ctx, http.MethodPut, passwordsPath+"/"+url.PathEscape(id), input, nil)
}

// DeletePassword apaga a senha e desliga-a de todos os nós.
func (c *Client) DeletePassword(ctx context.Context, id string) error {
	return c.Call(ctx, http.MethodDelete, passwordsPath+"/"+url.PathEscape(id), nil, nil)
}

package bindnet

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// ControlNode é um acordo de controle remoto, visto deste computador.
type ControlNode struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Mobile bool   `json:"mobile"`
	State  string `json:"state"`
	ControlTerms
	ControlLayout
	// Password: este nó tem senha para controlar este computador.
	Password       bool `json:"password"`
	PasswordScreen bool `json:"passwordScreen"`
}

// ControlLayout é o que quem controla muda quando quiser; vai sempre inteiro.
type ControlLayout struct {
	Enabled   bool   `json:"enabled"`
	Side      string `json:"side"`
	Position  int    `json:"position"`
	Clipboard bool   `json:"clipboard"`
	ADBSerial string `json:"adbSerial"`
}

// RemoteControl são os acordos e o que o agente vê; Agent é null sem ele.
type RemoteControl struct {
	Nodes []ControlNode   `json:"nodes"`
	Agent json.RawMessage `json:"agent"`
}

type ControlTerms struct {
	Mode    string `json:"mode"` // receive: o outro controla este computador
	Minutes int    `json:"minutes"`
	Screen  bool   `json:"screen"`
}

// RemoteControl lê os acordos; vazio num Bindnet sem controle remoto.
func (c *Client) RemoteControl(ctx context.Context) (RemoteControl, error) {
	answer := RemoteControl{Nodes: []ControlNode{}}
	err := c.Call(ctx, http.MethodGet, "/remote-control", nil, &answer)
	// Um Bindnet anterior a esta função não tem estes pedidos.
	if failure := (*Error)(nil); errors.As(err, &failure) && failure.Status == http.StatusNotFound {
		err = nil
	}
	return answer, err
}

// SetControlLayout liga, desliga e arruma um nó que este computador controla.
func (c *Client) SetControlLayout(ctx context.Context, id string, layout ControlLayout) error {
	return c.Call(ctx, http.MethodPut, "/remote-control/nodes/"+url.PathEscape(id), layout, nil)
}

// SetControlPassword define a senha com que o nó controla este computador; vazia retira-a.
func (c *Client) SetControlPassword(ctx context.Context, id, password string, screen bool) error {
	return c.Call(ctx, http.MethodPut, "/remote-control/nodes/"+url.PathEscape(id)+"/password",
		map[string]any{"password": password, "screen": screen}, nil)
}

// ControlAction pede, encerra ou abre o ecrã; terms só conta no pedido.
func (c *Client) ControlAction(ctx context.Context, id, action string, terms map[string]any) error {
	var body any
	switch action {
	case "request":
		body = terms
	case "end", "view":
	default:
		return errors.New("Ação desconhecida.")
	}
	return c.Call(ctx, http.MethodPost, "/remote-control/nodes/"+url.PathEscape(id)+"/"+action, body, nil)
}

func (c *Client) controlRequests(ctx context.Context) ([]Request, error) {
	control, err := c.RemoteControl(ctx)
	found := []Request{}
	for _, node := range control.Nodes {
		if node.State == "pending_in" {
			found = append(found, Request{Kind: "control", ID: node.ID, Title: node.Name + " pede controle remoto", Detail: node.describe()})
		}
	}
	return found, err
}

func (t ControlTerms) describe() string {
	screen := ""
	if t.Screen {
		screen = ", com imagem e som"
	}
	what := map[string]string{
		"receive": "Quer controlar o rato e o teclado deste computador" + screen,
		"send":    "Deixa-se controlar por este computador" + screen,
		"both":    "Os dois passam a controlar-se um ao outro" + screen,
	}[t.Mode]
	switch {
	case t.Minutes == 0:
		return what + ". Vale enquanto durar o emparelhamento."
	case t.Minutes%60 == 0:
		return fmt.Sprintf("%s. Vale %d h.", what, t.Minutes/60)
	}
	return fmt.Sprintf("%s. Vale %d min.", what, t.Minutes)
}

// decideControl aceita o que foi pedido, tal como foi mostrado; no painel pode aceitar-se menos.
func (c *Client) decideControl(ctx context.Context, id string, approve bool) error {
	path := "/remote-control/nodes/" + id
	if !approve {
		return c.Call(ctx, http.MethodPost, path+"/end", nil, nil)
	}
	control, err := c.RemoteControl(ctx)
	if err != nil {
		return err
	}
	for _, node := range control.Nodes {
		if strings.EqualFold(node.ID, id) && node.State == "pending_in" {
			return c.Call(ctx, http.MethodPost, path+"/accept", node.ControlTerms, nil)
		}
	}
	return errors.New("Este pedido já não está à espera.")
}

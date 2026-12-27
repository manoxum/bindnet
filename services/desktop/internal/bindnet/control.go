package bindnet

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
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
	// PasswordID: senha central ligada a este nó ("" = só deste nó).
	PasswordID string `json:"passwordId"`
	ExpiresAt  string `json:"expiresAt,omitempty"`
}

// ControlLayout é o que quem controla muda quando quiser; vai sempre inteiro.
type ControlLayout struct {
	Enabled  bool   `json:"enabled"`
	Side     string `json:"side"`
	Position int    `json:"position"`
	// X e Y: célula na grelha do painel, com este computador em (0,0).
	X int `json:"x"`
	Y int `json:"y"`
	// Screens: célula de cada monitor do nó; nil = fica como está, vazio = juntos.
	Screens   Screens `json:"screens"`
	Clipboard bool    `json:"clipboard"`
	ADBSerial string  `json:"adbSerial"`
	// PointerSpeed: percentagem do movimento; 0 = automática.
	PointerSpeed int `json:"pointerSpeed"`
}

// RemoteControl são os acordos e o que o agente vê; Agent é null sem ele.
type RemoteControl struct {
	Nodes []ControlNode   `json:"nodes"`
	Agent json.RawMessage `json:"agent"`
	// Screens: disposição dos monitores deste computador, como veio do painel.
	Screens json.RawMessage `json:"screens,omitempty"`
}

type ControlTerms struct {
	Mode    string `json:"mode"` // receive: o outro controla este computador
	Minutes int    `json:"minutes"`
	Screen  bool   `json:"screen"`
}

// RemoteControl lê os acordos; vazio num Bindnet sem controle remoto.
func (c *Client) RemoteControl(ctx context.Context) (RemoteControl, error) {
	return c.agreements(ctx, controlAPI)
}

// SetControlLayout liga, desliga e arruma um nó que este computador controla.
func (c *Client) SetControlLayout(ctx context.Context, id string, layout ControlLayout) error {
	return c.Call(ctx, http.MethodPut, "/remote-control/nodes/"+url.PathEscape(id), layout, nil)
}

// Cell é uma célula da grelha, com o monitor principal deste computador em (0,0).
type Cell struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Screens é a célula de cada monitor, pelo nome que o sistema lhe dá.
type Screens map[string]Cell

// SetDisplayLayout põe um ecrã externo na grelha.
func (c *Client) SetDisplayLayout(ctx context.Context, id string, layout ControlLayout) error {
	return c.Call(ctx, http.MethodPut, "/external-display/nodes/"+url.PathEscape(id), layout, nil)
}

// SetScreens arruma os monitores deste computador.
func (c *Client) SetScreens(ctx context.Context, screens Screens) error {
	return c.Call(ctx, http.MethodPut, "/remote-control/screens", screens, nil)
}

// SetControlPassword define a senha com que o nó controla este computador; vazia retira-a.
func (c *Client) SetControlPassword(ctx context.Context, id, password string, screen bool) error {
	return c.Call(ctx, http.MethodPut, "/remote-control/nodes/"+url.PathEscape(id)+"/password",
		map[string]any{"password": password, "screen": screen}, nil)
}

// ControlAction pede, encerra ou abre o ecrã; terms só conta no pedido.
func (c *Client) ControlAction(ctx context.Context, id, action string, terms map[string]any) error {
	return c.agreementAction(ctx, controlAPI, id, action, terms)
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
	return what + t.validity()
}

func (t ControlTerms) describeDisplay() string {
	return map[string]string{
		"receive": "Quer usar este computador como monitor extra",
		"send":    "Oferece-se como monitor extra deste computador",
		"both":    "Cada um pode usar o outro como monitor extra",
	}[t.Mode] + t.validity()
}

func (t ControlTerms) validity() string {
	switch {
	case t.Minutes == 0:
		return ". Vale enquanto durar o emparelhamento."
	case t.Minutes%60 == 0:
		return fmt.Sprintf(". Vale %d h.", t.Minutes/60)
	}
	return fmt.Sprintf(". Vale %d min.", t.Minutes)
}

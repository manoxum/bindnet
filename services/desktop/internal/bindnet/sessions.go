package bindnet

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// Controle remoto e ecrã externo são acordos com a mesma forma, em caminhos diferentes.
const (
	controlAPI = "/remote-control"
	displayAPI = "/external-display"
)

func (c *Client) agreements(ctx context.Context, api string) (RemoteControl, error) {
	answer := RemoteControl{Nodes: []ControlNode{}}
	err := c.Call(ctx, http.MethodGet, api, nil, &answer)
	// Um Bindnet anterior a esta função não tem estes pedidos.
	if failure := (*Error)(nil); errors.As(err, &failure) && failure.Status == http.StatusNotFound {
		err = nil
	}
	return answer, err
}

func (c *Client) agreementAction(ctx context.Context, api, id, action string, terms map[string]any) error {
	var body any
	switch action {
	case "request":
		body = terms
	case "end", "view":
	default:
		return errors.New("Ação desconhecida.")
	}
	return c.Call(ctx, http.MethodPost, api+"/nodes/"+url.PathEscape(id)+"/"+action, body, nil)
}

// ExternalDisplay lê as sessões de ecrã externo.
func (c *Client) ExternalDisplay(ctx context.Context) (RemoteControl, error) {
	return c.agreements(ctx, displayAPI)
}

// DisplayAction pede ou encerra uma sessão de ecrã externo.
func (c *Client) DisplayAction(ctx context.Context, id, action string, terms map[string]any) error {
	return c.agreementAction(ctx, displayAPI, id, action, terms)
}

// pending devolve os pedidos por responder de um dos tipos de sessão.
func (c *Client) pending(ctx context.Context, kind, api, title string, detail func(ControlTerms) string) ([]Request, error) {
	answer, err := c.agreements(ctx, api)
	found := []Request{}
	for _, node := range answer.Nodes {
		if node.State == "pending_in" {
			found = append(found, Request{Kind: kind, ID: node.ID, Title: node.Name + title, Detail: detail(node.ControlTerms)})
		}
	}
	return found, err
}

// decideAgreement aceita o que foi pedido, tal como foi mostrado; no painel pode aceitar-se menos.
func (c *Client) decideAgreement(ctx context.Context, api, id string, approve bool) error {
	path := api + "/nodes/" + id
	if !approve {
		return c.Call(ctx, http.MethodPost, path+"/end", nil, nil)
	}
	answer, err := c.agreements(ctx, api)
	if err != nil {
		return err
	}
	for _, node := range answer.Nodes {
		if strings.EqualFold(node.ID, id) && node.State == "pending_in" {
			return c.Call(ctx, http.MethodPost, path+"/accept", node.ControlTerms, nil)
		}
	}
	return errors.New("Este pedido já não está à espera.")
}

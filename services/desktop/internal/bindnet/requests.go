package bindnet

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Pairing traz só o que o painel nativo usa.
type Pairing struct {
	ID                string   `json:"id"`
	Status            string   `json:"status"`
	PeerName          string   `json:"peerName"`
	PeerFingerprint   string   `json:"peerFingerprint"`
	Mobile            bool     `json:"mobile"`
	OfferEnabled      bool     `json:"offerEnabled"`
	PeerOfferEnabled  bool     `json:"peerOfferEnabled"`
	PeerOfferServices []string `json:"peerOfferServices"`
}

type SSHRequest struct {
	ID       int64  `json:"id"`
	PeerName string `json:"peerName"`
	State    string `json:"state"`
}

type Grant struct {
	PairingID string `json:"pairingId"`
	State     string `json:"state"`
	Country   string `json:"country"`
}

// Request é um pedido à espera de decisão: pairing, control, ssh ou vpn.
type Request struct {
	Kind    string   `json:"kind"`
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Detail  string   `json:"detail"`
	Pairing *Pairing `json:"pairing,omitempty"`
}

func (r Request) Key() string { return r.Kind + ":" + r.ID }

// Requests lê tudo o que espera resposta. O SSH vem primeiro, porque expira em 60 s.
func (c *Client) Requests(ctx context.Context) ([]Request, error) {
	var pairings []Pairing
	if err := c.Call(ctx, http.MethodGet, "/mesh/pairings", nil, &pairings); err != nil {
		return nil, err
	}
	var ssh struct{ Requests []SSHRequest }
	if err := c.Call(ctx, http.MethodGet, "/mesh/ssh", nil, &ssh); err != nil {
		return nil, err
	}
	found := []Request{}
	for _, item := range ssh.Requests {
		if item.State == "pending" {
			found = append(found, Request{Kind: "ssh", ID: strconv.FormatInt(item.ID, 10), Title: item.PeerName + " quer abrir uma sessão SSH",
				Detail: "Fica com acesso à linha de comandos deste computador. Expira em 60 segundos."})
		}
	}
	for _, item := range pairings {
		switch {
		case item.Status == "pending_in":
			name := item.PeerName
			if name == "" {
				name = item.PeerFingerprint
			}
			found = append(found, Request{Kind: "pairing", ID: item.ID, Title: name + " quer emparelhar", Detail: wishes(item), Pairing: &item})
		case item.Status == "active" && item.Mobile:
			var grant Grant
			if err := c.Call(ctx, http.MethodGet, "/mesh/pairings/"+url.PathEscape(item.ID)+"/vpn", nil, &grant); err != nil {
				return nil, err
			}
			if grant.State == "requested" {
				country := ""
				if grant.Country != "" {
					country = " (" + grant.Country + ")"
				}
				found = append(found, Request{Kind: "vpn", ID: item.ID, Title: item.PeerName + " pede a VPN",
					Detail: "Quer usar a internet pela VPN deste computador" + country + "."})
			}
		}
	}
	control, err := c.pending(ctx, "control", controlAPI, " pede controle remoto", ControlTerms.describe)
	if err != nil {
		return found, err
	}
	display, err := c.pending(ctx, "display", displayAPI, " pede ecrã externo", ControlTerms.describeDisplay)
	return append(append(found, control...), display...), err
}

func wishes(p Pairing) string {
	if p.Mobile {
		return "Celular · quer usar os seus serviços"
	}
	var parts []string
	if p.OfferEnabled {
		parts = append(parts, "quer usar os seus serviços")
	}
	if p.PeerOfferEnabled {
		parts = append(parts, fmt.Sprintf("oferece %d serviço(s)", len(p.PeerOfferServices)))
	}
	if len(parts) == 0 {
		parts = append(parts, "sem serviços")
	}
	return "Computador · " + strings.Join(parts, " e ")
}

// Decide responde a um pedido. Aceitar um emparelhamento exige os termos escolhidos.
func (c *Client) Decide(ctx context.Context, kind, id string, approve bool, terms map[string]any) error {
	id = url.PathEscape(id)
	switch kind {
	case "ssh":
		return c.Call(ctx, http.MethodPost, "/mesh/ssh/requests/"+id+"/decision", map[string]bool{"approve": approve}, nil)
	case "control":
		return c.decideAgreement(ctx, controlAPI, id, approve)
	case "display":
		return c.decideAgreement(ctx, displayAPI, id, approve)
	case "vpn":
		// Sem política: vale o país que o celular escolher.
		return c.Call(ctx, http.MethodPut, "/mesh/pairings/"+id+"/vpn", map[string]any{"allow": approve, "policy": nil}, nil)
	case "pairing":
		if !approve {
			return c.Call(ctx, http.MethodPost, "/mesh/pairings/"+id+"/end", nil, nil)
		}
		if terms == nil {
			return errors.New("Escolha o que partilha antes de aceitar.")
		}
		return c.Call(ctx, http.MethodPost, "/mesh/pairings/"+id+"/accept", terms, nil)
	}
	return errors.New("Pedido desconhecido.")
}

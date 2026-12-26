package bindnet

import (
	"context"
	"net/http"
	"net/url"
)

type Peer struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Mobile bool   `json:"mobile"`
	Via    string `json:"via,omitempty"`
}

type File struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	SizeBytes  int64  `json:"sizeBytes"`
	PeerName   string `json:"peerName,omitempty"`
	State      string `json:"state,omitempty"`
	ShareToken string `json:"shareToken,omitempty"`
}

func (c *Client) files(ctx context.Context, path string) ([]File, error) {
	found := []File{}
	err := c.Call(ctx, http.MethodGet, path, nil, &found)
	return found, err
}

// Inbox são os ficheiros recebidos que ainda esperam aceitação.
func (c *Client) Inbox(ctx context.Context) ([]File, error) {
	all, err := c.files(ctx, "/files/inbox")
	pending := []File{}
	for _, file := range all {
		if file.State == "pending" {
			pending = append(pending, file)
		}
	}
	return pending, err
}

func (c *Client) Stored(ctx context.Context) ([]File, error) { return c.files(ctx, "/files") }

func (c *Client) Shared(ctx context.Context, peer string) ([]File, error) {
	return c.files(ctx, "/files/peers/"+url.PathEscape(peer)+"/shared")
}

func (c *Client) Peers(ctx context.Context) ([]Peer, error) {
	found := []Peer{}
	err := c.Call(ctx, http.MethodGet, "/files/peers", nil, &found)
	return found, err
}

// AcceptFile aceita um ficheiro recebido e devolve o id com que fica no Bindnet.
func (c *Client) AcceptFile(ctx context.Context, id string) (string, error) {
	var file File
	err := c.Call(ctx, http.MethodPost, "/files/inbox/"+url.PathEscape(id)+"/accept", nil, &file)
	return file.ID, err
}

func (c *Client) DiscardFile(ctx context.Context, id string) error {
	return c.Call(ctx, http.MethodDelete, "/files/inbox/"+url.PathEscape(id), nil, nil)
}

// CopyShared traz para o Bindnet um ficheiro partilhado por outro computador.
func (c *Client) CopyShared(ctx context.Context, peer, id string) (string, error) {
	var file File
	err := c.Call(ctx, http.MethodPost, "/files/peers/"+url.PathEscape(peer)+"/shared/"+url.PathEscape(id)+"/fetch", nil, &file)
	return file.ID, err
}

// Services são os nomes que este Bindnet pode oferecer a um celular ou a um computador.
func (c *Client) Services(ctx context.Context, mobile bool) ([]string, error) {
	names := []string{}
	if mobile {
		var services []struct{ Name string }
		err := c.Call(ctx, http.MethodGet, "/mesh/mobile-services", nil, &services)
		for _, service := range services {
			names = append(names, service.Name)
		}
		return names, err
	}
	var answer struct {
		Exposures []struct{ FQDN string }
	}
	err := c.Call(ctx, http.MethodGet, "/mesh/exposures", nil, &answer)
	for _, exposure := range answer.Exposures {
		names = append(names, exposure.FQDN)
	}
	return names, err
}

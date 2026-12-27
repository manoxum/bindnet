package mesh

import (
	"context"
	"sync"

	"bindnet/backend/internal/files/peers/channel"
	"bindnet/backend/internal/files/peers/mailbox"
	"bindnet/backend/internal/pairing"
)

// Node e um destino de ficheiros: um computador ou celular emparelhado com
// este no, ou um celular de outro computador (Via), alcancado por ele.
type Node struct {
	// ID e o do emparelhamento; num celular de outro no, "<emparelhamento>:<celular>".
	ID     string `json:"id"`
	Name   string `json:"name"`
	Mobile bool   `json:"mobile"`
	Via    string `json:"via,omitempty"`
	// Services: o que esse computador deixa usar a partir daqui (so para o app).
	Services []string `json:"services,omitempty"`
}

// Directory sabe que destinos existem na malha, alem do canal com cada no.
type Directory struct {
	*channel.Channel
	phones phoneCache
}

func NewDirectory(c *channel.Channel) *Directory { return &Directory{Channel: c} }

// Reachable diz se os outros nos podem enviar ficheiros a este celular: a
// pessoa ligou-o no app e o dono libertou-lhe tudo.
func (p *Directory) Reachable(ctx context.Context, pr pairing.Pairing) bool {
	return UsesMesh(pr) && mailbox.MeshVisible(ctx, p.Store.DB, pr.ID)
}

// UsesMesh: so um celular a quem o dono libertou tudo chega aos outros nos; um
// a quem deu alguns servicos (de um convidado, por exemplo) nao os ve.
func UsesMesh(pr pairing.Pairing) bool { return pr.Mobile && pr.OfferEnabled && pr.OfferAll }

// Nodes junta os destinos possiveis para quem pede: o painel (from vazio) ou um
// celular, que nao se ve a si proprio nem aos que nao se mostram na malha.
func (p *Directory) Nodes(ctx context.Context, from string) ([]Node, error) {
	live, err := p.Pairing.Live(ctx)
	if err != nil {
		return nil, err
	}
	remote := make([][]Node, len(live))
	var wait sync.WaitGroup
	nodes := []Node{}
	for i, pr := range live {
		if pr.ID == from || (pr.Mobile && from != "" && !p.Reachable(ctx, pr)) {
			continue
		}
		node := Node{ID: pr.ID, Name: pr.PeerName, Mobile: pr.Mobile}
		if from != "" && pr.PeerOfferEnabled {
			node.Services = pr.PeerOfferReshare
		}
		nodes = append(nodes, node)
		if !pr.Mobile {
			wait.Add(1)
			go func() {
				defer wait.Done()
				remote[i] = p.remotePhones(ctx, pr)
			}()
		}
	}
	wait.Wait()
	for _, phones := range remote {
		nodes = append(nodes, phones...)
	}
	return nodes, nil
}

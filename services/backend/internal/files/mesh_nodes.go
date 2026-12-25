package files

import (
	"context"
	"database/sql"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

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

// sender identifica o no da malha de onde veio um ficheiro para um celular;
// vazio quando foi o dono, no painel.
type sender struct{ pairingID, name string }

const (
	remotePhonesTTL     = 30 * time.Second
	remotePhonesTimeout = 4 * time.Second
)

// phoneCache guarda por pouco tempo os celulares que os outros nos anunciam:
// o painel e o app perguntam muitas vezes.
type phoneCache struct {
	mu   sync.Mutex
	seen map[string]cachedPhones
}

type cachedPhones struct {
	at     time.Time
	phones []Node
}

func (c *phoneCache) get(id string) ([]Node, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.seen[id]
	return entry.phones, ok && time.Since(entry.at) < remotePhonesTTL
}

func (c *phoneCache) put(id string, phones []Node) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.seen == nil {
		c.seen = map[string]cachedPhones{}
	}
	c.seen[id] = cachedPhones{at: time.Now(), phones: phones}
}

func setMeshVisible(ctx context.Context, db *sql.DB, pairingID string, visible bool) error {
	_, err := db.ExecContext(ctx, `INSERT INTO phone_mesh_visibility (pairing_id, visible) VALUES ($1, $2)
		ON CONFLICT (pairing_id) DO UPDATE SET visible = EXCLUDED.visible`, pairingID, visible)
	return err
}

func meshVisible(ctx context.Context, db *sql.DB, pairingID string) bool {
	var visible bool
	err := db.QueryRowContext(ctx, `SELECT visible FROM phone_mesh_visibility WHERE pairing_id = $1`, pairingID).Scan(&visible)
	return err == nil && visible
}

// reachable diz se os outros nos podem enviar ficheiros a este celular: a
// pessoa ligou-o no app e o dono libertou-lhe tudo.
func (p *Peers) reachable(ctx context.Context, pr pairing.Pairing) bool {
	return usesMesh(pr) && meshVisible(ctx, p.svc.db, pr.ID)
}

// usesMesh: so um celular a quem o dono libertou tudo chega aos outros nos; um
// a quem deu alguns servicos (de um convidado, por exemplo) nao os ve.
func usesMesh(pr pairing.Pairing) bool { return pr.Mobile && pr.OfferEnabled && pr.OfferAll }

// nodes junta os destinos possiveis para quem pede: o painel (from vazio) ou um
// celular, que nao se ve a si proprio nem aos que nao se mostram na malha.
func (p *Peers) nodes(ctx context.Context, from string) ([]Node, error) {
	live, err := p.pairing.Live(ctx)
	if err != nil {
		return nil, err
	}
	remote := make([][]Node, len(live))
	var wait sync.WaitGroup
	nodes := []Node{}
	for i, pr := range live {
		if pr.ID == from || (pr.Mobile && from != "" && !p.reachable(ctx, pr)) {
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

// remotePhones pergunta a outro computador que celulares dele aceitam ficheiros
// da malha. Uma versao antiga responde 404: fica sem nenhum.
func (p *Peers) remotePhones(ctx context.Context, pr pairing.Pairing) []Node {
	if phones, fresh := p.phones.get(pr.ID); fresh {
		return phones
	}
	ctx, cancel := context.WithTimeout(ctx, remotePhonesTimeout)
	defer cancel()
	var out struct {
		Phones []Node `json:"phones"`
	}
	resp, err := p.peerRequest(ctx, pr, http.MethodGet, "/"+pr.ID+"/files/phones", nil, nil, nil)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode < 300 {
			_ = decodeJSON(io.LimitReader(resp.Body, 1<<18), &out)
		}
	}
	phones := []Node{}
	for _, phone := range out.Phones {
		if phone.ID != "" && !strings.Contains(phone.ID, ":") {
			phones = append(phones, Node{ID: pr.ID + ":" + phone.ID, Name: phone.Name, Mobile: true, Via: pr.PeerName})
		}
	}
	p.phones.put(pr.ID, phones)
	return phones
}

// ownPhones sao os celulares deste computador que se mostram aos outros nos.
func (p *Peers) ownPhones(ctx context.Context) ([]Node, error) {
	live, err := p.pairing.Live(ctx)
	phones := []Node{}
	for _, pr := range live {
		if pr.Mobile && p.reachable(ctx, pr) {
			phones = append(phones, Node{ID: pr.ID, Name: pr.PeerName, Mobile: true})
		}
	}
	return phones, err
}

package mesh

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"bindnet/backend/internal/files/reply"
	"bindnet/backend/internal/pairing"
)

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

// remotePhones pergunta a outro computador que celulares dele aceitam ficheiros
// da malha. Uma versao antiga responde 404: fica sem nenhum.
func (p *Directory) remotePhones(ctx context.Context, pr pairing.Pairing) []Node {
	if phones, fresh := p.phones.get(pr.ID); fresh {
		return phones
	}
	ctx, cancel := context.WithTimeout(ctx, remotePhonesTimeout)
	defer cancel()
	var out struct {
		Phones []Node `json:"phones"`
	}
	resp, err := p.PeerRequest(ctx, pr, http.MethodGet, "/"+pr.ID+"/files/phones", nil, nil, nil)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode < 300 {
			_ = reply.Decode(io.LimitReader(resp.Body, 1<<18), &out)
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

// OwnPhones sao os celulares deste computador que se mostram aos outros nos.
func (p *Directory) OwnPhones(ctx context.Context) ([]Node, error) {
	live, err := p.Pairing.Live(ctx)
	phones := []Node{}
	for _, pr := range live {
		if pr.Mobile && p.Reachable(ctx, pr) {
			phones = append(phones, Node{ID: pr.ID, Name: pr.PeerName, Mobile: true})
		}
	}
	return phones, err
}

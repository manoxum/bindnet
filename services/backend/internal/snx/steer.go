// Package snx leva as redes internas de um gateway Check Point (servico vpn-snx)
// aos dispositivos escolhidos: le o estado da ligacao e manda o worker encaminhar
// so essas redes. O resto do trafego nao e tocado.
package snx

import (
	"context"
	"io"
	"slices"
	"sync"
	"time"
)

// Client e um dispositivo do hotspot ligado agora (os bloqueados nao chegam ca).
type Client struct{ MAC, IP string }

// Conflict e uma rede deste computador que vence a rede interna.
type Conflict struct {
	Network string `json:"network"`
	Local   string `json:"local"`
	Device  string `json:"device"`
}

type service interface {
	Raw(ctx context.Context, method, path string, body io.Reader) (int, string, []byte, error)
}

type worker interface {
	Call(ctx context.Context, method, path string, body, dest any) error
}

// seenFor: o hotspot fala a cada 15 s; calado mais do que isto, ja nao ha clientes.
const seenFor = 40 * time.Second

type Steerer struct {
	access  func(context.Context) (Access, error)
	service service
	worker  worker
	gate    string // IP do vpn-snx na bridge "proxy"
	wake    chan struct{}

	apply sync.Mutex // um ciclo de cada vez

	mu        sync.Mutex
	iface     string
	clients   []Client
	seen      time.Time
	active    bool
	conflicts []Conflict
	problem   string
}

func NewSteerer(access func(context.Context) (Access, error), service service, worker worker, gateway string) *Steerer {
	// active: o primeiro ciclo sem nada a fazer limpa o que um reinicio deixou.
	return &Steerer{access: access, service: service, worker: worker, gate: gateway, active: true, wake: make(chan struct{}, 1)}
}

// Live guarda quem esta ligado ao hotspot.
func (s *Steerer) Live(iface string, clients []Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.iface, s.clients, s.seen = iface, slices.Clone(clients), time.Now()
}

// Wake antecipa o proximo ciclo, depois de uma mudanca no painel.
func (s *Steerer) Wake() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Steerer) Run(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		s.Reconcile(ctx)
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
		case <-ticker.C:
		}
	}
}

// Result e o que correu no ultimo ciclo.
func (s *Steerer) Result() ([]Conflict, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Conflict{}, s.conflicts...), s.problem
}

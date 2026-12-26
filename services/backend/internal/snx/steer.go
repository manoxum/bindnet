// Package snx leva as redes internas de um gateway Check Point (servico vpn-snx)
// aos dispositivos escolhidos: le o estado da ligacao e manda o worker encaminhar
// so essas redes. O resto do trafego nao e tocado.
package snx

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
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

func (s *Steerer) Reconcile(ctx context.Context) {
	s.apply.Lock()
	defer s.apply.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	access, err := s.access(ctx)
	if err != nil {
		s.report(nil, "falha ao ler quem tem acesso", err)
		return
	}
	// Sem servico ou sem ligacao nao ha redes: o encaminhamento sai.
	networks := s.networks(ctx)

	s.mu.Lock()
	iface, clients, active := s.iface, s.clients, s.active
	if time.Since(s.seen) > seenFor {
		clients = nil
	}
	s.mu.Unlock()
	addresses := []string{}
	for _, c := range clients {
		if c.IP != "" && slices.Contains(access.MACs, c.MAC) && !slices.Contains(addresses, c.IP) {
			addresses = append(addresses, c.IP)
		}
	}
	wanted := len(networks) > 0 && (access.Host || len(addresses) > 0)
	if !wanted && !active {
		s.report([]Conflict{}, "", nil)
		return
	}
	var reply struct {
		Conflicts []Conflict `json:"conflicts"`
	}
	err = s.worker.Call(ctx, http.MethodPost, "/vpn/snx/apply", map[string]any{
		"interface": iface, "gateway": s.gate, "networks": networks, "clients": addresses, "host": access.Host,
	}, &reply)
	s.mu.Lock()
	s.active = wanted || err != nil && active
	s.mu.Unlock()
	if err != nil {
		s.report(nil, "o worker nao aplicou o encaminhamento", err)
		return
	}
	s.report(reply.Conflicts, "", nil)
}

func (s *Steerer) networks(ctx context.Context) []string {
	code, _, data, err := s.service.Raw(ctx, http.MethodGet, "/snx", nil)
	var status struct {
		State    string   `json:"state"`
		Networks []string `json:"networks"`
	}
	if err != nil || code != http.StatusOK || json.Unmarshal(data, &status) != nil || status.State != "connected" {
		return []string{}
	}
	return append([]string{}, status.Networks...)
}

// report guarda o resultado e so regista no log quando muda.
func (s *Steerer) report(conflicts []Conflict, problem string, err error) {
	if err != nil {
		problem = fmt.Sprintf("%s: %v", problem, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if problem != "" && problem != s.problem {
		log.Printf("[backend] snx: %s", problem)
	}
	s.conflicts, s.problem = conflicts, problem
}

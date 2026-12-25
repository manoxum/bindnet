package mobile

import (
	"bindnet/vpn-egress/internal/forward"
	"bindnet/vpn-egress/internal/selection"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/netip"
	"sync"
	"time"
)

// phoneAddress e o endereco que todos os apps usam no proprio tunel; aqui cada
// ligacao recebe um diferente, trocado nos pacotes a entrada e a saida.
var phoneAddress = netip.MustParseAddr("198.18.0.1")

const reconcileInterval = 3 * time.Second

// Applier e o forward.Manager que prende cada IP a politica.
type Applier interface {
	Apply(ctx context.Context, clients []forward.Client) ([]forward.Result, error)
}

type session struct {
	address netip.Addr
	policy  selection.Policy
	out     chan []byte // molduras a enviar; cheia = pacote perdido, como numa rede
	status  string
}

// push nunca bloqueia: atrasar aqui parava todos os celulares.
func (s *session) push(frame []byte) {
	select {
	case s.out <- frame:
	default:
	}
}

// Router reparte os pacotes entre a interface do contentor e os celulares.
type Router struct {
	apply Applier
	open  func(context.Context) (io.ReadWriteCloser, error)
	wake  chan struct{}

	mu       sync.Mutex
	device   io.ReadWriteCloser
	sessions map[netip.Addr]*session
}

func NewRouter(apply Applier) *Router {
	return newRouter(apply, func(ctx context.Context) (io.ReadWriteCloser, error) { return openDevice(ctx) })
}

func newRouter(apply Applier, open func(context.Context) (io.ReadWriteCloser, error)) *Router {
	return &Router{apply: apply, open: open, wake: make(chan struct{}, 1), sessions: map[netip.Addr]*session{}}
}

// Run mantem as reservas de tuneis dos celulares ligados ate ctx terminar.
func (r *Router) Run(ctx context.Context) {
	ticker := time.NewTicker(reconcileInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			r.mu.Lock()
			if r.device != nil {
				_ = r.device.Close()
			}
			r.mu.Unlock()
			return
		case <-ticker.C:
		case <-r.wake:
		}
		r.reconcile(ctx)
	}
}

func (r *Router) reconcile(ctx context.Context) {
	r.mu.Lock()
	clients := make([]forward.Client, 0, len(r.sessions))
	for address, s := range r.sessions {
		clients = append(clients, forward.Client{IP: address.String(), Policy: s.policy})
	}
	r.mu.Unlock()
	results, err := r.apply.Apply(ctx, clients)
	if err != nil {
		log.Printf("[vpn-egress] celulares: %v", err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, result := range results {
		address, parseErr := netip.ParseAddr(result.IP)
		s := r.sessions[address]
		if parseErr != nil || s == nil {
			continue
		}
		if err != nil {
			result.Ready, result.Error = false, "o servidor não conseguiu encaminhar a VPN"
		}
		data, _ := json.Marshal(map[string]any{"ready": result.Ready, "exitIp": result.ExitIP, "country": result.Country, "error": result.Error})
		if string(data) != s.status {
			s.status = string(data)
			s.push(encodeFrame(frameStatus, data))
		}
	}
}

func (r *Router) join(ctx context.Context, policy selection.Policy) (*session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.device == nil {
		device, err := r.open(ctx)
		if err != nil {
			return nil, err
		}
		r.device = device
		go r.deliver(device)
	}
	address := netip.MustParsePrefix(network).Addr().Next()
	for range 253 {
		address = address.Next()
		if r.sessions[address] == nil {
			s := &session{address: address, policy: policy, out: make(chan []byte, 512)}
			r.sessions[address] = s
			r.signal()
			return s, nil
		}
	}
	return nil, errors.New("celulares a mais ligados à VPN")
}

func (r *Router) leave(s *session) {
	r.mu.Lock()
	delete(r.sessions, s.address)
	r.mu.Unlock()
	r.signal()
}

func (r *Router) signal() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

// forwardOut poe um pacote do celular na interface. So destinos publicos: a
// rede do computador e os outros celulares nunca se alcancam por aqui.
func (r *Router) forwardOut(s *session, packet []byte) {
	if !validIPv4(packet) || sourceOf(packet) != phoneAddress || !public(destinationOf(packet)) {
		return
	}
	setSource(packet, s.address)
	_, _ = r.device.Write(packet)
}

// deliver leva cada pacote de volta ao celular a que pertence.
func (r *Router) deliver(device io.Reader) {
	buffer := make([]byte, maxPayload)
	for {
		n, err := device.Read(buffer)
		if err != nil {
			return
		}
		packet := buffer[:n]
		if !validIPv4(packet) {
			continue
		}
		r.mu.Lock()
		s := r.sessions[destinationOf(packet)]
		r.mu.Unlock()
		if s != nil {
			setDestination(packet, phoneAddress)
			s.push(encodeFrame(framePacket, packet))
		}
	}
}

func public(ip netip.Addr) bool {
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !netip.MustParsePrefix("100.64.0.0/10").Contains(ip) && !netip.MustParsePrefix("198.18.0.0/15").Contains(ip)
}

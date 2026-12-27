package link

import (
	"context"
	"errors"
	"log"
	"net"
	"strconv"
	"sync"
	"time"

	"bindnet/vpn-snx/internal/client"
)

// Dialer liga e desliga; nos testes nao ha SNX.
type Dialer interface {
	Connect(context.Context, client.Target) (client.Session, error)
	Disconnect()
}

type Supervisor struct {
	dialer Dialer
	store  store
	tunnel func(context.Context) *Tunnel
	reach  func(context.Context, Config) error
	// prepare corre antes de cada tentativa.
	prepare func()
	watch   time.Duration
	pause   func(failures int) time.Duration

	mu      sync.Mutex
	config  Config
	status  Status
	attempt context.CancelFunc
	wake    chan struct{}
}

// untested: tentativas falhadas seguidas com credenciais que nunca funcionaram.
// Cada uma pode contar para o bloqueio da conta.
const untested = 3

func New(path string, dialer Dialer, prepare func()) *Supervisor {
	s := &Supervisor{dialer: dialer, store: store{path}, tunnel: readTunnel, reach: reach, prepare: prepare,
		watch: 3 * time.Second, pause: pause, wake: make(chan struct{}, 1)}
	s.config = s.store.load()
	s.status = s.resting()
	return s
}

func pause(failures int) time.Duration {
	return min(10*time.Second<<min(failures-1, 5), 5*time.Minute)
}

// reach distingue «sem rede ate ao gateway» de uma recusa, sem gastar a senha.
func reach(ctx context.Context, config Config) error {
	port := config.Port
	if port == 0 {
		port = 443
	}
	connection, err := (&net.Dialer{Timeout: 8 * time.Second}).DialContext(ctx, "tcp4", net.JoinHostPort(config.Server, strconv.Itoa(port)))
	if err != nil {
		return errors.New("o gateway nao responde; confirme o endereco e a internet")
	}
	return connection.Close()
}

// Run mantem a ligacao ate ctx acabar.
func (s *Supervisor) Run(ctx context.Context) {
	for ctx.Err() == nil {
		s.mu.Lock()
		config := s.config
		attempt, cancel := context.WithCancel(ctx)
		s.attempt, s.status = cancel, s.resting()
		// O aviso ja esta atendido: se ficasse, gastava-se outra tentativa de senha.
		select {
		case <-s.wake:
		default:
		}
		s.mu.Unlock()
		if config.Enabled && config.ready() {
			s.keep(attempt, config)
			s.dialer.Disconnect()
		}
		// Parado: espera por uma mudanca. O estado fica como keep o deixou.
		select {
		case <-ctx.Done():
		case <-s.wake:
		}
		cancel()
	}
}

// keep liga e religa com a mesma configuracao. Volta quando ela muda ou quando
// nao vale a pena insistir.
func (s *Supervisor) keep(ctx context.Context, config Config) {
	failures, proven := 0, false
	for ctx.Err() == nil {
		s.set(ctx, func(status *Status) { status.State = StateConnecting })
		s.dialer.Disconnect()
		s.prepare()
		err := s.reach(ctx, config)
		used := err == nil
		if used {
			var session client.Session
			if session, err = s.dialer.Connect(ctx, config.target()); err == nil {
				if err = s.follow(ctx, session); err == nil {
					return
				}
				proven, failures = true, 0
			}
		}
		if ctx.Err() != nil {
			return
		}
		var unknown *client.UntrustedError
		var refused *client.RefusedError
		switch {
		case errors.As(err, &unknown):
			s.stop(ctx, StateTrust, err, unknown.Fingerprint)
			return
		case errors.As(err, &refused):
			s.stop(ctx, StateFailed, err, "")
			return
		}
		failures++
		if used && !proven && failures >= untested {
			s.stop(ctx, StateFailed, err, "")
			return
		}
		log.Printf("[vpn-snx] sem ligacao: %v", err)
		s.stop(ctx, StateWaiting, err, "")
		select {
		case <-ctx.Done():
		case <-time.After(s.pause(failures)):
		}
	}
}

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

// Estados, como o painel os le.
const (
	StateUnset      = "unset"      // sem gateway nem credenciais
	StateOff        = "off"        // desligado pela pessoa
	StateConnecting = "connecting" // a tentar agora
	StateWaiting    = "waiting"    // falhou; volta a tentar sozinho
	StateTrust      = "trust"      // a espera de que confirmem o certificado
	StateFailed     = "failed"     // parou: repetir sozinho seria pior
	StateConnected  = "connected"
)

// Status nunca leva a senha.
type Status struct {
	State       string         `json:"state"`
	Server      string         `json:"server,omitempty"`
	Username    string         `json:"username,omitempty"`
	Error       string         `json:"error,omitempty"`
	Fingerprint string         `json:"fingerprint,omitempty"` // a confirmar, ou a que esta confirmada
	Session     client.Session `json:"session"`
	Networks    []string       `json:"networks"`
	Skipped     []string       `json:"skipped,omitempty"`
	Since       *time.Time     `json:"since,omitempty"`
}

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

// resting e o estado sem ligacao nem tentativa.
func (s *Supervisor) resting() Status {
	state := StateOff
	if !s.config.ready() {
		state = StateUnset
	}
	return Status{State: state, Server: address(s.config), Username: s.config.Username, Fingerprint: s.config.Trusted, Networks: []string{}}
}

func address(config Config) string {
	if config.Port == 0 {
		return config.Server
	}
	return net.JoinHostPort(config.Server, strconv.Itoa(config.Port))
}

func (s *Supervisor) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

// change grava e recomeca do zero com a configuracao nova.
func (s *Supervisor) change(edit func(Config) (Config, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next, err := edit(s.config)
	if err == nil {
		err = s.store.save(next)
	}
	if err != nil {
		return err
	}
	s.config = next
	if s.attempt != nil {
		s.attempt()
	}
	select {
	case s.wake <- struct{}{}:
	default:
	}
	return nil
}

func (s *Supervisor) Configure(address, username, password string) error {
	return s.change(func(c Config) (Config, error) { return c.change(address, username, password) })
}

func (s *Supervisor) Forget() error {
	return s.change(func(Config) (Config, error) { return Config{}, nil })
}

func (s *Supervisor) Enable(on bool) error {
	return s.change(func(c Config) (Config, error) {
		if on && !c.ready() {
			return c, errors.New("configure primeiro o gateway, o utilizador e a senha")
		}
		c.Enabled = on
		return c, nil
	})
}

// Trust confirma a impressao digital que o painel mostrou; tem de ser a que esta a espera.
func (s *Supervisor) Trust(fingerprint string) error {
	waiting := s.Status()
	if waiting.State != StateTrust || fingerprint == "" || waiting.Fingerprint != fingerprint {
		return errors.New("nao ha nenhum certificado com essa impressao digital a espera")
	}
	return s.change(func(c Config) (Config, error) {
		if address(c) != waiting.Server {
			return c, errors.New("o gateway mudou entretanto")
		}
		c.Trusted = fingerprint
		return c, nil
	})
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

// arrival e quanto o tunel pode demorar a aparecer depois de o SNX dizer que ligou.
const arrival = 10

// follow vigia o tunel. So volta sem erro se ctx acabar.
func (s *Supervisor) follow(ctx context.Context, session client.Session) error {
	since, missing := time.Now(), 0
	for seen := false; ; {
		tunnel := s.tunnel(ctx)
		if ctx.Err() != nil {
			return nil
		}
		switch {
		case tunnel != nil:
			seen, missing = true, 0
			s.set(ctx, func(status *Status) {
				status.State, status.Error, status.Session, status.Since = StateConnected, "", session, &since
				status.Networks, status.Skipped = append([]string{}, tunnel.Networks...), tunnel.Skipped
			})
		case seen:
			return errors.New("o tunel caiu")
		default:
			if missing++; missing > arrival {
				return errors.New("o SNX ligou, mas nao abriu o tunel")
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(s.watch):
		}
	}
}

func (s *Supervisor) stop(ctx context.Context, state string, err error, fingerprint string) {
	s.set(ctx, func(status *Status) {
		*status = s.resting()
		status.State, status.Error = state, err.Error()
		if fingerprint != "" {
			status.Fingerprint = fingerprint
		}
	})
}

// set so escreve se a tentativa ainda for a atual.
func (s *Supervisor) set(ctx context.Context, edit func(*Status)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx.Err() == nil {
		edit(&s.status)
	}
}

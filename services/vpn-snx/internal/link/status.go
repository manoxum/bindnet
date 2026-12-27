package link

import (
	"context"
	"net"
	"strconv"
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

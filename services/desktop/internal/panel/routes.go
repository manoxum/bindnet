package panel

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"bindnet/desktop/internal/bindnet"
)

// App é o que a janela pode ver e pedir.
type App interface {
	State() any
	Opened()
	ExtendScreen(node string) error
	ShowWindow(page string)
	Quit()
	Client() *bindnet.Client
	Refresh()
	SignIn(ctx context.Context, server, username, password string) error
	SignOut()
	Service(ctx context.Context, action string) error
	Autostart(enabled bool) error
	Send(source, name string, size int64, peer bindnet.Peer)
	AcceptFile(file bindnet.File)
	DiscardFile(ctx context.Context, file bindnet.File) error
	SaveStored(file bindnet.File)
	SaveShared(peer bindnet.Peer, file bindnet.File)
	Transfer(id int, action string) error
	ClearTransfers(sending bool)
	OpenPanel() error
}

type command struct {
	Server, Username, Password string
	Kind, ID, Action           string
	Approve, Enabled, Sending  bool
	Terms                      map[string]any
	Transfer                   int
	Peer                       bindnet.Peer
	File                       bindnet.File
	Layout                     bindnet.ControlLayout
	Screens                    bindnet.Screens
	Secret                     bindnet.PasswordInput
}

func (s *Server) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/events", s.stream)
	mux.HandleFunc("POST /api/send", s.receive)
	mux.HandleFunc("GET /api/services", func(w http.ResponseWriter, r *http.Request) {
		names, err := s.App.Client().Services(r.Context(), r.URL.Query().Get("mobile") == "true")
		reply(w, names, err)
	})
	mux.HandleFunc("GET /api/shared", func(w http.ResponseWriter, r *http.Request) {
		files, err := s.App.Client().Shared(r.Context(), r.URL.Query().Get("peer"))
		reply(w, files, err)
	})
	s.sessionRoutes(mux)
	actions := map[string]func(context.Context, command) error{
		"login":     func(ctx context.Context, c command) error { return s.App.SignIn(ctx, c.Server, c.Username, c.Password) },
		"logout":    func(context.Context, command) error { s.App.SignOut(); return nil },
		"refresh":   func(context.Context, command) error { s.App.Refresh(); return nil },
		"service":   func(_ context.Context, c command) error { return s.App.Service(context.Background(), c.Action) },
		"autostart": func(_ context.Context, c command) error { return s.App.Autostart(c.Enabled) },
		"decide": func(ctx context.Context, c command) error {
			defer s.App.Refresh()
			return s.App.Client().Decide(ctx, c.Kind, c.ID, c.Approve, c.Terms)
		},
		"accept-file":  func(_ context.Context, c command) error { s.App.AcceptFile(c.File); return nil },
		"discard-file": func(ctx context.Context, c command) error { return s.App.DiscardFile(ctx, c.File) },
		"save":         func(_ context.Context, c command) error { s.save(c); return nil },
		"transfer":     func(_ context.Context, c command) error { return s.App.Transfer(c.Transfer, c.Action) },
		"clear":        func(_ context.Context, c command) error { s.App.ClearTransfers(c.Sending); return nil },
		"control-layout": func(ctx context.Context, c command) error {
			defer s.App.Refresh()
			return s.App.Client().SetControlLayout(ctx, c.ID, c.Layout)
		},
		"control": func(ctx context.Context, c command) error {
			// Não passa pelo servidor: vai direto ao agente deste computador.
			// Com termos, falta a sessão de ecrã externo: a um celular vale logo.
			if c.Action == "monitor" {
				if len(c.Terms) > 0 {
					if err := s.App.Client().DisplayAction(ctx, c.ID, "request", c.Terms); err != nil {
						return err
					}
					s.App.Refresh()
				}
				return s.App.ExtendScreen(c.ID)
			}
			defer s.App.Refresh()
			return s.App.Client().ControlAction(ctx, c.ID, c.Action, c.Terms)
		},
		"panel": func(context.Context, command) error { return s.App.OpenPanel() },
		"quit":  func(context.Context, command) error { s.App.Quit(); return nil },
	}
	for name, action := range s.sessionActions() {
		actions[name] = action
	}
	mux.HandleFunc("POST /api/do/{action}", func(w http.ResponseWriter, r *http.Request) {
		action, found := actions[r.PathValue("action")]
		if !found {
			http.NotFound(w, r)
			return
		}
		var c command
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&c); err != nil && !errors.Is(err, io.EOF) {
			reply(w, nil, errors.New("Pedido inválido."))
			return
		}
		reply(w, map[string]bool{"ok": true}, action(r.Context(), c))
	})
}

func (s *Server) save(c command) {
	if c.Peer.ID == "" {
		s.App.SaveStored(c.File)
	} else {
		s.App.SaveShared(c.Peer, c.File)
	}
}

// receive guarda primeiro uma cópia: a janela pode fechar sem interromper o envio.
func (s *Server) receive(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	name := filepath.Base(query.Get("name"))
	file, err := os.CreateTemp("", "bindnet-*")
	if err != nil {
		reply(w, nil, err)
		return
	}
	size, err := io.Copy(file, http.MaxBytesReader(w, r.Body, bindnet.MaxFileBytes))
	err = errors.Join(err, file.Close())
	if err == nil && size == 0 {
		err = errors.New("O ficheiro está vazio.")
	}
	if err != nil {
		_ = os.Remove(file.Name())
		reply(w, nil, err)
		return
	}
	s.App.Send(file.Name(), name, size, bindnet.Peer{ID: query.Get("peer"), Name: query.Get("peerName")})
	reply(w, map[string]bool{"ok": true}, nil)
}

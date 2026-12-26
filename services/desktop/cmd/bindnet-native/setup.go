//go:build linux

package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"bindnet/desktop/internal/native"
	"bindnet/desktop/internal/system"
)

//go:embed page/setup.html
var setupPage []byte

type progress struct {
	mu       sync.Mutex
	Step     string `json:"step"`
	Error    string `json:"error,omitempty"`
	Panel    string `json:"panel,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

func (p *progress) set(change func()) {
	p.mu.Lock()
	defer p.mu.Unlock()
	change()
}

// setup serve a página só neste computador, num endereço secreto, e termina quando a senha foi vista.
func setup(ctx context.Context) error {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	state, seen := &progress{Step: "À espera da sua autorização…"}, make(chan struct{})
	secret, mux := "/"+rand.Text(), http.NewServeMux()
	mux.HandleFunc("GET "+secret, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		_, _ = w.Write(setupPage)
	})
	mux.HandleFunc("GET "+secret+"/state", func(w http.ResponseWriter, _ *http.Request) {
		state.mu.Lock()
		defer state.mu.Unlock()
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(state)
	})
	var once sync.Once
	mux.HandleFunc("POST "+secret+"/done", func(http.ResponseWriter, *http.Request) { once.Do(func() { close(seen) }) })
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	defer server.Close()
	go func() { _ = server.Serve(listener) }()
	if err := system.Open("http://" + listener.Addr().String() + secret); err != nil {
		return err
	}
	err = elevated(ctx, func(line string) {
		state.set(func() {
			if fields := strings.Split(line, "\t"); len(fields) == 3 && fields[0] == "credentials" {
				state.Username, state.Password = fields[1], fields[2]
				return
			}
			state.Step = line
		})
	}, "install", "--setup")
	state.set(func() {
		if err != nil {
			state.Error = err.Error()
			return
		}
		state.Panel = native.PanelURL(nil)
	})
	// Quem fechou a página não a volta a pedir: não ficar à espera para sempre.
	select {
	case <-seen:
	case <-ctx.Done():
	case <-time.After(15 * time.Minute):
	}
	return err
}

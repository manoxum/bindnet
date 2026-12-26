// Package panel serve a janela em 127.0.0.1. Só a janela aberta por este programa tem acesso.
package panel

import (
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"

	"bindnet/desktop/internal/instance"
)

//go:embed static
var assets embed.FS

const cookieName = "bindnet_desktop"

type Server struct {
	App      App
	listener net.Listener
	secret   string // sessão da janela
	control  string // outro programa deste utilizador
	events   hub
	mu       sync.Mutex
	codes    map[string]bool // endereços de abertura por usar
}

func New(app App) (*Server, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	return &Server{App: app, listener: listener, secret: random(), control: random(), codes: map[string]bool{}}, nil
}

func random() string {
	data := make([]byte, 24)
	_, _ = rand.Read(data)
	return hex.EncodeToString(data)
}

func (s *Server) url() string { return "http://" + s.listener.Addr().String() }

func (s *Server) Descriptor() instance.Descriptor {
	return instance.Descriptor{URL: s.url(), Secret: s.control}
}

// LaunchURL abre a janela uma única vez: os argumentos de um processo são visíveis a outros utilizadores.
func (s *Server) LaunchURL() string {
	code := random()
	s.mu.Lock()
	s.codes[code] = true
	s.mu.Unlock()
	// O código vai na query: o caminho dá o nome à janela do Chrome, que tem de ser estável para ter ícone.
	return s.url() + "/open?code=" + code
}

func (s *Server) Serve() error { return http.Serve(s.listener, s.handler()) }

// Changed avisa a janela de que há um estado novo.
func (s *Server) Changed() { s.events.notify() }

func (s *Server) handler() http.Handler {
	pages := http.NewServeMux()
	static, _ := fs.Sub(assets, "static")
	pages.Handle("GET /", http.FileServerFS(static))
	s.routes(pages)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /open", s.open)
	mux.HandleFunc("POST /control/{action}", s.controlled)
	mux.Handle("/", s.private(pages))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Outro nome seria um site a apontar para este computador (DNS rebinding).
		if r.Host != s.listener.Addr().String() {
			http.Error(w, "endereço recusado", http.StatusForbidden)
			return
		}
		header := w.Header()
		header.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; base-uri 'none'; object-src 'none'; frame-ancestors 'none'; form-action 'none'")
		header.Set("Cache-Control", "no-store")
		header.Set("Referrer-Policy", "no-referrer")
		header.Set("X-Content-Type-Options", "nosniff")
		mux.ServeHTTP(w, r)
	})
}

func (s *Server) open(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	s.mu.Lock()
	valid := s.codes[code]
	delete(s.codes, code)
	s.mu.Unlock()
	if !valid {
		http.Error(w, "Abra o Bindnet pelo ícone na bandeja.", http.StatusForbidden)
		return
	}
	s.App.Opened()
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: s.secret, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) controlled(w http.ResponseWriter, r *http.Request) {
	if !same(r.Header.Get(instance.Header), s.control) {
		http.Error(w, "recusado", http.StatusForbidden)
		return
	}
	switch r.PathValue("action") {
	case "show":
		s.App.ShowWindow("")
	case "quit":
		s.App.Quit()
	default:
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) private(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(cookieName)
		// O cabeçalho próprio impede que outra página faça alterações com o cookie.
		if err != nil || !same(cookie.Value, s.secret) || r.Method != http.MethodGet && r.Header.Get("X-Bindnet") != "1" {
			http.Error(w, "Abra o Bindnet pelo ícone na bandeja.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func same(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

func reply(w http.ResponseWriter, value any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			err = errors.New("Ficheiro maior do que 128 MB.")
		}
		w.WriteHeader(http.StatusBadRequest)
		value = map[string]string{"error": err.Error()}
	}
	if err := json.NewEncoder(w).Encode(value); err != nil && !strings.Contains(err.Error(), "broken pipe") {
		log.Printf("resposta à janela falhou: %v", err)
	}
}

package jantit

import (
	"bindnet/backend/internal/vpn/jantit/archive"
	"bindnet/backend/internal/vpn/jantit/country"
	"bindnet/backend/internal/vpn/jantit/outcome"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

type Session struct {
	mu        sync.Mutex
	ID        string    `json:"id"`
	Server    string    `json:"server"`
	Country   string    `json:"country,omitempty"` // ISO de 2 letras do servidor escolhido
	Username  string    `json:"username"`
	Password  string    `json:"password"`
	Challenge Challenge `json:"challenge"`
	ExpiresAt time.Time `json:"expiresAt"`
	client    *Client
	account   string
	tokens    map[string]bool
	attempted bool
	result    any
}

type Sessions struct {
	mu   sync.Mutex
	rows map[string]*Session
}

func NewSessions() *Sessions { return &Sessions{rows: map[string]*Session{}} }

func randomText(size int) string {
	data := make([]byte, size)
	if _, err := rand.Read(data); err != nil {
		panic("[backend] gerador aleatório indisponível")
	}
	return hex.EncodeToString(data)
}

func (s *Sessions) New(server string, client *Client, challenge Challenge) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, row := range s.rows {
		if time.Now().After(row.ExpiresAt) {
			row.client.http.CloseIdleConnections()
			delete(s.rows, id)
		}
	}
	if len(s.rows) >= 8 {
		return nil, fmt.Errorf("demasiadas criações pendentes; aguarde a expiração")
	}
	row := &Session{ID: randomText(16), Server: server, Username: "bn" + randomText(6), Password: randomText(16), Challenge: challenge, ExpiresAt: time.Now().Add(15 * time.Minute), client: client}
	s.rows[row.ID] = row
	return row, nil
}

func (s *Sessions) Get(id string) *Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	row := s.rows[id]
	if row == nil || time.Now().After(row.ExpiresAt) {
		return nil
	}
	return row
}

// Lock impede dois pedidos de criarem/importarem a mesma conta em paralelo.
func (s *Session) Lock() bool { return s.mu.TryLock() }

func (s *Session) Unlock() { s.mu.Unlock() }

func (s *Session) Result() any { return s.result }

func (s *Session) SetResult(result any) { s.result = result }

// Profile é um perfil OpenVPN entregue pelo Jantit.
type Profile = archive.Profile

// CreationError distingue uma recusa explícita de um resultado incerto.
type CreationError = outcome.CreationError

// CountryOf devolve o código ISO (2 letras) do país do servidor.
func CountryOf(countryName, server string) string { return country.Of(countryName, server) }

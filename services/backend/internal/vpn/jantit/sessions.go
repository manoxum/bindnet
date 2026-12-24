package jantit

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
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

// CountryOf devolve o código ISO (2 letras) do país: o indicado pelo operador, se
// válido, ou o prefixo do servidor («ca1» → CA), como o Jantit nomeia os servidores.
func CountryOf(country, server string) string {
	letters := func(text string) bool {
		return len(text) >= 2 && text[0]|0x20 >= 'a' && text[0]|0x20 <= 'z' && text[1]|0x20 >= 'a' && text[1]|0x20 <= 'z'
	}
	code := ""
	switch {
	case len(country) == 2 && letters(country):
		code = country
	case letters(server):
		code = server[:2]
	}
	code = strings.ToUpper(code)
	if code == "UK" {
		return "GB"
	}
	return code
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
func (s *Session) Lock() bool           { return s.mu.TryLock() }
func (s *Session) Unlock()              { s.mu.Unlock() }
func (s *Session) Result() any          { return s.result }
func (s *Session) SetResult(result any) { s.result = result }

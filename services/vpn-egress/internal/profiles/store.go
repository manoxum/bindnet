package profiles

import (
	"bindnet/vpn-egress/internal/vpngate"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Store struct {
	mu  sync.Mutex
	dir string
}

func New(dir string) *Store { return &Store{dir: dir} }
func validID(id string) bool {
	return len(id) == 39 && strings.HasPrefix(id, "upload-") && strings.Trim(id[7:], "0123456789abcdef") == ""
}
func (s *Store) List() ([]Metadata, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.load()
	out := []Metadata{}
	for _, row := range rows {
		out = append(out, row.Metadata)
	}
	return out, err
}
func (s *Store) Servers() ([]vpngate.Server, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.load()
	out := []vpngate.Server{}
	for _, row := range rows {
		out = append(out, row.Server)
	}
	return out, err
}

// IsProfileID diz se id tem a forma de um perfil importado.
func IsProfileID(id string) bool { return validID(id) }

// RecordTest grava o resultado do teste de ligacao; false se o perfil ja nao existe.
func (s *Store) RecordTest(id string, healthy bool, reason string, now time.Time) (bool, error) {
	if !validID(id) {
		return false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.load()
	if err != nil {
		return false, err
	}
	for _, row := range rows {
		if row.Metadata.ID == id {
			row.Metadata.Test = &Test{CheckedAt: now, Healthy: healthy, Error: reason}
			return true, s.write(row)
		}
	}
	return false, nil
}

// RemoveExpired apaga os perfis cuja validade ja passou e devolve os seus IDs.
func (s *Store) RemoveExpired(now time.Time) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.load()
	if err != nil {
		return nil, err
	}
	removed := []string{}
	for _, row := range rows {
		if exp := row.Metadata.ExpiresAt; exp != nil && !exp.After(now) {
			if err := os.Remove(filepath.Join(s.dir, row.Metadata.ID+".json")); err != nil && !os.IsNotExist(err) {
				return removed, err
			}
			removed = append(removed, row.Metadata.ID)
		}
	}
	return removed, nil
}
func (s *Store) Delete(id string) error {
	if !validID(id) {
		return fmt.Errorf("invalid uploaded VPN profile ID")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return os.Remove(filepath.Join(s.dir, id+".json"))
}
func randomID() (string, error) {
	data := make([]byte, 16)
	_, err := rand.Read(data)
	return "upload-" + hex.EncodeToString(data), err
}

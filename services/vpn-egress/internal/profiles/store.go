// Package profiles owns private, validated user OpenVPN uploads.
package profiles

import (
	"bindnet/vpn-egress/internal/vpngate"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Metadata struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Country        string `json:"country"`
	Provider       string `json:"provider"`
	HasCredentials bool   `json:"hasCredentials"`
	// Test e o resultado do ultimo teste de ligacao (nil = nunca testado).
	Test *Test `json:"test,omitempty"`
	// ExpiresAt e o fim de validade da conta por tras do perfil (contas gratuitas
	// como a do VPN Jantit); depois disso o perfil e removido sozinho. Nil = sem fim.
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

// Test e o veredicto de um teste de ligacao real do perfil.
type Test struct {
	CheckedAt time.Time `json:"checkedAt"`
	Healthy   bool      `json:"healthy"`
	Error     string    `json:"error,omitempty"`
}
type Upload struct {
	Name     string `json:"name"`
	Country  string `json:"country"`
	Profile  string `json:"profile"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	// ExpiresAt (opcional) agenda a remocao automatica do perfil.
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}
type saved struct {
	Metadata Metadata
	Server   vpngate.Server
}
type Store struct {
	mu  sync.Mutex
	dir string
}

func New(dir string) *Store { return &Store{dir: dir} }
func validID(id string) bool {
	return len(id) == 39 && strings.HasPrefix(id, "upload-") && strings.Trim(id[7:], "0123456789abcdef") == ""
}
func (s *Store) load() ([]saved, error) {
	entries, err := os.ReadDir(s.dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(entries) > 128 {
		return nil, fmt.Errorf("too many VPN profiles")
	}
	rows := []saved{}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".json")
		if !validID(id) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.dir, entry.Name()))
		if err != nil || len(data) > 256<<10 {
			return nil, fmt.Errorf("VPN profile unavailable")
		}
		var row saved
		if json.Unmarshal(data, &row) != nil || row.Metadata.ID != id || row.Server.ID != id {
			return nil, fmt.Errorf("invalid stored VPN profile")
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Metadata.Name < rows[j].Metadata.Name })
	return rows, nil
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
func (s *Store) write(row saved) error {
	if err := os.MkdirAll(s.dir, 0700); err != nil {
		return err
	}
	data, err := json.Marshal(row)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(s.dir, ".upload-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), filepath.Join(s.dir, row.Metadata.ID+".json"))
}
func randomID() (string, error) {
	data := make([]byte, 16)
	_, err := rand.Read(data)
	return "upload-" + hex.EncodeToString(data), err
}

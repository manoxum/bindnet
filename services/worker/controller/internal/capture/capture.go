// Package capture grava pacotes (.pcap) de um dispositivo do hotspot com
// tcpdump, por um tempo curto e com limites fixos. O backend so escolhe o
// IP do dispositivo e a duracao: o filtro e montado aqui a partir do IP
// validado, nunca recebido como texto livre.
package capture

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

const (
	captureDir     = "/var/lib/bindnet-captures"
	maxSeconds     = 120
	maxPackets     = 100000
	maxKeptFiles   = 10
	snapLength     = "262144"
	statusRunning  = "running"
	statusDone     = "done"
	statusFailed   = "failed"
	defaultSeconds = 30
)

// Capture descreve uma gravacao (em curso ou terminada).
type Capture struct {
	ID        string    `json:"id"`
	Label     string    `json:"label"`
	Interface string    `json:"interface"`
	IP        string    `json:"ip"`
	Seconds   int       `json:"seconds"`
	StartedAt time.Time `json:"startedAt"`
	Status    string    `json:"status"`
	Error     string    `json:"error,omitempty"`
	SizeBytes int64     `json:"sizeBytes"`
}

// Manager guarda as capturas em memoria; os ficheiros ficam no sistema de
// ficheiros do container (perdem-se ao recriar o worker, de proposito).
type Manager struct {
	mu       sync.Mutex
	captures map[string]*Capture
}

func NewManager() *Manager {
	return &Manager{captures: map[string]*Capture{}}
}

// Start valida o pedido e lanca o tcpdump em segundo plano. So uma captura
// de cada vez.
func (m *Manager) Start(iface, ip, label string, seconds int) (*Capture, error) {
	if seconds <= 0 {
		seconds = defaultSeconds
	}
	if seconds > maxSeconds {
		return nil, fmt.Errorf("duracao maxima: %ds", maxSeconds)
	}
	if ip != "" && net.ParseIP(ip) == nil {
		return nil, fmt.Errorf("IP invalido")
	}
	if _, err := net.InterfaceByName(iface); err != nil {
		return nil, fmt.Errorf("interface %s inexistente", iface)
	}
	if err := os.MkdirAll(captureDir, 0o700); err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.captures {
		if c.Status == statusRunning {
			return nil, fmt.Errorf("ja existe uma captura em curso")
		}
	}
	m.pruneLocked()
	c := &Capture{ID: newID(), Label: label, Interface: iface, IP: ip, Seconds: seconds, StartedAt: time.Now(), Status: statusRunning}
	m.captures[c.ID] = c
	go m.run(c)
	return c, nil
}

func (m *Manager) run(c *Capture) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(c.Seconds)*time.Second)
	defer cancel()
	args := []string{"-i", c.Interface, "-s", snapLength, "-c", fmt.Sprint(maxPackets), "-U", "-w", m.path(c.ID)}
	if c.IP != "" {
		args = append(args, "host", c.IP)
	}
	output, err := exec.CommandContext(ctx, "tcpdump", args...).CombinedOutput()
	m.mu.Lock()
	defer m.mu.Unlock()
	if info, statErr := os.Stat(m.path(c.ID)); statErr == nil {
		c.SizeBytes = info.Size()
	}
	// Terminar pelo prazo (contexto) e o fim normal de uma captura.
	if err != nil && ctx.Err() == nil {
		c.Status, c.Error = statusFailed, fmt.Sprintf("%v: %s", err, lastLine(output))
		log.Printf("[worker] captura %s falhou: %s", c.ID, c.Error)
		return
	}
	c.Status = statusDone
	log.Printf("[worker] captura %s terminada (%d bytes)", c.ID, c.SizeBytes)
}

// List devolve as capturas, mais recentes primeiro.
func (m *Manager) List() []Capture {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Capture, 0, len(m.captures))
	for _, c := range m.captures {
		out = append(out, *c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartedAt.After(out[j].StartedAt) })
	return out
}

// File devolve o caminho do .pcap de uma captura terminada.
func (m *Manager) File(id string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.captures[id]
	if !ok || c.Status != statusDone {
		return "", false
	}
	return m.path(id), true
}

func (m *Manager) Delete(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.captures[id]; ok && c.Status != statusRunning {
		_ = os.Remove(m.path(id))
		delete(m.captures, id)
	}
}

// pruneLocked apaga as capturas terminadas mais antigas acima do limite.
func (m *Manager) pruneLocked() {
	if len(m.captures) < maxKeptFiles {
		return
	}
	var oldest *Capture
	for _, c := range m.captures {
		if c.Status != statusRunning && (oldest == nil || c.StartedAt.Before(oldest.StartedAt)) {
			oldest = c
		}
	}
	if oldest != nil {
		_ = os.Remove(m.path(oldest.ID))
		delete(m.captures, oldest.ID)
	}
}

func (m *Manager) path(id string) string {
	return filepath.Join(captureDir, id+".pcap")
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func lastLine(output []byte) string {
	text := string(output)
	if len(text) > 300 {
		text = text[len(text)-300:]
	}
	return text
}

package files

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Relay: o ficheiro nunca e copiado para o Bindnet. Fica no dispositivo de
// quem partilha (a aba do painel guarda o File) e, quando alguem abre o link,
// o backend pede os bytes a essa aba e passa-os em fluxo (pipe) para quem
// descarrega, bloco a bloco, com contrapressao: a aba so envia o bloco
// seguinte depois de o anterior ter sido escrito no cliente.

const (
	relayMaxEntries   = 5000
	relayMaxShares    = 200
	relayMaxChunk     = 4 << 20
	relayChunkTimeout = 30 * time.Second
	// Os links ficam validos enquanto o dono nao os retirar; sem o painel aberto
	// esperam (503) e retomam quando um browser do dono volta a reclama-los.
	relayOfflineGrace = 7 * 24 * time.Hour
)

var (
	errRelayOffline = errors.New("o dispositivo que partilha este ficheiro esta offline")
	errRelayTimeout = errors.New("o dispositivo que partilha nao respondeu a tempo")
	// errRelayClaimed: a partilha esta ativa noutra aba (esta tem de esperar).
	errRelayClaimed = errors.New("esta partilha esta ativa noutra aba")
	// errRelayGone: a partilha foi retirada de proposito; nao se restaura.
	errRelayGone = errors.New("esta partilha foi retirada")
)

type relayEntry struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

// RelayShare e uma partilha ativa (um ficheiro ou uma pasta) mantida em memoria.
type RelayShare struct {
	ID        string `json:"id"`
	Token     string `json:"token"`
	Name      string `json:"name"`
	Kind      string `json:"kind"` // file | folder
	SizeBytes int64  `json:"sizeBytes"`
	Items     int    `json:"items"`
	ClientID  string `json:"clientId"`
	Downloads int    `json:"downloads"`
	Active    int    `json:"active"`
	Online    bool   `json:"online"`
	// PublicLink: tambem disponivel pelo link do gateway da malha (Pangolin);
	// PublicURL so existe com o gateway configurado.
	PublicLink bool         `json:"publicLink"`
	PublicURL  string       `json:"publicUrl,omitempty"`
	CreatedAt  time.Time    `json:"createdAt"`
	Entries    []relayEntry `json:"-"`
}

// relayEvent e o pedido que o backend envia (SSE) a aba dona do ficheiro.
type relayEvent struct {
	Type     string `json:"type"` // pull
	Transfer string `json:"transfer"`
	Share    string `json:"share"`
	Entry    int    `json:"entry"`
	Start    int64  `json:"start"`
	End      int64  `json:"end"`
}

type relayClient struct {
	id       string
	ch       chan relayEvent
	gen      int
	lastSeen time.Time
}

type relayChunk struct {
	data []byte
	ack  chan error
}

type relayTransfer struct {
	id        string
	shareID   string
	total     int64
	mu        sync.Mutex
	next      int64
	in        chan relayChunk
	cancelled chan struct{}
	once      sync.Once
}

func (t *relayTransfer) cancel() { t.once.Do(func() { close(t.cancelled) }) }

// Hub guarda partilhas, abas ligadas e transferencias em curso.
type Hub struct {
	mu        sync.Mutex
	shares    map[string]*RelayShare
	tokens    map[string]string
	clients   map[string]*relayClient
	transfers map[string]*relayTransfer
	removed   map[string]time.Time
}

func newHub() *Hub {
	h := &Hub{
		shares:    map[string]*RelayShare{},
		tokens:    map[string]string{},
		clients:   map[string]*relayClient{},
		transfers: map[string]*relayTransfer{},
		removed:   map[string]time.Time{},
	}
	go func() {
		for range time.Tick(30 * time.Second) {
			h.reap(time.Now())
		}
	}()
	return h
}

// Attach liga (ou religa) a aba `clientID`; devolve o canal de eventos e a
// geracao, que Detach usa para ignorar ligacoes antigas ja substituidas.
func (h *Hub) Attach(clientID string) (<-chan relayEvent, int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.clients[clientID]
	if c == nil {
		c = &relayClient{id: clientID}
		h.clients[clientID] = c
	}
	if c.ch != nil {
		close(c.ch)
	}
	c.gen++
	c.ch = make(chan relayEvent, 32)
	c.lastSeen = time.Now()
	return c.ch, c.gen
}

func (h *Hub) Detach(clientID string, gen int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c := h.clients[clientID]; c != nil && c.gen == gen && c.ch != nil {
		close(c.ch)
		c.ch = nil
		c.lastSeen = time.Now()
	}
}

// reap remove as partilhas das abas offline ha demasiado tempo.
func (h *Hub) reap(now time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, c := range h.clients {
		if c.ch == nil && now.Sub(c.lastSeen) > relayOfflineGrace {
			for sid, s := range h.shares {
				if s.ClientID == id {
					h.removeLocked(sid)
				}
			}
			delete(h.clients, id)
		}
	}
}

func (h *Hub) removeLocked(shareID string) {
	if s := h.shares[shareID]; s != nil {
		delete(h.tokens, s.Token)
		delete(h.shares, shareID)
		for _, t := range h.transfers {
			if t.shareID == shareID {
				t.cancel()
			}
		}
	}
}

// cleanRelPath normaliza um caminho relativo dentro de uma pasta partilhada.
func cleanRelPath(p string) (string, bool) {
	p = strings.ReplaceAll(strings.TrimSpace(p), "\\", "/")
	if p == "" || strings.HasPrefix(p, "/") || len(p) > 400 {
		return "", false
	}
	for _, r := range p {
		if r < 32 || r == 127 {
			return "", false
		}
	}
	clean := path.Clean(p)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", false
	}
	return clean, true
}

// Register cria uma partilha para a aba `clientID`.
func (h *Hub) Register(clientID, name, kind string, entries []relayEntry) (*RelayShare, error) {
	return h.RegisterRestore(clientID, "", "", name, kind, entries)
}

var (
	shareIDPattern    = regexp.MustCompile(`^[0-9a-f]{16}$`)
	shareTokenPattern = regexp.MustCompile(`^[0-9a-f]{48}$`)
)

// RegisterRestore cria a partilha ou, com restoreID e restoreToken, retoma uma
// que o browser guardou: o mesmo id e link voltam a funcionar depois de
// recarregar a pagina ou de reiniciar o backend. Se a partilha ainda existe e
// outra aba esta ligada a servi-la, devolve errRelayClaimed.
func (h *Hub) RegisterRestore(clientID, restoreID, restoreToken, name, kind string, entries []relayEntry) (*RelayShare, error) {
	if len(clientID) < 8 || len(clientID) > 64 {
		return nil, errors.New("identificador da aba invalido")
	}
	if kind != "file" && kind != "folder" {
		return nil, errors.New("tipo de partilha invalido")
	}
	name = cleanName(name)
	if name == "" {
		return nil, errors.New("nome obrigatorio")
	}
	if len(entries) == 0 || len(entries) > relayMaxEntries || (kind == "file" && len(entries) != 1) {
		return nil, fmt.Errorf("numero de ficheiros invalido (1 a %d)", relayMaxEntries)
	}
	var total int64
	clean := make([]relayEntry, 0, len(entries))
	seen := map[string]bool{}
	for _, e := range entries {
		p := cleanName(e.Path)
		if kind == "folder" {
			var ok bool
			if p, ok = cleanRelPath(e.Path); !ok {
				return nil, fmt.Errorf("caminho invalido: %q", e.Path)
			}
		}
		if p == "" || e.Size < 0 || seen[p] {
			return nil, fmt.Errorf("ficheiro invalido: %q", e.Path)
		}
		seen[p] = true
		total += e.Size
		clean = append(clean, relayEntry{Path: p, Size: e.Size})
	}
	restoring := restoreID != "" || restoreToken != ""
	if restoring && (!shareIDPattern.MatchString(restoreID) || !shareTokenPattern.MatchString(restoreToken)) {
		return nil, errors.New("identificador de partilha invalido")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if restoring {
		if _, gone := h.removed[restoreID]; gone {
			return nil, errRelayGone
		}
		if existing := h.shares[restoreID]; existing != nil {
			if existing.Token != restoreToken {
				return nil, errors.New("o link desta partilha nao corresponde")
			}
			if c := h.clients[existing.ClientID]; existing.ClientID != clientID && c != nil && c.ch != nil {
				return nil, errRelayClaimed
			}
			existing.ClientID = clientID
			if h.clients[clientID] == nil {
				h.clients[clientID] = &relayClient{id: clientID, lastSeen: time.Now()}
			}
			cp := h.snapshotLocked(existing)
			return &cp, nil
		}
		if _, used := h.tokens[restoreToken]; used {
			return nil, errors.New("o link desta partilha ja esta em uso")
		}
	}
	count := 0
	for _, s := range h.shares {
		if s.ClientID == clientID {
			count++
		}
	}
	if count >= relayMaxShares {
		return nil, fmt.Errorf("limite de %d partilhas ativas por aba", relayMaxShares)
	}
	c := h.clients[clientID]
	if c == nil {
		c = &relayClient{id: clientID, lastSeen: time.Now()}
		h.clients[clientID] = c
	}
	id, token := newToken()[:16], newToken()
	if restoring {
		id, token = restoreID, restoreToken
	}
	s := &RelayShare{ID: id, Token: token, Name: name, Kind: kind, SizeBytes: total, Items: len(clean), ClientID: clientID, CreatedAt: time.Now(), Entries: clean}
	h.shares[s.ID] = s
	h.tokens[s.Token] = s.ID
	return s, nil
}

func (h *Hub) Remove(shareID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	_, ok := h.shares[shareID]
	h.removeLocked(shareID)
	// Lapide: um browser com a partilha guardada nao a ressuscita depois de o
	// operador a retirar.
	h.removed[shareID] = time.Now()
	for id, at := range h.removed {
		if time.Since(at) > 30*24*time.Hour {
			delete(h.removed, id)
		}
	}
	return ok
}

func (h *Hub) snapshotLocked(s *RelayShare) RelayShare {
	cp := *s
	if c := h.clients[s.ClientID]; c != nil && c.ch != nil {
		cp.Online = true
	}
	for _, t := range h.transfers {
		if t.shareID == s.ID {
			cp.Active++
		}
	}
	return cp
}

// List devolve as partilhas, a mais recente primeiro.
func (h *Hub) List() []RelayShare {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]RelayShare, 0, len(h.shares))
	for _, s := range h.shares {
		out = append(out, h.snapshotLocked(s))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out
}

func (h *Hub) ByToken(token string) (RelayShare, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.shares[h.tokens[token]]
	if s == nil {
		return RelayShare{}, false
	}
	return h.snapshotLocked(s), true
}

func (h *Hub) Online(shareID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.shares[shareID]
	if s == nil {
		return false
	}
	c := h.clients[s.ClientID]
	return c != nil && c.ch != nil
}

// SetPublic liga ou desliga a disponibilizacao pelo link do gateway.
func (h *Hub) SetPublic(shareID string, enabled bool) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.shares[shareID]
	if s == nil {
		return false
	}
	s.PublicLink = enabled
	return true
}

func (h *Hub) countDownload(shareID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s := h.shares[shareID]; s != nil {
		s.Downloads++
	}
}

// pull pede a aba dona o intervalo [start,end) da entrada `entry`.
func (h *Hub) pull(shareID string, entry int, start, end int64) (*relayTransfer, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.shares[shareID]
	if s == nil || entry < 0 || entry >= len(s.Entries) {
		return nil, errors.New("partilha inexistente")
	}
	c := h.clients[s.ClientID]
	if c == nil || c.ch == nil {
		return nil, errRelayOffline
	}
	t := &relayTransfer{id: newToken()[:24], shareID: shareID, total: end - start, next: start, in: make(chan relayChunk), cancelled: make(chan struct{})}
	select {
	case c.ch <- relayEvent{Type: "pull", Transfer: t.id, Share: shareID, Entry: entry, Start: start, End: end}:
	default:
		return nil, errRelayOffline
	}
	h.transfers[t.id] = t
	return t, nil
}

func (h *Hub) finish(t *relayTransfer) {
	t.cancel()
	h.mu.Lock()
	delete(h.transfers, t.id)
	h.mu.Unlock()
}

func (h *Hub) transfer(id string) *relayTransfer {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.transfers[id]
}

// stream copia os blocos enviados pela aba para `w`. begin e chamado uma so
// vez, depois do primeiro bloco (ou logo se nao ha bytes), para o chamador
// poder ainda responder com um erro HTTP se a aba nunca responder.
func (h *Hub) stream(ctx context.Context, t *relayTransfer, w io.Writer, begin func()) (int64, error) {
	var written int64
	started := false
	start := func() {
		if !started {
			started = true
			if begin != nil {
				begin()
			}
		}
	}
	if t.total == 0 {
		start()
		return 0, nil
	}
	for written < t.total {
		timer := time.NewTimer(relayChunkTimeout)
		select {
		case c := <-t.in:
			timer.Stop()
			start()
			n, err := w.Write(c.data)
			written += int64(n)
			c.ack <- err
			if err != nil {
				return written, err
			}
		case <-ctx.Done():
			timer.Stop()
			return written, ctx.Err()
		case <-t.cancelled:
			timer.Stop()
			return written, errRelayOffline
		case <-timer.C:
			return written, errRelayTimeout
		}
	}
	return written, nil
}

// push entrega um bloco vindo da aba dona e espera que seja escrito no cliente.
func (h *Hub) push(ctx context.Context, t *relayTransfer, offset int64, data []byte) error {
	t.mu.Lock()
	if offset != t.next {
		t.mu.Unlock()
		return fmt.Errorf("offset inesperado")
	}
	t.next += int64(len(data))
	t.mu.Unlock()
	c := relayChunk{data: data, ack: make(chan error, 1)}
	select {
	case t.in <- c:
	case <-t.cancelled:
		return errRelayOffline
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case err := <-c.ack:
		return err
	case <-t.cancelled:
		return errRelayOffline
	case <-ctx.Done():
		return ctx.Err()
	}
}

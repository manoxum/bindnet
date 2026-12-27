package hub

import (
	"errors"
	"fmt"
	"regexp"
	"time"

	"bindnet/backend/internal/files/naming"
)

// Register cria uma partilha para a aba `clientID`.
func (h *Hub) Register(clientID, name, kind string, entries []Entry) (*Share, error) {
	return h.RegisterRestore(clientID, "", "", name, kind, entries)
}

var (
	shareIDPattern    = regexp.MustCompile(`^[0-9a-f]{16}$`)
	shareTokenPattern = regexp.MustCompile(`^[0-9a-f]{48}$`)
)

// RegisterRestore cria a partilha ou, com restoreID e restoreToken, retoma uma
// que o browser guardou: o mesmo id e link voltam a funcionar depois de
// recarregar a pagina ou de reiniciar o backend. Se a partilha ainda existe e
// outra aba esta ligada a servi-la, devolve ErrClaimed.
func (h *Hub) RegisterRestore(clientID, restoreID, restoreToken, name, kind string, entries []Entry) (*Share, error) {
	if len(clientID) < 8 || len(clientID) > 64 {
		return nil, errors.New("identificador da aba invalido")
	}
	if kind != "file" && kind != "folder" {
		return nil, errors.New("tipo de partilha invalido")
	}
	name = naming.CleanName(name)
	if name == "" {
		return nil, errors.New("nome obrigatorio")
	}
	if len(entries) == 0 || len(entries) > relayMaxEntries || (kind == "file" && len(entries) != 1) {
		return nil, fmt.Errorf("numero de ficheiros invalido (1 a %d)", relayMaxEntries)
	}
	var total int64
	clean := make([]Entry, 0, len(entries))
	seen := map[string]bool{}
	for _, e := range entries {
		p := naming.CleanName(e.Path)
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
		clean = append(clean, Entry{Path: p, Size: e.Size})
	}
	restoring := restoreID != "" || restoreToken != ""
	if restoring && (!shareIDPattern.MatchString(restoreID) || !shareTokenPattern.MatchString(restoreToken)) {
		return nil, errors.New("identificador de partilha invalido")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if restoring {
		if _, gone := h.removed[restoreID]; gone {
			return nil, ErrGone
		}
		if existing := h.shares[restoreID]; existing != nil {
			if existing.Token != restoreToken {
				return nil, errors.New("o link desta partilha nao corresponde")
			}
			if c := h.clients[existing.ClientID]; existing.ClientID != clientID && c != nil && c.ch != nil {
				return nil, ErrClaimed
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
	id, token := naming.NewToken()[:16], naming.NewToken()
	if restoring {
		id, token = restoreID, restoreToken
	}
	s := &Share{ID: id, Token: token, Name: name, Kind: kind, SizeBytes: total, Items: len(clean), ClientID: clientID, CreatedAt: time.Now(), Entries: clean}
	h.shares[s.ID] = s
	h.tokens[s.Token] = s.ID
	return s, nil
}

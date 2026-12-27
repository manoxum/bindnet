package remote

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"runtime"
	"time"

	"bindnet/desktop/internal/bindnet"
)

func missing(err error) bool {
	var failure *bindnet.Error
	return errors.As(err, &failure) && failure.Status == http.StatusNotFound
}

func parse(raw []json.RawMessage) []node {
	nodes := []node{}
	for _, item := range raw {
		var read struct {
			ID        string     `json:"id"`
			Name      string     `json:"name"`
			ExpiresAt *time.Time `json:"expiresAt"`
		}
		if json.Unmarshal(item, &read) != nil || read.ID == "" {
			continue
		}
		found := node{id: read.ID, name: read.Name, raw: item}
		if read.ExpiresAt != nil {
			found.expires = *read.ExpiresAt
		}
		nodes = append(nodes, found)
	}
	return nodes
}

func (a *Agent) setNodes(nodes []node) {
	a.mu.Lock()
	a.nodes = nodes
	a.mu.Unlock()
	a.wake()
}

func (a *Agent) setScreens(screens json.RawMessage) {
	a.mu.Lock()
	a.screens = screens
	a.mu.Unlock()
}

func (a *Agent) wake() {
	select {
	case a.poke <- struct{}{}:
	default:
	}
}

// config é a linha para o agente, só com o que ainda está na validade.
func (a *Agent) config(now time.Time) ([]byte, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	valid := []json.RawMessage{}
	for _, node := range a.nodes {
		if node.expires.IsZero() || now.Before(node.expires) {
			valid = append(valid, node.raw)
		}
	}
	host, _ := os.Hostname()
	line, _ := json.Marshal(map[string]any{"config": map[string]any{"name": host, "dir": a.Dir, "nodes": valid, "screens": a.screens}})
	return line, len(valid) > 0
}

// takeStatus devolve o último estado e se ainda não foi contado. Sem processo, diz só que o programa está
// aberto.
func (a *Agent) takeStatus() (json.RawMessage, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.status != nil {
		status := a.status
		a.status = nil
		if a.process != nil {
			a.process.last = status
		}
		return status, true
	}
	if a.process != nil && a.process.last != nil {
		return a.process.last, false
	}
	host, _ := os.Hostname()
	status, _ := json.Marshal(map[string]any{"host": host, "os": runtime.GOOS, "problem": a.problem, "adbDevices": []string{}, "nodes": map[string]any{}})
	return status, false
}

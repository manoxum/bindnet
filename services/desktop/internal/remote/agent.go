// Package remote lança o agente de controle remoto (services/remote), dá-lhe os acordos que o Bindnet
// diz valerem agora e leva ao painel o que ele vê. O agente nunca recebe a sessão nem a chave do
// emparelhamento.
package remote

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"slices"
	"sync"
	"time"

	"bindnet/desktop/internal/bindnet"
)

const (
	retry = 3 * time.Second
	// outdated: este Bindnet ainda não tem controle remoto.
	outdated   = time.Minute
	reportEach = 10 * time.Second
)

// node é um acordo válido; o resto segue como veio para o agente.
type node struct {
	id, name string
	expires  time.Time
	raw      json.RawMessage
}

// Agent mantém o processo do agente enquanto houver acordos.
type Agent struct {
	Client  *bindnet.Client
	Dir     string
	Changed func() // mudou a caixa de entrada

	mu      sync.Mutex
	nodes   []node
	process *process
	problem string
	status  json.RawMessage
	sends   map[string]chan progress
	next    int
	poke    chan struct{}
}

func New(client *bindnet.Client, dir string, changed func()) *Agent {
	return &Agent{Client: client, Dir: dir, Changed: changed, sends: map[string]chan progress{}, poke: make(chan struct{}, 1)}
}

// Run acompanha os acordos até ctx acabar. Sem ligação ao Bindnet valem os últimos, até à sua validade.
func (a *Agent) Run(ctx context.Context) {
	go a.supervise(ctx)
	tag := ""
	for ctx.Err() == nil {
		var answer struct {
			Tag   string            `json:"tag"`
			Nodes []json.RawMessage `json:"nodes"`
		}
		wait, asked := time.Duration(0), time.Now()
		_, token := a.Client.Session()
		var err error
		if token != "" {
			err = a.Client.Call(ctx, http.MethodGet, "/remote-control/agent?tag="+url.QueryEscape(tag), nil, &answer)
		}
		switch {
		case token == "" || bindnet.Unauthorized(err):
			tag, wait = "", retry
			a.setNodes(nil)
		case missing(err):
			tag, wait = "", outdated
			a.setNodes(nil)
		case err != nil:
			// Pede tudo de novo quando voltar: o servidor pode ter mudado entretanto.
			tag, wait = "", retry
		default:
			// O servidor é que espera por mudanças; se responder logo com o mesmo, não se insiste.
			if answer.Tag == tag && time.Since(asked) < time.Second {
				wait = retry
			}
			tag = answer.Tag
			a.setNodes(parse(answer.Nodes))
		}
		select {
		case <-ctx.Done():
		case <-time.After(wait):
		}
	}
}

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

func (a *Agent) wake() {
	select {
	case a.poke <- struct{}{}:
	default:
	}
}

// supervise lança, configura e fecha o processo, e conta o estado ao painel.
func (a *Agent) supervise(ctx context.Context) {
	defer a.stop()
	second := time.NewTicker(time.Second)
	defer second.Stop()
	var sent []byte
	var started, reported time.Time
	for {
		config, any := a.config(time.Now())
		current := a.running()
		switch {
		case !any && current != nil:
			a.stop()
		case any && current == nil && time.Since(started) > retry:
			started, sent = time.Now(), nil
			a.start()
			current = a.running()
		}
		if any && current != nil && string(sent) != string(config) {
			sent = config
			current.write(config)
		}
		if status, changed := a.takeStatus(); changed || time.Since(reported) > reportEach {
			if _, token := a.Client.Session(); token != "" {
				reported = time.Now()
				_ = a.Client.Call(ctx, http.MethodPut, "/remote-control/agent/status", status, nil)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-a.poke:
		case <-second.C:
		}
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
	line, _ := json.Marshal(map[string]any{"config": map[string]any{"name": host, "dir": a.Dir, "nodes": valid}})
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

func (a *Agent) running() *process {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.process
}

func (a *Agent) name(id string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if at := slices.IndexFunc(a.nodes, func(n node) bool { return n.id == id }); at >= 0 {
		return a.nodes[at].name
	}
	return ""
}

func (a *Agent) start() {
	// Trancado desde já: se terminar logo, ended só corre depois de este processo ficar guardado.
	a.mu.Lock()
	defer a.mu.Unlock()
	started, err := launch(a.Dir, a.handle, a.ended)
	a.process, a.problem = started, ""
	if err != nil {
		log.Printf("controle remoto indisponível: %v", err)
		a.process, a.problem = nil, "O controle remoto não arrancou neste computador: "+err.Error()
	}
}

func (a *Agent) stop() {
	if current := a.running(); current != nil {
		current.close()
		a.ended(current)
	}
}

// ended esquece o processo; os envios em curso seguem pelo caminho do Bindnet.
func (a *Agent) ended(which *process) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.process != which {
		return
	}
	a.process, a.status = nil, nil
	for id, waiting := range a.sends {
		close(waiting)
		delete(a.sends, id)
	}
	a.wake()
}

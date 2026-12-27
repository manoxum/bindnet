// Package watch pergunta ao Bindnet o que há de novo.
package watch

import (
	"context"
	"errors"
	"log"
	"reflect"
	"sync"
	"time"

	"bindnet/desktop/internal/bindnet"
	"bindnet/desktop/internal/stack"
)

const (
	interval = 5 * time.Second
	// Os dispositivos incluem os de outros nós: a resposta pode demorar segundos.
	slowInterval = 30 * time.Second

	Loading = "loading"
	Login   = "login"
	Offline = "offline"
	Ready   = "ready"
)

type Snapshot struct {
	Status   string            `json:"status"`
	Error    string            `json:"error,omitempty"`
	Requests []bindnet.Request `json:"requests"`
	Inbox    []bindnet.File    `json:"inbox"`
	Files    []bindnet.File    `json:"files"`
	Peers    []bindnet.Peer    `json:"peers"`
	Stack    stack.State       `json:"stack"`
	// Control são os acordos de controle remoto e o estado dos canais.
	Control bindnet.RemoteControl `json:"control"`
	// Display são as sessões de ecrã externo, na mesma forma.
	Display bindnet.RemoteControl `json:"display"`
	Busy    string                `json:"busy,omitempty"` // ação do serviço em curso
}

// Waiting é o que espera uma decisão.
func (s Snapshot) Waiting() int { return len(s.Requests) + len(s.Inbox) }

type Watcher struct {
	Client  *bindnet.Client
	Stack   stack.Stack
	Changed func(Snapshot)
	// Direct são os ficheiros que chegaram sem passar pelo Bindnet.
	Direct func() []bindnet.File

	mu      sync.Mutex
	current Snapshot
	poke    chan struct{}
	peersAt time.Time
}

func New(client *bindnet.Client, local stack.Stack, changed func(Snapshot)) *Watcher {
	return &Watcher{Client: client, Stack: local, Changed: changed, poke: make(chan struct{}, 1), current: Snapshot{Status: Loading,
		Requests: []bindnet.Request{}, Inbox: []bindnet.File{}, Files: []bindnet.File{}, Peers: []bindnet.Peer{}, Control: bindnet.RemoteControl{Nodes: []bindnet.ControlNode{}}, Display: bindnet.RemoteControl{Nodes: []bindnet.ControlNode{}}, Stack: stack.State{State: stack.Absent, Services: []stack.Service{}}}}
}

func (w *Watcher) Snapshot() Snapshot {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.current
}

// Refresh pede uma leitura já; peers obriga a reler os dispositivos.
func (w *Watcher) Refresh(peers bool) {
	if peers {
		w.mu.Lock()
		w.peersAt = time.Time{}
		w.mu.Unlock()
	}
	select {
	case w.poke <- struct{}{}:
	default:
	}
}

func (w *Watcher) Run(ctx context.Context) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		w.read(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-w.poke:
		}
	}
}

func (w *Watcher) read(ctx context.Context) {
	local := make(chan stack.State, 1)
	go func() { local <- w.Stack.Read(ctx) }()
	server, token := w.Client.Session()
	next, err := w.load(ctx, token)
	if err != nil {
		var failure *bindnet.Error
		if !errors.As(err, &failure) {
			log.Printf("leitura falhou: %v", err)
			err = errors.New("O Bindnet deu uma resposta inesperada.")
		}
		next = w.Snapshot()
		next.Status, next.Error = Offline, err.Error()
		if bindnet.Unauthorized(err) {
			w.Client.Drop(token)
			next.Status = Login
		}
	}
	state := <-local
	if nowServer, nowToken := w.Client.Session(); err == nil && (nowServer != server || nowToken != token) {
		w.Refresh(true) // a sessão mudou a meio: o que se leu era da anterior
		return
	}
	w.update(func(current *Snapshot) {
		next.Stack, next.Busy = state, current.Busy
		*current = next
	})
}

func (w *Watcher) load(ctx context.Context, token string) (Snapshot, error) {
	next := w.Snapshot()
	next.Status, next.Error = Login, ""
	if token == "" {
		next.Requests, next.Inbox, next.Files, next.Peers = []bindnet.Request{}, []bindnet.File{}, []bindnet.File{}, []bindnet.Peer{}
		next.Control = bindnet.RemoteControl{Nodes: []bindnet.ControlNode{}}
		next.Display = bindnet.RemoteControl{Nodes: []bindnet.ControlNode{}}
		return next, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	next.Status = Ready
	var err error
	if next.Requests, err = w.Client.Requests(ctx); err != nil {
		return next, err
	}
	if next.Inbox, err = w.Client.Inbox(ctx); err != nil {
		return next, err
	}
	if next.Control, err = w.Client.RemoteControl(ctx); err != nil {
		return next, err
	}
	if next.Display, err = w.Client.ExternalDisplay(ctx); err != nil {
		return next, err
	}
	if w.Direct != nil {
		next.Inbox = append(next.Inbox, w.Direct()...)
	}
	if next.Files, err = w.Client.Stored(ctx); err != nil {
		return next, err
	}
	w.mu.Lock()
	due := time.Since(w.peersAt) > slowInterval
	w.mu.Unlock()
	if due {
		if next.Peers, err = w.Client.Peers(ctx); err != nil {
			return next, err
		}
		w.mu.Lock()
		w.peersAt = time.Now()
		w.mu.Unlock()
	}
	return next, nil
}

// Control inicia, para ou reinicia o Bindnet deste computador.
func (w *Watcher) Control(ctx context.Context, action string) error {
	started := false
	w.update(func(current *Snapshot) {
		if current.Busy == "" {
			current.Busy, started = action, true
		}
	})
	if !started {
		return errors.New("Já há uma ação em curso. Aguarde que termine.")
	}
	err := w.Stack.Control(ctx, action)
	state := w.Stack.Read(ctx)
	w.update(func(current *Snapshot) { current.Busy, current.Stack = "", state })
	w.Refresh(true)
	return err
}

func (w *Watcher) update(change func(*Snapshot)) {
	w.mu.Lock()
	before := w.current
	change(&w.current)
	after := w.current
	w.mu.Unlock()
	if !reflect.DeepEqual(before, after) {
		w.Changed(after)
	}
}

package remote

import (
	"context"
	"log"
	"net/http"
	"slices"
	"time"
)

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

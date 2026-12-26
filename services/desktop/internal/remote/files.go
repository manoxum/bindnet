package remote

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"bindnet/desktop/internal/bindnet"
)

// ErrOffline: não há ligação direta; o ficheiro pode seguir pelo Bindnet.
var ErrOffline = errors.New("sem ligação direta ao outro computador")

type progress struct {
	sent    int64
	done    bool
	offline bool
	problem string
}

// Extend pede a um nó ligado que se torne um monitor extra deste computador.
func (a *Agent) Extend(node string) error {
	// Um acordo acabado de criar demora um instante a chegar e a arrancar o agente.
	current := a.running()
	for deadline := time.Now().Add(10 * time.Second); (current == nil || a.name(node) == "") && time.Now().Before(deadline); current = a.running() {
		time.Sleep(100 * time.Millisecond)
	}
	if current == nil || a.name(node) == "" {
		return &bindnet.Error{Message: "O controle remoto ainda não está pronto neste computador. Tente outra vez."}
	}
	line, _ := json.Marshal(map[string]any{"extend": map[string]string{"node": node}})
	current.write(line)
	return nil
}

// Send envia um ficheiro diretamente ao outro computador, sem disputar o canal do controle.
func (a *Agent) Send(ctx context.Context, peer, path, name string, moved func(int64)) error {
	a.mu.Lock()
	current := a.process
	if current == nil {
		a.mu.Unlock()
		return ErrOffline
	}
	a.next++
	id, news := strconv.Itoa(a.next), make(chan progress, 64)
	a.sends[id] = news
	a.mu.Unlock()
	line, _ := json.Marshal(map[string]any{"send": map[string]string{"id": id, "node": peer, "path": path, "name": name}})
	current.write(line)
	for {
		select {
		case <-ctx.Done():
			line, _ := json.Marshal(map[string]any{"cancel": map[string]string{"id": id}})
			current.write(line)
			a.mu.Lock()
			delete(a.sends, id)
			a.mu.Unlock()
			return ctx.Err()
		case now, open := <-news:
			switch {
			case !open || now.offline:
				return ErrOffline
			case now.done && now.problem != "":
				return &bindnet.Error{Message: "O envio falhou: " + now.problem + "."}
			case now.done:
				return nil
			}
			moved(now.sent)
		}
	}
}

func (a *Agent) handle(e event) {
	switch {
	case e.Status != nil:
		a.mu.Lock()
		a.status = e.Status
		a.mu.Unlock()
		a.wake()
	case e.Transfer != nil:
		t := e.Transfer
		a.mu.Lock()
		defer a.mu.Unlock()
		news, found := a.sends[t.ID]
		if !found {
			return
		}
		now := progress{t.Sent, t.Done, t.Offline, t.Error}
		if t.Done {
			delete(a.sends, t.ID)
			news <- now
			return
		}
		// O progresso é só informativo; o fim não se pode perder, e tem sempre lugar.
		if len(news) < cap(news)-1 {
			news <- now
		}
	case e.Received != nil:
		a.keep(received{Path: e.Received.Path, Name: e.Received.Name, Size: e.Received.Size, Peer: a.name(e.Received.Node)})
	}
}

// received é um ficheiro que chegou direto e espera a decisão da pessoa.
type received struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	Peer string `json:"peer"`
}

// localPrefix distingue estes dos que esperam no Bindnet.
const localPrefix = "local:"

func Local(id string) bool { return strings.HasPrefix(id, localPrefix) }

func (r received) id() string { return localPrefix + filepath.Base(r.Path) }

func (a *Agent) index() string { return filepath.Join(a.Dir, "remote-inbox.json") }

func (a *Agent) load() []received {
	list := []received{}
	if data, err := os.ReadFile(a.index()); err == nil {
		_ = json.Unmarshal(data, &list)
	}
	return slices.DeleteFunc(list, func(r received) bool { _, err := os.Stat(r.Path); return err != nil })
}

func (a *Agent) save(list []received) {
	if data, err := json.Marshal(list); err == nil {
		_ = os.WriteFile(a.index(), data, 0o600)
	}
}

func (a *Agent) keep(file received) {
	a.mu.Lock()
	a.save(append(a.load(), file))
	a.mu.Unlock()
	a.Changed()
}

// Inbox são os ficheiros recebidos diretamente que ainda esperam aceitação.
func (a *Agent) Inbox() []bindnet.File {
	a.mu.Lock()
	defer a.mu.Unlock()
	files := []bindnet.File{}
	for _, file := range a.load() {
		files = append(files, bindnet.File{ID: file.id(), Name: file.Name, SizeBytes: file.Size, PeerName: file.Peer, State: "pending"})
	}
	return files
}

// Take tira um ficheiro da espera e devolve onde está; quem chama fica com ele.
func (a *Agent) Take(id string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	list := a.load()
	at := slices.IndexFunc(list, func(r received) bool { return r.id() == id })
	if at < 0 {
		return "", &bindnet.Error{Message: "Esse ficheiro já não está à espera."}
	}
	path := list[at].Path
	a.save(slices.Delete(list, at, at+1))
	return path, nil
}

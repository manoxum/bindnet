// Package transfers é a fila de envios e descargas: um de cada vez em cada sentido.
package transfers

import (
	"context"
	"errors"
	"io"
	"log"
	"net/url"
	"os"
	"sync"

	"bindnet/desktop/internal/bindnet"
	"bindnet/desktop/internal/remote"
)

const (
	Queued    = "queued"
	Running   = "running"
	Done      = "done"
	Failed    = "failed"
	Cancelled = "cancelled"
)

type Item struct {
	ID      int    `json:"id"`
	Sending bool   `json:"sending"`
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	Moved   int64  `json:"moved"`
	Peer    string `json:"peer"`
	State   string `json:"state"`
	Error   string `json:"error,omitempty"`
	Link    string `json:"link,omitempty"`
	Path    string `json:"path,omitempty"`

	run    func(context.Context, *Item) error
	source string // cópia temporária do que se envia
	fileID string // id no Bindnet, já aceite ou copiado: repetir não volta a pedi-lo
	ctx    context.Context
	cancel context.CancelFunc
}

// Direct envia sem passar pelo Bindnet quando os dois computadores estão ligados pelo controle remoto.
type Direct interface {
	Send(ctx context.Context, peer, path, name string, moved func(int64)) error
}

type Queue struct {
	Direct  Direct
	client  *bindnet.Client
	folder  string
	changed func()
	mu      sync.Mutex
	items   []*Item
	next    int
	turn    map[bool]*sync.Mutex
}

func New(client *bindnet.Client, folder string, changed func()) *Queue {
	return &Queue{client: client, folder: folder, changed: changed, turn: map[bool]*sync.Mutex{true: {}, false: {}}}
}

func (q *Queue) Folder() string { return q.folder }

// Items devolve cópias, do mais recente para o mais antigo.
func (q *Queue) Items() []Item {
	q.mu.Lock()
	defer q.mu.Unlock()
	items := make([]Item, 0, len(q.items))
	for i := len(q.items) - 1; i >= 0; i-- {
		items = append(items, *q.items[i])
	}
	return items
}

// Send envia source, que passa a pertencer à fila. Sem peer cria um link.
func (q *Queue) Send(source, name string, size int64, peer bindnet.Peer) {
	label, path := peer.Name, "/files/peers/"+url.PathEscape(peer.ID)+"/upload"
	if peer.ID == "" {
		label, path = "", "/files"
	}
	q.add(&Item{Sending: true, Name: name, Size: size, Peer: label, source: source, run: func(ctx context.Context, item *Item) error {
		if q.Direct != nil && peer.ID != "" && !peer.Mobile {
			err := q.Direct.Send(ctx, peer.ID, source, name, func(sent int64) { q.set(item, func() { item.Moved = sent }) })
			if !errors.Is(err, remote.ErrOffline) {
				return err
			}
			q.set(item, func() { item.Moved = 0 })
		}
		file, err := os.Open(source)
		if err != nil {
			return err
		}
		defer file.Close()
		var stored bindnet.File
		if err := q.client.Upload(ctx, path, name, &meter{q, item, file, nil}, size, &stored); err != nil {
			return err
		}
		if peer.ID == "" {
			server, _ := q.client.Session()
			q.set(item, func() { item.Link = shareLink(server, stored.ShareToken) })
		}
		return nil
	}})
}

// Keep guarda na pasta um ficheiro que já está nesta máquina; take entrega-o.
func (q *Queue) Keep(name string, size int64, peer string, take func() (string, error)) {
	q.add(&Item{Name: name, Size: size, Peer: peer, run: func(ctx context.Context, item *Item) error {
		// Repetir depois de uma falha continua com o mesmo ficheiro.
		if item.source == "" {
			source, err := take()
			if err != nil {
				return err
			}
			q.set(item, func() { item.source = source })
		}
		from, err := os.Open(item.source)
		if err != nil {
			return err
		}
		defer from.Close()
		return q.store(item, name, func(to io.Writer) error {
			_, err := io.Copy(to, &meter{q, item, from, nil})
			return err
		})
	}})
}

// Fetch guarda um ficheiro nesta máquina; resolve devolve o id dele no Bindnet.
func (q *Queue) Fetch(name string, size int64, peer string, resolve func(context.Context) (string, error)) {
	q.add(&Item{Name: name, Size: size, Peer: peer, run: func(ctx context.Context, item *Item) error {
		if item.fileID == "" {
			id, err := resolve(ctx)
			if err != nil {
				return err
			}
			q.set(item, func() { item.fileID = id })
		}
		return q.store(item, name, func(to io.Writer) error {
			return q.client.Download(ctx, item.fileID, &meter{q, item, nil, to})
		})
	}})
}

// store escreve na pasta de descargas; o nome final só aparece com o ficheiro inteiro.
func (q *Queue) store(item *Item, name string, fill func(io.Writer) error) error {
	file, path, err := reserve(q.folder, name)
	if err != nil {
		return err
	}
	partial := file.Name()
	defer os.Remove(partial)
	if err = errors.Join(fill(file), file.Close()); err != nil {
		return err
	}
	if err := os.Rename(partial, path); err != nil {
		return err
	}
	q.set(item, func() { item.Path = path })
	return nil
}

func (q *Queue) add(item *Item) {
	q.mu.Lock()
	q.next++
	item.ID = q.next
	q.items = append(q.items, item)
	q.mu.Unlock()
	q.start(item)
}

func (q *Queue) start(item *Item) {
	ctx, cancel := context.WithCancel(context.Background())
	q.set(item, func() { item.State, item.Moved, item.Error, item.ctx, item.cancel = Queued, 0, "", ctx, cancel })
	go func() {
		defer cancel()
		q.turn[item.Sending].Lock()
		defer q.turn[item.Sending].Unlock()
		if ctx.Err() != nil {
			return
		}
		q.set(item, func() { item.State = Running })
		err := item.run(ctx, item)
		q.set(item, func() {
			switch {
			case err == nil:
				item.State, item.Moved = Done, item.Size
			case ctx.Err() != nil:
				item.State = Cancelled
			default:
				item.State, item.Error = Failed, explain(err)
			}
		})
		if err == nil && item.source != "" {
			_ = os.Remove(item.source)
		}
	}()
}

// Act aplica cancel ou retry a um item.
func (q *Queue) Act(id int, action string) {
	q.mu.Lock()
	var found *Item
	for _, item := range q.items {
		if item.ID == id {
			found = item
		}
	}
	if found == nil {
		q.mu.Unlock()
		return
	}
	active := found.State == Queued || found.State == Running
	if action == "cancel" && active {
		found.cancel()
		if found.State == Queued {
			found.State = Cancelled
		}
	}
	retry := action == "retry" && (found.State == Failed || found.State == Cancelled)
	q.mu.Unlock()
	if retry {
		q.start(found)
		return
	}
	q.changed()
}

// Find devolve uma cópia do item.
func (q *Queue) Find(id int) (Item, bool) {
	for _, item := range q.Items() {
		if item.ID == id {
			return item, true
		}
	}
	return Item{}, false
}

// Clear esquece o que já terminou num sentido.
func (q *Queue) Clear(sending bool) {
	q.mu.Lock()
	kept := q.items[:0:0]
	for _, item := range q.items {
		if item.Sending != sending || item.State == Queued || item.State == Running {
			kept = append(kept, item)
		} else if item.source != "" {
			_ = os.Remove(item.source)
		}
	}
	q.items = kept
	q.mu.Unlock()
	q.changed()
}

func (q *Queue) set(item *Item, change func()) {
	q.mu.Lock()
	change()
	q.mu.Unlock()
	q.changed()
}

// meter conta os bytes que passam.
type meter struct {
	queue *Queue
	item  *Item
	from  io.Reader
	to    io.Writer
}

func (m *meter) Read(p []byte) (int, error) {
	n, err := m.from.Read(p)
	m.queue.set(m.item, func() { m.item.Moved += int64(n) })
	return n, err
}

func (m *meter) Write(p []byte) (int, error) {
	n, err := m.to.Write(p)
	m.queue.set(m.item, func() { m.item.Moved += int64(n) })
	return n, err
}

func explain(err error) string {
	var failure *bindnet.Error
	if errors.As(err, &failure) {
		return failure.Message
	}
	log.Printf("transferência falhou: %v", err)
	return "Não foi possível guardar ou ler o ficheiro. Verifique o espaço livre e tente de novo."
}

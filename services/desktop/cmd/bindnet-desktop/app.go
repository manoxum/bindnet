package main

import (
	"context"
	"errors"
	"log"
	"os"
	"sync"
	"time"

	"bindnet/desktop/branding"
	"bindnet/desktop/internal/autostart"
	"bindnet/desktop/internal/bindnet"
	"bindnet/desktop/internal/config"
	"bindnet/desktop/internal/notify"
	"bindnet/desktop/internal/panel"
	"bindnet/desktop/internal/remote"
	"bindnet/desktop/internal/stack"
	"bindnet/desktop/internal/system"
	"bindnet/desktop/internal/transfers"
	"bindnet/desktop/internal/tray"
	"bindnet/desktop/internal/watch"
	"bindnet/desktop/internal/window"
)

// app junta as partes e responde ao que a janela e a bandeja pedem.
type app struct {
	config  config.Config
	client  *bindnet.Client
	watcher *watch.Watcher
	remote  *remote.Agent
	queue   *transfers.Queue
	server  *panel.Server
	window  *window.Window
	tray    *tray.Tray
	notices notify.Notices
	finish  sync.Once
	mu      sync.Mutex
	view    view
}

// view é o que a janela deve mostrar; Turn muda a cada pedido, mesmo que seja a mesma página.
type view struct {
	Page string `json:"page"`
	Peer string `json:"peer"`
	Turn int    `json:"turn"`
}

func newApp(dir, project string) (*app, error) {
	a := &app{config: config.Load(dir)}
	a.client = bindnet.New(a.config.Server, "")
	var err error
	if a.server, err = panel.New(a); err != nil {
		return nil, err
	}
	a.queue = transfers.New(a.client, config.Downloads(), a.server.Changed)
	a.watcher = watch.New(a.client, stack.Stack{Project: project}, a.changed)
	a.remote = remote.New(a.client, dir, a.Refresh)
	a.queue.Direct, a.watcher.Direct = a.remote, a.remote.Inbox
	a.window = &window.Window{Dir: dir, Icon: branding.App, Launch: a.server.LaunchURL}
	if !tray.Available {
		a.window.Closed = a.Quit
	}
	a.tray = tray.New(tray.Actions{Show: a.ShowWindow, SendTo: a.sendTo, Quit: a.Quit,
		Panel: func() { logged("abrir o painel", a.OpenPanel()) },
		Screen: func(id string) {
			a.control("abrir o ecrã", func() error { return a.client.ControlAction(context.Background(), id, "view", nil) })
		},
		Toggle: func(node bindnet.ControlNode) {
			layout := node.ControlLayout
			layout.Enabled = !layout.Enabled
			a.control("mudar o controle", func() error { return a.client.SetControlLayout(context.Background(), node.ID, layout) })
		},
		Service: func(action string) {
			a.ShowWindow("service")
			logged(action, a.Service(context.Background(), action))
		}})
	a.notices.Show, a.notices.Clear = notify.Desktop(a.ShowWindow)
	return a, nil
}

// control corre uma ação do menu; se falhar, mostra a janela onde o estado se vê.
func (a *app) control(what string, action func() error) {
	err := action()
	logged(what, err)
	if err != nil {
		a.ShowWindow("control")
	}
	a.Refresh()
}

// keychainWait é quanto se espera pela sessão guardada antes de mostrar o ecrã de entrada.
const keychainWait = 3 * time.Second

// watch começa pela sessão guardada. O porta-chaves pode ficar à espera que a pessoa o desbloqueie:
// nesse caso a sessão entra depois, se entretanto não houver outra.
func (a *app) watch(ctx context.Context) {
	server, _ := a.client.Session()
	read := make(chan struct{})
	go func() {
		defer close(read)
		if token := config.Token(server); token != "" && a.client.Restore(server, token) {
			a.Refresh()
		}
	}()
	select {
	case <-read:
	case <-time.After(keychainWait):
	}
	go a.remote.Run(ctx)
	a.watcher.Run(ctx)
}

func logged(what string, err error) {
	if err != nil {
		log.Printf("%s falhou: %v", what, err)
	}
}

func (a *app) changed(snapshot watch.Snapshot) {
	a.tray.Update(snapshot)
	a.notices.Update(snapshot)
	a.server.Changed()
}

func (a *app) State() any {
	server, _ := a.client.Session()
	a.mu.Lock()
	defer a.mu.Unlock()
	return struct {
		watch.Snapshot
		Server    string           `json:"server"`
		Version   string           `json:"version"`
		Text      string           `json:"text"`
		Folder    string           `json:"folder"`
		Autostart bool             `json:"autostart"`
		Transfers []transfers.Item `json:"transfers"`
		View      view             `json:"view"`
	}{a.watcher.Snapshot(), server, version, tray.Text(a.watcher.Snapshot()), a.queue.Folder(), autostart.Enabled(), a.queue.Items(), a.view}
}

func (a *app) show(page, peer string) {
	a.mu.Lock()
	a.view = view{page, peer, a.view.Turn + 1}
	a.mu.Unlock()
	a.window.Show()
}

func (a *app) ShowWindow(page string)    { a.show(page, "") }
func (a *app) sendTo(peer bindnet.Peer)  { a.show("send", peer.ID) }
func (a *app) Opened()                   { a.window.Opened() }
func (a *app) Client() *bindnet.Client   { return a.client }
func (a *app) Refresh()                  { a.watcher.Refresh(true) }
func (a *app) ClearTransfers(sends bool) { a.queue.Clear(sends) }

// Quit fecha só este programa; o Bindnet continua a funcionar.
func (a *app) Quit() {
	a.finish.Do(func() {
		go func() {
			a.window.Close()
			a.tray.Stop()
		}()
	})
}

func (a *app) SignIn(ctx context.Context, server, username, password string) error {
	server, err := bindnet.ServerURL(server)
	if err != nil {
		return err
	}
	token, err := a.client.Login(ctx, server, username, password)
	if err != nil {
		return err
	}
	a.client.SetSession(server, token)
	go config.SaveToken(server, token)
	a.config.Server = server
	a.Refresh()
	return a.config.Save()
}

func (a *app) SignOut() {
	server, _ := a.client.Session()
	a.client.SetSession(server, "")
	go config.SaveToken(server, "")
	a.Refresh()
}

func (a *app) Service(ctx context.Context, action string) error {
	return a.watcher.Control(ctx, action)
}

func (a *app) Autostart(enabled bool) error {
	defer a.server.Changed()
	return autostart.Set(enabled)
}

func (a *app) OpenPanel() error {
	server, _ := a.client.Session()
	return system.Open(server)
}

func (a *app) Send(source, name string, size int64, peer bindnet.Peer) {
	a.queue.Send(source, name, size, peer)
}

func (a *app) AcceptFile(file bindnet.File) {
	if remote.Local(file.ID) {
		a.queue.Keep(file.Name, file.SizeBytes, file.PeerName, func() (string, error) {
			defer a.Refresh()
			return a.remote.Take(file.ID)
		})
		return
	}
	a.queue.Fetch(file.Name, file.SizeBytes, file.PeerName, func(ctx context.Context) (string, error) {
		defer a.Refresh()
		return a.client.AcceptFile(ctx, file.ID)
	})
}

func (a *app) DiscardFile(ctx context.Context, file bindnet.File) error {
	defer a.Refresh()
	if !remote.Local(file.ID) {
		return a.client.DiscardFile(ctx, file.ID)
	}
	path, err := a.remote.Take(file.ID)
	if err != nil {
		return err
	}
	return os.Remove(path)
}

func (a *app) SaveStored(file bindnet.File) {
	a.queue.Fetch(file.Name, file.SizeBytes, "Bindnet", func(context.Context) (string, error) { return file.ID, nil })
}

func (a *app) SaveShared(peer bindnet.Peer, file bindnet.File) {
	a.queue.Fetch(file.Name, file.SizeBytes, peer.Name, func(ctx context.Context) (string, error) {
		return a.client.CopyShared(ctx, peer.ID, file.ID)
	})
}

func (a *app) Transfer(id int, action string) error {
	if action != "open" && action != "reveal" {
		a.queue.Act(id, action)
		return nil
	}
	item, found := a.queue.Find(id)
	if !found || item.Path == "" {
		return errors.New("Esse ficheiro já não está na lista.")
	}
	if action == "open" {
		return system.OpenFile(item.Path)
	}
	return system.Reveal(item.Path)
}

// ExtendScreen pede ao nó que se torne um monitor extra deste computador.
func (a *app) ExtendScreen(node string) error { return a.remote.Extend(node) }

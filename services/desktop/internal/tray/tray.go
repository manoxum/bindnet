//go:build !notray

// Package tray é o ícone na bandeja e o seu menu.
package tray

import (
	"fmt"
	"sync"

	"fyne.io/systray"

	"bindnet/desktop/branding"
	"bindnet/desktop/internal/bindnet"
	"bindnet/desktop/internal/stack"
	"bindnet/desktop/internal/watch"
)

// Available diz se este sistema tem bandeja neste programa.
const Available = true

// maxPeers limita o submenu; os restantes estão no painel.
const maxPeers = 12

type Actions struct {
	Show    func(page string)
	SendTo  func(peer bindnet.Peer)
	Panel   func()
	Service func(action string)
	Quit    func()
	// Screen abre o ecrã de um nó; Toggle liga ou desliga o controle dele.
	Screen func(id string)
	Toggle func(node bindnet.ControlNode)
}

type Tray struct {
	Actions
	status, requests, inbox, send, link *systray.MenuItem
	service, start, restart, stop       *systray.MenuItem
	peers                               []*systray.MenuItem
	control                             controlMenu
	mu                                  sync.Mutex
	current                             []bindnet.Peer
	updates                             chan watch.Snapshot
}

func New(actions Actions) *Tray {
	return &Tray{Actions: actions, updates: make(chan watch.Snapshot, 1)}
}

// Run ocupa a linha principal até Stop.
func (t *Tray) Run(ready func()) {
	systray.Run(func() {
		t.build()
		go t.follow()
		ready()
	}, nil)
}

func (t *Tray) Stop() { systray.Quit() }

// Update fica só com o estado mais recente.
func (t *Tray) Update(snapshot watch.Snapshot) {
	for {
		select {
		case t.updates <- snapshot:
			return
		default:
		}
		select {
		case <-t.updates:
		default:
		}
	}
}

func (t *Tray) build() {
	systray.SetIcon(branding.Tray(false))
	systray.SetTooltip("Bindnet")
	systray.SetOnTapped(func() { t.Show("") })
	on(systray.AddMenuItem("Abrir o Bindnet", ""), func() { t.Show("") })
	t.status = systray.AddMenuItem("A ligar…", "")
	t.status.Disable()
	systray.AddSeparator()
	t.requests = on(systray.AddMenuItem("Ver pedidos", ""), func() { t.Show("requests") })
	t.inbox = on(systray.AddMenuItem("Ver ficheiros recebidos", ""), func() { t.Show("receive") })
	t.send = systray.AddMenuItem("Enviar ficheiros para", "")
	t.current = make([]bindnet.Peer, maxPeers)
	for i := range maxPeers {
		item := t.send.AddSubMenuItem("", "")
		item.Hide()
		t.peers = append(t.peers, on(item, func() { t.SendTo(t.peer(i)) }))
	}
	t.link = on(t.send.AddSubMenuItem("Link para qualquer pessoa", ""), func() { t.SendTo(bindnet.Peer{}) })
	t.buildControl()
	systray.AddSeparator()
	t.service = systray.AddMenuItem("Serviço", "Bindnet instalado neste computador")
	t.start = on(t.service.AddSubMenuItem("Iniciar", ""), func() { t.Service("start") })
	t.restart = on(t.service.AddSubMenuItem("Reiniciar…", ""), func() { t.Show("service") })
	t.stop = on(t.service.AddSubMenuItem("Parar…", ""), func() { t.Show("service") })
	on(systray.AddMenuItem("Painel no navegador", ""), t.Panel)
	systray.AddSeparator()
	on(systray.AddMenuItem("Sair", "Fecha o ícone; o Bindnet continua a funcionar"), t.Quit)
}

func (t *Tray) peer(i int) bindnet.Peer {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.current[i]
}

func on(item *systray.MenuItem, action func()) *systray.MenuItem {
	go func() {
		for range item.ClickedCh {
			action()
		}
	}()
	return item
}

func (t *Tray) follow() {
	for snapshot := range t.updates {
		ready := snapshot.Status == watch.Ready
		text := Text(snapshot)
		systray.SetIcon(branding.Tray(ready && snapshot.Waiting() > 0))
		systray.SetTooltip("Bindnet — " + text)
		t.status.SetTitle(text)
		count(t.requests, "Ver pedidos", ready, len(snapshot.Requests))
		count(t.inbox, "Ver ficheiros recebidos", ready, len(snapshot.Inbox))
		visible(t.send, ready)
		for i, item := range t.peers {
			visible(item, i < len(snapshot.Peers))
			if i < len(snapshot.Peers) {
				t.mu.Lock()
				t.current[i] = snapshot.Peers[i]
				t.mu.Unlock()
				item.SetTitle(snapshot.Peers[i].Name)
			}
		}
		t.updateControl(ready, snapshot.Control.Nodes)
		visible(t.service, snapshot.Stack.State != stack.Absent)
		able(t.start, snapshot.Busy == "" && snapshot.Stack.State != stack.Running)
		able(t.restart, snapshot.Busy == "" && snapshot.Stack.State != stack.Stopped)
		able(t.stop, snapshot.Busy == "" && snapshot.Stack.State != stack.Stopped)
	}
}

func count(item *systray.MenuItem, title string, ready bool, waiting int) {
	visible(item, ready && waiting > 0)
	item.SetTitle(fmt.Sprintf("%s (%d)", title, waiting))
}

func visible(item *systray.MenuItem, show bool) {
	if show {
		item.Show()
	} else {
		item.Hide()
	}
}

func able(item *systray.MenuItem, enabled bool) {
	if enabled {
		item.Enable()
	} else {
		item.Disable()
	}
}

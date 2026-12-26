//go:build notray

// Package tray é o ícone na bandeja e o seu menu. No macOS precisa de cgo, que a compilação
// cruzada não tem: aí o programa é só a janela e termina quando ela fecha.
package tray

import (
	"bindnet/desktop/internal/bindnet"
	"bindnet/desktop/internal/watch"
)

const Available = false

type Actions struct {
	Show    func(page string)
	SendTo  func(peer bindnet.Peer)
	Panel   func()
	Service func(action string)
	Quit    func()
}

type Tray struct{ stop chan struct{} }

func New(Actions) *Tray { return &Tray{make(chan struct{})} }

func (t *Tray) Run(ready func()) { ready(); <-t.stop }

func (t *Tray) Stop() { close(t.stop) }

func (t *Tray) Update(watch.Snapshot) {}

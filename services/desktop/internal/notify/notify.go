// Package notify avisa do que chega de novo e espera por uma decisão.
package notify

import (
	"fmt"

	"bindnet/desktop/internal/watch"
)

// Notice é um aviso; Page é a página que se abre ao tocar nele.
type Notice struct {
	Title, Body, Page string
	Urgent            bool
}

// Notices compara estados e só avisa uma vez de cada coisa.
type Notices struct {
	Show  func(key string, notice Notice)
	Clear func(key string)
	shown map[string]bool
}

func (n *Notices) Update(snapshot watch.Snapshot) {
	if snapshot.Status != watch.Ready {
		return
	}
	current := map[string]bool{}
	announce := func(key string, notice Notice) {
		current[key] = true
		if !n.shown[key] {
			n.Show(key, notice)
		}
	}
	for _, request := range snapshot.Requests {
		announce(request.Key(), Notice{request.Title, request.Detail, "requests", request.Kind == "ssh"})
	}
	for _, file := range snapshot.Inbox {
		announce("file:"+file.ID, Notice{"Ficheiro de " + file.PeerName, fmt.Sprintf("%s · %s", file.Name, size(file.SizeBytes)), "receive", false})
	}
	for key := range n.shown {
		if !current[key] {
			n.Clear(key)
		}
	}
	n.shown = current
}

func size(count int64) string {
	value, units := float64(count), []string{"B", "KB", "MB", "GB"}
	unit := 0
	for value >= 1024 && unit < len(units)-1 {
		value /= 1024
		unit++
	}
	return fmt.Sprintf("%.0f %s", value, units[unit])
}

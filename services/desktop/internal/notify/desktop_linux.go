package notify

import (
	"html"
	"log"
	"sync"

	"github.com/godbus/dbus/v5"
)

const busName, busPath = "org.freedesktop.Notifications", "/org/freedesktop/Notifications"

// Desktop mostra avisos pelo serviço do ambiente de trabalho; tocar num abre a página.
func Desktop(open func(page string)) (show func(string, Notice), clear func(string)) {
	connection, err := dbus.ConnectSessionBus()
	if err != nil {
		log.Printf("sem avisos do sistema: %v", err)
		return func(string, Notice) {}, func(string) {}
	}
	object := connection.Object(busName, busPath)
	var mu sync.Mutex
	ids, pages := map[string]uint32{}, map[uint32]string{}
	_ = connection.AddMatchSignal(dbus.WithMatchInterface(busName), dbus.WithMatchMember("ActionInvoked"))
	signals := make(chan *dbus.Signal, 8)
	connection.Signal(signals)
	go func() {
		for signal := range signals {
			if signal.Name != busName+".ActionInvoked" || len(signal.Body) == 0 {
				continue
			}
			id, _ := signal.Body[0].(uint32)
			mu.Lock()
			page, ours := pages[id]
			mu.Unlock()
			if ours {
				open(page)
			}
		}
	}()
	show = func(key string, notice Notice) {
		urgency := byte(1)
		if notice.Urgent {
			urgency = 2
		}
		hints := map[string]dbus.Variant{"urgency": dbus.MakeVariant(urgency), "desktop-entry": dbus.MakeVariant("kxf-bindnet-desktop")}
		var id uint32
		// O corpo aceita marcação e o texto vem de fora.
		err := object.Call(busName+".Notify", 0, "Bindnet", uint32(0), "", notice.Title, html.EscapeString(notice.Body),
			[]string{"default", "Abrir", "review", "Rever"}, hints, int32(-1)).Store(&id)
		if err != nil {
			log.Printf("aviso não mostrado: %v", err)
			return
		}
		mu.Lock()
		ids[key], pages[id] = id, notice.Page
		mu.Unlock()
	}
	clear = func(key string) {
		mu.Lock()
		id, found := ids[key]
		delete(ids, key)
		delete(pages, id)
		mu.Unlock()
		if found {
			object.Call(busName+".CloseNotification", dbus.FlagNoReplyExpected, id)
		}
	}
	return show, clear
}

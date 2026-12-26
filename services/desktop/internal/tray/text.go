package tray

import (
	"fmt"

	"bindnet/desktop/internal/stack"
	"bindnet/desktop/internal/watch"
)

// Text resume o estado numa linha.
func Text(snapshot watch.Snapshot) string {
	switch snapshot.Busy {
	case "start":
		return "A iniciar o Bindnet…"
	case "stop":
		return "A parar o Bindnet…"
	case "restart":
		return "A reiniciar o Bindnet…"
	}
	if snapshot.Stack.State == stack.Stopped {
		return "Bindnet parado"
	}
	switch snapshot.Status {
	case watch.Loading:
		return "A ligar…"
	case watch.Login:
		return "Sessão por iniciar"
	case watch.Offline:
		return "Sem ligação ao Bindnet"
	}
	if waiting := snapshot.Waiting(); waiting > 0 {
		return fmt.Sprintf("%d à espera de resposta", waiting)
	}
	return "Tudo em dia"
}

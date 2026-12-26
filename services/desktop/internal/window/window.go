// Package window mostra o painel numa janela própria, desenhada pelo motor web do sistema:
// WebView2 no Windows, WKWebView no macOS e WebKitGTK no Linux. Sem ele, usa um navegador
// em modo de aplicação (sem barra nem separadores) e, em último caso, o navegador normal.
package window

import (
	"log"
	"os"
	"sync"
	"time"

	"bindnet/desktop/internal/system"
)

const width, height = 460, 760

// engine abre a janela, chama opened quando a página responde e só volta quando ela fecha.
type engine func(url string, stop <-chan struct{}) error

type Window struct {
	Dir    string // pasta privada, para o perfil e o ícone
	Icon   []byte
	Launch func() string // endereço de uso único
	Closed func()

	mu   sync.Mutex
	stop chan struct{}
	done chan struct{}
	seen chan struct{}
}

// openTimeout é quanto uma janela tem para pedir a página antes de se tentar outro motor.
const openTimeout = 15 * time.Second

// Show abre a janela; se já estiver aberta, volta a abri-la à frente.
func (w *Window) Show() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.close()
	stop, done := make(chan struct{}), make(chan struct{})
	w.stop, w.done = stop, done
	go func() {
		defer close(done)
		w.run(stop)
		select {
		case <-stop:
		default:
			if w.Closed != nil {
				w.Closed()
			}
		}
	}()
}

// Close fecha a janela e espera que ela desapareça.
func (w *Window) Close() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.close()
}

func (w *Window) close() {
	if w.stop != nil {
		close(w.stop)
		<-w.done
		w.stop = nil
	}
}

// Opened é chamado quando a página usa o endereço de abertura.
func (w *Window) Opened() {
	select {
	case w.opened() <- struct{}{}:
	default:
	}
}

var openedOnce sync.Mutex

func (w *Window) opened() chan struct{} {
	openedOnce.Lock()
	defer openedOnce.Unlock()
	if w.seen == nil {
		w.seen = make(chan struct{}, 1)
	}
	return w.seen
}

func (w *Window) run(stop <-chan struct{}) {
	for _, open := range w.engines() {
		select {
		case <-w.opened():
		default:
		}
		if w.try(open, stop) {
			return
		}
	}
	log.Print("nenhum motor de janelas disponível, a abrir no navegador")
	if err := system.Open(w.Launch()); err != nil {
		log.Printf("não foi possível abrir o navegador: %v", err)
	}
	<-stop // no navegador não se sabe quando a página fecha
}

// try devolve false se a página nunca chegou a abrir com este motor.
func (w *Window) try(open engine, stop <-chan struct{}) bool {
	halt, exited := make(chan struct{}), make(chan error, 1)
	go func() { exited <- open(w.Launch(), halt) }()
	timer := time.NewTimer(openTimeout)
	defer timer.Stop()
	shown := false
	for {
		select {
		case <-w.opened():
			shown = true
			timer.Stop()
		case err := <-exited:
			select {
			case <-w.opened():
				shown = true
			default:
			}
			if !shown && err != nil {
				log.Printf("motor de janela indisponível: %v", err)
			}
			return shown
		case <-timer.C:
			close(halt)
			<-exited
			return false
		case <-stop:
			close(halt)
			<-exited
			return true
		}
	}
}

func (w *Window) iconFile() string {
	path := w.Dir + string(os.PathSeparator) + "icon.png"
	if err := os.WriteFile(path, w.Icon, 0o600); err != nil {
		return ""
	}
	return path
}

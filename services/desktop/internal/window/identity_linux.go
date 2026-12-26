package window

import (
	"log"
	"os"
	"path/filepath"
)

// Identificadores com que a janela aparece ao ambiente gráfico: o do GTK e o que o Chrome
// tira do endereço de abertura (LaunchURL), que no Wayland ignora --class.
var windowIDs = []string{"com.bindnet.Desktop", "chrome-127.0.0.1__open-Default"}

// register cria, para cada identificador, a entrada de onde o ambiente tira o ícone da
// barra de tarefas. NoDisplay: o lançador do menu é o do instalador.
func (w *Window) register() {
	icon := w.iconFile()
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return
		}
		data = filepath.Join(home, ".local", "share")
	}
	folder := filepath.Join(data, "applications")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		log.Printf("[desktop] não foi possível registar o ícone da janela: %v", err)
		return
	}
	for _, id := range windowIDs {
		entry := "[Desktop Entry]\nType=Application\nName=Bindnet\nIcon=" + icon +
			"\nExec=false\nNoDisplay=true\nStartupWMClass=com.bindnet.Desktop\n"
		if err := os.WriteFile(filepath.Join(folder, id+".desktop"), []byte(entry), 0o644); err != nil {
			log.Printf("[desktop] não foi possível registar o ícone da janela: %v", err)
		}
	}
}

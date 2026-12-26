// Package system junta o que muda de sistema para sistema: abrir endereços, pastas e ficheiros.
package system

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Tipos que o sistema executa em vez de mostrar: vieram de fora, por isso só se mostra a pasta.
var executable = map[string]bool{
	".exe": true, ".msi": true, ".bat": true, ".cmd": true, ".com": true, ".scr": true, ".ps1": true, ".vbs": true, ".js": true,
	".jse": true, ".wsf": true, ".hta": true, ".lnk": true, ".url": true, ".reg": true, ".jar": true, ".desktop": true, ".sh": true,
	".command": true, ".app": true, ".pkg": true, ".appimage": true, ".run": true, ".cpl": true, ".pif": true,
}

// Open abre um endereço ou uma pasta com o programa predefinido.
func Open(target string) error {
	switch runtime.GOOS {
	case "darwin":
		return start("open", target)
	case "windows":
		return start("rundll32", "url.dll,FileProtocolHandler", target)
	}
	return start("xdg-open", target)
}

// OpenFile abre um ficheiro recebido ou, se for executável, a pasta dele.
func OpenFile(path string) error {
	if executable[strings.ToLower(filepath.Ext(path))] {
		return Reveal(path)
	}
	return Open(path)
}

// Reveal mostra o ficheiro na pasta.
func Reveal(path string) error {
	switch runtime.GOOS {
	case "darwin":
		return start("open", "-R", path)
	case "windows":
		return start("explorer", "/select,"+path)
	}
	return Open(filepath.Dir(path))
}

func start(program string, arguments ...string) error {
	command := exec.Command(program, arguments...)
	Quiet(command)
	if err := command.Start(); err != nil {
		return err
	}
	go func() { _ = command.Wait() }()
	return nil
}

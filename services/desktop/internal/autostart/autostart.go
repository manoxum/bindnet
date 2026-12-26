// Package autostart liga e desliga a abertura no início da sessão, a pedido da pessoa.
package autostart

import "os"

// Flag abre só o ícone, sem mostrar a janela.
const Flag = "--background"

func program() (string, error) {
	// Uma AppImage ou um atalho apontam para outro sítio; o que conta é o executável real.
	return os.Executable()
}

func fileEnabled(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func removeFile(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Package sites grava, le e remove os sites gerados pelo Bindnet na configuracao do
// nginx de borda.
package sites

import (
	"os"
	"path/filepath"
)

// Write grava o site em sites-available e ativa-o em sites-enabled
// (link relativo, valido no backend e no container do nginx).
func Write(root, name, content string) error {
	for _, dir := range []string{"sites-available", "sites-enabled"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(root, "sites-available", name), []byte(content), 0644); err != nil {
		return err
	}
	link := filepath.Join(root, "sites-enabled", name)
	if _, err := os.Lstat(link); err == nil {
		return nil
	}
	return os.Symlink("../sites-available/"+name, link)
}

func Remove(root, name string) error {
	for _, path := range []string{filepath.Join(root, "sites-enabled", name), filepath.Join(root, "sites-available", name)} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// Content devolve o site gravado (vazio se nao existir).
func Content(root, name string) string {
	data, err := os.ReadFile(filepath.Join(root, "sites-available", name))
	if err != nil {
		return ""
	}
	return string(data)
}

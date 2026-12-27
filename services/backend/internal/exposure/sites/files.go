package sites

import (
	"fmt"
	"os"
	"path/filepath"
)

const filePrefix = "bindnet-expose-"

func FileName(fqdn string) string {
	return filePrefix + fqdn
}

// Write grava o site em sites-available e ativa-o em sites-enabled.
func Write(root, fqdn, content string) error {
	for _, dir := range []string{"sites-available", "sites-enabled"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
			return err
		}
	}
	name := FileName(fqdn)
	if err := os.WriteFile(filepath.Join(root, "sites-available", name), []byte(content), 0644); err != nil {
		return err
	}
	link := filepath.Join(root, "sites-enabled", name)
	if _, err := os.Lstat(link); err == nil {
		return nil
	}
	// Link relativo funciona tanto no backend quanto no container Nginx.
	return os.Symlink("../sites-available/"+name, link)
}

func Remove(root, fqdn string) error {
	name := FileName(fqdn)
	for _, path := range []string{filepath.Join(root, "sites-enabled", name), filepath.Join(root, "sites-available", name)} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("falha ao remover %s: %w", path, err)
		}
	}
	return nil
}

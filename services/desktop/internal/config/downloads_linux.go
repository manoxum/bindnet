package config

import (
	"os/exec"
	"path/filepath"
	"strings"
)

// O nome da pasta depende do idioma: pergunta-se ao sistema.
func downloadsDir(home string) string {
	out, err := exec.Command("xdg-user-dir", "DOWNLOAD").Output()
	if dir := strings.TrimSpace(string(out)); err == nil && filepath.IsAbs(dir) && dir != home {
		return dir
	}
	return filepath.Join(home, "Downloads")
}

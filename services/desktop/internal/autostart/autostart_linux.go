package autostart

import (
	"os"
	"path/filepath"
	"strings"
)

func path() string {
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, "autostart", "com.bindnet.Desktop.desktop")
}

func Enabled() bool { return fileEnabled(path()) }

func Set(enabled bool) error {
	if !enabled {
		return removeFile(path())
	}
	binary, err := program()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path()), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path(), []byte("[Desktop Entry]\nType=Application\nName=Bindnet\nComment=Ícone do Bindnet na bandeja\nExec="+
		quote(binary)+" "+Flag+"\nTerminal=false\nX-GNOME-Autostart-enabled=true\n"), 0o644)
}

// quote aplica as duas camadas de escapes de Exec: a do argumento e a do ficheiro.
func quote(value string) string {
	value = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", "$", `\$`, "%", "%%").Replace(value)
	return `"` + strings.ReplaceAll(value, `\`, `\\`) + `"`
}

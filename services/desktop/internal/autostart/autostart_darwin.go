package autostart

import (
	"bytes"
	"encoding/xml"
	"os"
	"path/filepath"
)

func path() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", "com.bindnet.Desktop.plist")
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
	var escaped bytes.Buffer
	if err := xml.EscapeText(&escaped, []byte(binary)); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path()), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path(), []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict><key>Label</key><string>com.bindnet.Desktop</string>
<key>ProgramArguments</key><array><string>`+escaped.String()+`</string><string>`+Flag+`</string></array>
<key>RunAtLoad</key><true/></dict></plist>
`), 0o644)
}

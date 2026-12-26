package window

import _ "embed"

//go:embed scripts/gtk.py
var gtkScript string

func (w *Window) engines() []engine {
	w.register()
	// O Python da distribuição é o que tem as ligações ao GTK; outro no PATH costuma não ter.
	gtk := w.process("/usr/bin/python3", func(string) []string { return []string{"-I", "-c", gtkScript} })
	return append([]engine{gtk}, w.browser("google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge", "brave-browser")...)
}

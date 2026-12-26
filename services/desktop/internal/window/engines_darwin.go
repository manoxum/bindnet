package window

import _ "embed"

//go:embed scripts/cocoa.js
var cocoaScript string

func (w *Window) engines() []engine {
	cocoa := w.process("/usr/bin/osascript", func(string) []string { return []string{"-l", "JavaScript", "-e", cocoaScript} })
	return append([]engine{cocoa}, w.browser("/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge")...)
}

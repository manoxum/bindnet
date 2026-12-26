package window

import (
	"errors"
	"path/filepath"
	"runtime"

	webview2 "github.com/jchv/go-webview2"
)

func (w *Window) engines() []engine { return []engine{w.webview} }

func (w *Window) webview(url string, stop <-chan struct{}) error {
	// As mensagens da janela só chegam à linha que a criou.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	view := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath: filepath.Join(w.Dir, "window"), AutoFocus: true,
		WindowOptions: webview2.WindowOptions{Title: "Bindnet", Width: width, Height: height, IconId: 1, Center: true},
	})
	if view == nil {
		return errors.New("falta o WebView2 Runtime")
	}
	defer view.Destroy()
	view.SetSize(360, 480, webview2.HintMin)
	closed := make(chan struct{})
	defer close(closed)
	go func() {
		select {
		case <-stop:
			view.Dispatch(view.Terminate)
		case <-closed:
		}
	}()
	view.Navigate(url)
	view.Run()
	return nil
}

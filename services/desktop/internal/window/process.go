//go:build !windows

package window

import (
	"os"
	"os/exec"
	"syscall"
	"time"
)

// process é uma janela que vive noutro programa.
func (w *Window) process(program string, arguments func(url string) []string) engine {
	return func(url string, stop <-chan struct{}) error {
		command := exec.Command(program, arguments(url)...)
		command.Env = append(os.Environ(), "BINDNET_URL="+url, "BINDNET_ICON="+w.iconFile())
		command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		if err := command.Start(); err != nil {
			return err
		}
		exited := make(chan error, 1)
		go func() { exited <- command.Wait() }()
		select {
		case err := <-exited:
			return err
		case <-stop:
			_ = command.Process.Signal(syscall.SIGTERM)
			select {
			case <-exited:
			case <-time.After(3 * time.Second):
				_ = syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
				<-exited
			}
			return nil
		}
	}
}

// browser usa um navegador Chromium só como janela, com perfil próprio: o processo dura enquanto ela existir.
func (w *Window) browser(names ...string) []engine {
	for _, name := range names {
		if path, err := exec.LookPath(name); err == nil {
			return []engine{w.process(path, func(url string) []string {
				return []string{"--app=" + url, "--user-data-dir=" + w.Dir + "/window", "--window-size=460,760", "--class=com.bindnet.Desktop",
					// Sem isto o Chrome espera pelo porta-chaves antes de abrir a página, e a janela fica vazia se ele
					// estiver bloqueado. Este perfil só tem o cookie da sessão local.
					"--password-store=basic",
					"--no-first-run", "--no-default-browser-check", "--disable-extensions", "--disable-sync", "--disable-background-mode", "--disable-features=Translate"}
			})}
		}
	}
	return nil
}

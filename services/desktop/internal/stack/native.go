package stack

import (
	"context"
	"errors"
	"log"
	"os/exec"
	"strings"

	"bindnet/desktop/internal/native"
)

// readNative lê o Bindnet instalado sem Docker, que corre no systemd.
func readNative(ctx context.Context) State {
	states, err := native.States(ctx)
	if err != nil {
		return State{State: Absent, Services: []Service{}}
	}
	services := make([]Service, len(states))
	for i, state := range states {
		services[i] = Service{state.Name, state.Running}
	}
	return summarize(services)
}

// controlNative pede a autorização do sistema: são serviços da máquina, não da pessoa.
func controlNative(ctx context.Context, action string) error {
	log.Printf("systemctl %s %s", action, native.Target)
	text, err := exec.CommandContext(ctx, "pkexec", append([]string{"systemctl"}, native.Arguments(action)...)...).CombinedOutput()
	var exit *exec.ExitError
	if errors.As(err, &exit) && (exit.ExitCode() == 126 || exit.ExitCode() == 127) {
		return errors.New("A autorização não foi dada.")
	}
	if err != nil {
		log.Printf("systemctl %s falhou: %v: %s", action, err, text)
		return errors.New("O sistema não conseguiu concluir a ação. " + lastLine(strings.TrimSpace(string(text))))
	}
	return nil
}

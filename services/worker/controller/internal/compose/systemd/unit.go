// Package systemd controla os servicos na instalacao sem Docker (unidades bindnet-*).
package systemd

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Native indica a instalacao sem Docker: cada servico e uma unidade systemd
// "bindnet-<servico>" com o proprio sistema de ficheiros (ver docs/SoT/native.md).
// O worker corre no espaco de processos do host, por isso alcanca o systemd
// pelo PID 1 e os outros servicos pelo PID deles.
var Native = os.Getenv("BINDNET_RUNTIME") == "native"

func UnitName(service string) string { return "bindnet-" + service + ".service" }

// hostCommand executa um programa do proprio host.
func hostCommand(ctx context.Context, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, "nsenter", append([]string{"-t", "1", "-m", "--"}, args...)...)
}

// PID e o processo principal do servico.
func PID(ctx context.Context, unit string) (string, error) {
	state, err := UnitState(ctx, unit)
	if err != nil {
		return "", err
	}
	if pid := state["MainPID"]; state["ActiveState"] == "active" && pid != "" && pid != "0" {
		return pid, nil
	}
	return "", fmt.Errorf("o servico %s nao esta em execucao", unit)
}

func UnitState(ctx context.Context, unit string) (map[string]string, error) {
	output, err := hostCommand(ctx, "systemctl", "show", "--timestamp=utc",
		"--property=LoadState,ActiveState,SubState,MainPID,ActiveEnterTimestamp", unit).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("systemctl show %s: %s: %w", unit, strings.TrimSpace(string(output)), err)
	}
	state := map[string]string{}
	for _, line := range strings.Split(string(output), "\n") {
		if key, value, found := strings.Cut(line, "="); found {
			state[key] = value
		}
	}
	return state, nil
}

func Control(ctx context.Context, action string, services ...string) error {
	args := []string{"systemctl", action}
	for _, service := range services {
		args = append(args, UnitName(service))
	}
	if output, err := hostCommand(ctx, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w", strings.TrimSpace(string(output)), err)
	}
	return nil
}

func LogsCommand(ctx context.Context, service, tail, since string, follow bool) *exec.Cmd {
	if _, err := strconv.Atoi(tail); err != nil {
		tail = "200"
	}
	args := []string{"journalctl", "--unit", UnitName(service), "--output", "cat", "--no-pager", "--lines", tail}
	if since != "" {
		args = append(args, "--since", since)
	}
	if follow {
		args = append(args, "--follow")
	}
	return hostCommand(ctx, args...)
}

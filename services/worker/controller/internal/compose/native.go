package compose

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Native indica a instalacao sem Docker: cada servico e uma unidade systemd
// "bindnet-<servico>" com o proprio sistema de ficheiros (ver SoT/native.md).
// O worker corre no espaco de processos do host, por isso alcanca o systemd
// pelo PID 1 e os outros servicos pelo PID deles.
var Native = os.Getenv("BINDNET_RUNTIME") == "native"

func unitName(service string) string { return "bindnet-" + service + ".service" }

// hostCommand executa um programa do proprio host.
func hostCommand(ctx context.Context, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, "nsenter", append([]string{"-t", "1", "-m", "--"}, args...)...)
}

// ServiceCommand prepara um programa dentro de um servico em execucao: o
// equivalente a "docker exec". container e o valor de ServiceContainerID.
func ServiceCommand(ctx context.Context, container string, env []string, args ...string) *exec.Cmd {
	if !Native {
		command := []string{"exec"}
		for _, pair := range env {
			command = append(command, "-e", pair)
		}
		return exec.CommandContext(ctx, "docker", append(append(command, container), args...)...)
	}
	// O PID e lido na hora: o servico pode ter reiniciado desde que container foi obtido.
	pid, err := nativePID(ctx, container)
	if err != nil {
		return failedCommand(ctx, err)
	}
	// O processo passa para o grupo do servico: um hotspot iniciado por aqui nao
	// pode morrer quando e o worker que reinicia.
	enter := []string{"-c", `echo $$ > "$0" && exec "$@"`, cgroupFile(pid), "nsenter", "-t", pid, "-m", "-n", "-r", "-w", "--"}
	command := exec.CommandContext(ctx, "sh", append(enter, args...)...)
	command.Env = append(nativeEnvironment(container), env...)
	return command
}

func cgroupFile(pid string) string {
	data, _ := os.ReadFile("/proc/" + pid + "/cgroup")
	for _, line := range strings.Split(string(data), "\n") {
		if path, found := strings.CutPrefix(line, "0::"); found {
			return "/sys/fs/cgroup" + path + "/cgroup.procs"
		}
	}
	return "/dev/null" // sem cgroup v2: fica no grupo do worker
}

// failedCommand devolve um comando que falha com a causa, para quem chama
// tratar tudo num so sitio.
func failedCommand(ctx context.Context, cause error) *exec.Cmd {
	command := exec.CommandContext(ctx, "nsenter")
	command.Err = cause
	return command
}

// nativePID e o processo principal do servico.
func nativePID(ctx context.Context, unit string) (string, error) {
	state, err := unitState(ctx, unit)
	if err != nil {
		return "", err
	}
	if pid := state["MainPID"]; state["ActiveState"] == "active" && pid != "" && pid != "0" {
		return pid, nil
	}
	return "", fmt.Errorf("o servico %s nao esta em execucao", unit)
}

// nativeEnvironment reutiliza o ambiente do servico, como faz o "docker exec".
// Vem do ficheiro da unidade e nao de /proc/<pid>/environ, que o nginx e o
// redis apagam ao mudar o titulo do processo.
func nativeEnvironment(unit string) []string {
	service := strings.TrimSuffix(strings.TrimPrefix(unit, "bindnet-"), ".service")
	data, err := os.ReadFile("/proc/1/root/etc/bindnet/services/" + service + ".env")
	if err != nil {
		return os.Environ()
	}
	return parseEnvironment(string(data))
}

func parseEnvironment(text string) []string {
	var pairs []string
	unescape := strings.NewReplacer(`\\`, `\`, `\"`, `"`, `\$`, "$", "\\`", "`")
	for _, line := range strings.Split(text, "\n") {
		if key, value, found := strings.Cut(line, "="); found {
			pairs = append(pairs, key+"="+unescape.Replace(strings.TrimSuffix(strings.TrimPrefix(value, `"`), `"`)))
		}
	}
	return pairs
}

func unitState(ctx context.Context, unit string) (map[string]string, error) {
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

func nativeControl(ctx context.Context, action string, services ...string) error {
	args := []string{"systemctl", action}
	for _, service := range services {
		args = append(args, unitName(service))
	}
	if output, err := hostCommand(ctx, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w", strings.TrimSpace(string(output)), err)
	}
	return nil
}

func nativeLogsCommand(ctx context.Context, service, tail, since string, follow bool) *exec.Cmd {
	if _, err := strconv.Atoi(tail); err != nil {
		tail = "200"
	}
	args := []string{"journalctl", "--unit", unitName(service), "--output", "cat", "--no-pager", "--lines", tail}
	if since != "" {
		args = append(args, "--since", since)
	}
	if follow {
		args = append(args, "--follow")
	}
	return hostCommand(ctx, args...)
}

// nativeStatus traduz o estado da unidade para o formato que o painel ja usa.
func nativeStatus(ctx context.Context, service string) ContainerStatus {
	status := ContainerStatus{Name: service, Status: "ausente"}
	state, err := unitState(ctx, unitName(service))
	if err != nil || state["LoadState"] != "loaded" {
		return status
	}
	status.Running, status.Status = state["ActiveState"] == "active", state["SubState"]
	if started, err := time.Parse("Mon 2006-01-02 15:04:05 MST", state["ActiveEnterTimestamp"]); err == nil && status.Running {
		status.StartedAt = started.UTC().Format(time.RFC3339)
	}
	return status
}

func tunnelUnit(name string) string { return "bindnet-newt@" + name + ".service" }

// TunnelControl liga ou desliga a unidade de um tunel; name ja vem validado.
func TunnelControl(ctx context.Context, name string, action ...string) error {
	args := append(append([]string{"systemctl"}, action...), tunnelUnit(name))
	if output, err := hostCommand(ctx, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w", strings.TrimSpace(string(output)), err)
	}
	return nil
}

func TunnelState(ctx context.Context, name string) (bool, string, error) {
	state, err := unitState(ctx, tunnelUnit(name))
	return state["ActiveState"] == "active", state["SubState"], err
}

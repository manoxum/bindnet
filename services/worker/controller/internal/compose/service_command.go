package compose

import (
	"context"
	"os"
	"os/exec"
	"strings"

	"bindnet/worker/internal/compose/systemd"
)

// ServiceCommand prepara um programa dentro de um servico em execucao: o
// equivalente a "docker exec". container e o valor de ServiceContainerID.
func ServiceCommand(ctx context.Context, container string, env []string, args ...string) *exec.Cmd {
	if !systemd.Native {
		command := []string{"exec"}
		for _, pair := range env {
			command = append(command, "-e", pair)
		}
		return exec.CommandContext(ctx, "docker", append(append(command, container), args...)...)
	}
	// O PID e lido na hora: o servico pode ter reiniciado desde que container foi obtido.
	pid, err := systemd.PID(ctx, container)
	if err != nil {
		return failedCommand(ctx, err)
	}
	// O processo passa para o grupo do servico: um hotspot iniciado por aqui nao
	// pode morrer quando e o worker que reinicia.
	enter := []string{"-c", `echo $$ > "$0" && exec "$@"`, cgroupFile(pid), "nsenter", "-t", pid, "-m", "-n", "-r", "-w", "--"}
	command := exec.CommandContext(ctx, "sh", append(enter, args...)...)
	command.Env = append(systemd.Environment(container), env...)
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

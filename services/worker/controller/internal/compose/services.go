package compose

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"strings"

	"bindnet/worker/internal/compose/systemd"
)

func ServiceContainerRunning(service string) (string, bool, error) {
	containerID, err := ServiceContainerID(service)
	if err != nil || containerID == "" {
		return "", false, err
	}
	if systemd.Native {
		state, err := systemd.UnitState(context.Background(), containerID)
		return containerID, state["ActiveState"] == "active", err
	}
	output, err := exec.Command("docker", "inspect", "--format", "{{.State.Running}}", containerID).CombinedOutput()
	if err != nil {
		return containerID, false, fmt.Errorf("%s: %w", strings.TrimSpace(string(output)), err)
	}
	return containerID, strings.TrimSpace(string(output)) == "true", nil
}

func ServiceContainerID(service string) (string, error) {
	if systemd.Native {
		state, err := systemd.UnitState(context.Background(), systemd.UnitName(service))
		if err != nil || state["LoadState"] != "loaded" {
			return "", err
		}
		return systemd.UnitName(service), nil
	}
	output, err := exec.Command("docker", composeArgs("ps", "--all", "-q", service)...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s: %w", strings.TrimSpace(string(output)), err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		if line != "" {
			return line, nil
		}
	}
	return "", nil
}

// ResolveRunningIface traduz WIFI_INTERFACE (ex.: "wlp0s20f3") para a
// interface virtual que o create_ap realmente usa quando sobe em modo
// AP+estacao concorrente (ex.: "ap0") - list_clients() no create_ap so
// aceita a interface que ele mesmo esta rastreando; passar a fisica direto
// falha com "not used from create_ap instance" mesmo com clientes
// conectados de verdade. "create_ap --list-running" imprime
// "<pid> <iface-original> (<iface-real>)" quando os dois nomes divergem, ou
// so "<pid> <iface>" quando sao iguais (modo --no-virt) - nesse segundo
// caso ou se nada for encontrado, devolve a interface original sem
// alteracao.
func ResolveRunningIface(containerID, iface string) string {
	output, err := ServiceCommand(context.Background(), containerID, nil, "create_ap", "--list-running").CombinedOutput()
	if err != nil {
		return iface
	}
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 || fields[1] != iface {
			continue
		}
		if len(fields) >= 3 {
			return strings.Trim(fields[2], "()")
		}
		return iface
	}
	return iface
}

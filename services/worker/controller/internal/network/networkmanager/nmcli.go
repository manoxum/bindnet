package networkmanager

import (
	"os/exec"
	"strings"
)

func isDeviceNotFoundOutput(output []byte) bool {
	message := strings.ToLower(string(output))
	return strings.Contains(message, "device") && strings.Contains(message, "not found") ||
		strings.Contains(message, "dispositivo") && (strings.Contains(message, "não encontrado") || strings.Contains(message, "nao encontrado"))
}

func reloadNetworkManagerConfig() ([]byte, error) {
	return exec.Command("nmcli", "general", "reload", "conf").CombinedOutput()
}

func setDeviceManaged(iface string, managed bool) ([]byte, error) {
	value := "no"
	if managed {
		value = "yes"
	}
	return exec.Command("nmcli", "device", "set", iface, "managed", value).CombinedOutput()
}

// disconnectDevice desassocia a interface de qualquer rede Wi-Fi a que
// ela esteja conectada como cliente. Erro aqui e esperado/inofensivo
// quando a interface ja estava desconectada.
func disconnectDevice(iface string) ([]byte, error) {
	return exec.Command("nmcli", "device", "disconnect", iface).CombinedOutput()
}

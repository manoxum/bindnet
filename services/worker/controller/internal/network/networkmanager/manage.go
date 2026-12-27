package networkmanager

import (
	"fmt"
	"log"
	"os"
	"strings"
)

// ManageWifiInterface remove o drop-in e devolve a interface ao
// NetworkManager (que reconecta sozinho as redes salvas) no stop/recover.
// Idempotente: chamavel mesmo quando a placa nunca foi desgerenciada.
func ManageWifiInterface(iface string) error {
	return manageWifiInterface(iface, nmDropin, false)
}

// PrepareConcurrentWifiInterface preserva a placa fisica gerenciada, mas
// reserva ap0 para o create_ap ANTES de ela existir. Sem isso, o NM tenta
// levantar a virtual durante a troca de MAC e provoca RTNETLINK EBUSY.
func PrepareConcurrentWifiInterface(iface string) error {
	return manageWifiInterface(iface, nmDropin, true)
}

func manageWifiInterface(iface, dropin string, concurrent bool) error {
	if concurrent {
		if err := os.WriteFile(dropin, []byte("[keyfile]\nunmanaged-devices=interface-name:ap0\n"), 0644); err != nil {
			return fmt.Errorf("falha ao reservar ap0 no NetworkManager: %w", err)
		}
	} else if err := os.Remove(dropin); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("falha ao remover configuracao do NetworkManager: %w", err)
	}
	reloadOutput, reloadErr := reloadNetworkManagerConfig()
	if reloadErr != nil {
		if concurrent {
			return fmt.Errorf("falha ao reservar ap0 no NetworkManager: %w (%s)", reloadErr, reloadOutput)
		}
		log.Printf("[worker] aviso: 'nmcli general reload conf' falhou; tentando devolver %s mesmo assim: %v (%s)", iface, reloadErr, reloadOutput)
	}
	output, err := setDeviceManaged(iface, true)
	if err != nil {
		// Remover o drop-in ja devolve a interface ao estado gerenciado na
		// proxima vez que o NetworkManager a enxergar. Durante a parada do
		// hotspot a interface pode ainda estar sendo recriada pelo driver ou
		// o nome salvo no painel pode nao existir mais; nesse caso o nmcli
		// responde "Device ... not found". Nao transformar essa condicao
		// transitória/idempotente em 500: a configuracao persistente ja foi
		// corrigida e a proxima aparicao sera gerenciada normalmente.
		if !concurrent && isDeviceNotFoundOutput(output) {
			log.Printf("[worker] %s ainda nao aparece no NetworkManager; drop-in removido, sera gerenciada quando reaparecer (%s)", iface, strings.TrimSpace(string(output)))
			return nil
		}
		log.Printf("[worker] erro ao rodar 'nmcli device set %s managed yes': %v (%s)", iface, err, output)
		if reloadErr != nil {
			return fmt.Errorf("%s\n%s", strings.TrimSpace(string(reloadOutput)), strings.TrimSpace(string(output)))
		}
		return fmt.Errorf("%s", strings.TrimSpace(string(output)))
	}
	return nil
}

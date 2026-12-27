// Package networkmanager decide que placas o NetworkManager do host gere (nmcli e drop-ins).
package networkmanager

import (
	"fmt"
	"log"
	"os"
	"strings"
)

// nmDropin e o arquivo de configuracao que marca a interface Wi-Fi
// como nao-gerenciada pelo NetworkManager, para o hostapd assumir o
// controle dela durante o hotspot.
const nmDropin = "/etc/NetworkManager/conf.d/90-bindnet-hotspot-unmanaged.conf"

// UnmanageWifiInterface marca a interface fisica (e a virtual "ap0" que
// o create_ap cria) como nao-gerenciada pelo NetworkManager, para o
// hostapd poder assumir o controle dela.
func UnmanageWifiInterface(iface string) error {
	content := fmt.Sprintf("[keyfile]\nunmanaged-devices=interface-name:%s;interface-name:ap0\n", iface)
	if err := os.WriteFile(nmDropin, []byte(content), 0644); err != nil {
		log.Printf("[worker] erro ao escrever %s: %v", nmDropin, err)
		return err
	}
	reloadOutput, reloadErr := reloadNetworkManagerConfig()
	if reloadErr != nil {
		log.Printf("[worker] aviso: 'nmcli general reload conf' falhou; tentando aplicar estado runtime mesmo assim: %v (%s)", reloadErr, reloadOutput)
	}
	if output, err := setDeviceManaged(iface, false); err != nil {
		log.Printf("[worker] erro ao rodar 'nmcli device set %s managed no': %v (%s)", iface, err, output)
		if reloadErr != nil {
			return fmt.Errorf("%s\n%s", strings.TrimSpace(string(reloadOutput)), strings.TrimSpace(string(output)))
		}
		return fmt.Errorf("%s", strings.TrimSpace(string(output)))
	}
	// ap0 pode nao existir ainda; se existir, tambem fica fora do NetworkManager.
	_, _ = setDeviceManaged("ap0", false)
	// "managed no" so impede o NetworkManager de gerenciar a interface
	// dali pra frente - se ela ja estava associada como cliente a uma
	// rede Wi-Fi, a associacao continua ativa. Com a placa ainda
	// ocupada como estacao, o create_ap falha ao criar a interface AP
	// virtual em qualquer canal/banda ("RTNETLINK answers: Resource
	// busy"), porque o driver nao aceita uma segunda interface virtual
	// enquanto a fisica esta associada. Desconectar aqui garante que a
	// placa esteja livre antes do hotspot tentar assumi-la.
	if output, err := disconnectDevice(iface); err != nil {
		log.Printf("[worker] aviso: 'nmcli device disconnect %s' falhou (pode ja estar desconectado): %v (%s)", iface, err, output)
	}
	return nil
}

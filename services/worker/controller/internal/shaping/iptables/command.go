// Package iptables executa, le e valida regras de iptables para os pacotes de shaping.
package iptables

import (
	"fmt"
	"os/exec"
	"strings"
)

func Run(args ...string) error {
	output, err := exec.Command("iptables", append([]string{"-w"}, args...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w", strings.TrimSpace(string(output)), err)
	}
	return nil
}

func Check(args ...string) error {
	_, err := exec.Command("iptables", append([]string{"-w"}, args...)...).CombinedOutput()
	return err
}

// HotspotFilterChain e o chain de filter/FORWARD criado e populado
// pelo proprio hotspot (services/worker/hotspot/interfaces.sh,
// UPLINK_FILTER_CHAIN) com duas regras ACCEPT genericas (subnet do
// hotspot -> uplink, e RELATED,ESTABLISHED de volta). As regras de
// bloqueio por falta de credito sao inseridas NA FRENTE dessas duas
// (sempre -I ... 1) - senao a ACCEPT generica libera o pacote antes do
// nosso DROP ser avaliado, encerrando a travessia do chain.
const HotspotFilterChain = "BINDNET-HOTSPOT"

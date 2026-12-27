package snx

import (
	"fmt"
	"net/netip"
	"strings"

	"bindnet/worker/internal/vpnsteer/hostnet"
	"bindnet/worker/internal/vpnsteer/steer"
)

const (
	snxChain    = "BINDNET-SNX-FWD" // quem pode
	snxNetChain = "BINDNET-SNX-NET" // aonde
)

// snxRestoreInput so aceita AP -> redes internas e a volta das ligacoes abertas:
// da rede interna ninguem inicia ligacoes para os dispositivos. Os contentores que
// moram na mesma bridge ficam de fora, mesmo que uma rede interna os abranja.
func snxRestoreInput(p snxPlan, local map[netip.Prefix]string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "*filter\n:%s - [0:0]\n-F %s\n:%s - [0:0]\n-F %s\n", snxChain, snxChain, snxNetChain, snxNetChain)
	for _, ip := range p.clients {
		fmt.Fprintf(&b, "-A %s -i %s -s %s -o %s -j %s\n", snxChain, p.apIface, ip, p.bridge, snxNetChain)
	}
	for network, device := range local {
		if device == p.bridge {
			fmt.Fprintf(&b, "-A %s -d %s -j RETURN\n", snxNetChain, network)
		}
	}
	for _, network := range p.networks {
		fmt.Fprintf(&b, "-A %s -d %s -j ACCEPT\n", snxNetChain, network)
		fmt.Fprintf(&b, "-A %s -i %s -s %s -o %s -m conntrack --ctstate RELATED,ESTABLISHED -j ACCEPT\n", snxChain, p.bridge, network, p.apIface)
	}
	b.WriteString("COMMIT\n")
	return b.String()
}

func snxRemoveFirewall() {
	hostnet.RemoveJump("", "FORWARD", snxChain)
	for _, chain := range []string{snxChain, snxNetChain} {
		_, _ = hostnet.Run("", "iptables", "-w", "-F", chain)
	}
	for _, chain := range []string{snxChain, snxNetChain} {
		_, _ = hostnet.Run("", "iptables", "-w", "-X", chain)
	}
}

// snxJumpPlace e a posicao (0-based) do nosso salto: depois do gate do hotspot
// (credito, tempo e bloqueios decidem primeiro) e do da VPN, que exige o lugar
// logo a seguir ao gate.
func snxJumpPlace() (int, []string, error) {
	rules, err := hostnet.ChainRules("", "FORWARD")
	if err != nil {
		return 0, nil, err
	}
	gate := hostnet.JumpIndex(rules, hostnet.HotspotChain)
	if gate < 0 {
		return 0, nil, fmt.Errorf("o chain %s nao existe: hotspot desligado", hostnet.HotspotChain)
	}
	return max(gate, hostnet.JumpIndex(rules, steer.FwdChain)) + 1, rules, nil
}

func snxEnsureJump() error {
	at, rules, err := snxJumpPlace()
	if err != nil {
		snxRemoveFirewall() // sem o gate nao ha quem bloqueie
		return err
	}
	if at < len(rules) && strings.HasSuffix(rules[at], "-j "+snxChain) {
		return nil
	}
	hostnet.RemoveJump("", "FORWARD", snxChain)
	if at, _, err = snxJumpPlace(); err != nil {
		return err
	}
	return hostnet.InsertJump("", "FORWARD", at+1, snxChain)
}

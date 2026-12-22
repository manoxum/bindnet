package vpnsteer

import (
	"fmt"
	"os"
)

// apply aplica o estado desejado. Ordem: rotas e regras de origem primeiro
// (prohibit, suppress, lookup) e firewall depois, para nunca abrir uma janela em
// que um cliente na VPN tenha saida direta.
func apply(p plan) error {
	var err error
	if p.bridge, err = bridgeFor(p.gateway); err != nil {
		return err
	}
	// Respostas chegam pela bridge com origem publica: rp_filter "loose".
	_ = os.WriteFile("/proc/sys/net/ipv4/conf/"+p.bridge+"/rp_filter", []byte("2"), 0644)
	if err := syncRoutes(p); err != nil {
		return err
	}
	if err := syncRules(p.clients); err != nil {
		return err
	}
	if _, err := run(restoreInput(p), "iptables-restore", "--noflush", "-w"); err != nil {
		return fmt.Errorf("firewall VPN: %w", err)
	}
	if err := ensureFirstJump("", "FORWARD", killChain); err != nil {
		return err
	}
	if err := ensureFirstJump("nat", "PREROUTING", natChain); err != nil {
		return err
	}
	return ensureJumpAfterHotspot()
}

// teardown desfaz tudo (VPN desligada ou hotspot parado). Best-effort: com o
// hotspot parado as interfaces podem nem existir.
func teardown() {
	flushAllRules()
	removeJump("", "FORWARD", killChain)
	removeJump("", "FORWARD", fwdChain)
	removeJump("nat", "PREROUTING", natChain)
	for _, chain := range []string{killChain, fwdChain} {
		_, _ = run("", "iptables", "-w", "-F", chain)
		_, _ = run("", "iptables", "-w", "-X", chain)
	}
	_, _ = run("", "iptables", "-w", "-t", "nat", "-F", natChain)
	_, _ = run("", "iptables", "-w", "-t", "nat", "-X", natChain)
}

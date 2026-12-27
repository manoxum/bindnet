package steer

import (
	"fmt"
	"os"

	"bindnet/worker/internal/vpnsteer/hostnet"
)

// apply aplica o estado desejado. Ordem: rotas e regras de origem primeiro
// (prohibit, suppress, lookup) e firewall depois, para nunca abrir uma janela em
// que um cliente na VPN tenha saida direta.
func apply(p Plan) error {
	var err error
	if p.Bridge, err = hostnet.BridgeFor(p.gateway); err != nil {
		return err
	}
	// Respostas chegam pela bridge com origem publica: rp_filter "loose".
	_ = os.WriteFile("/proc/sys/net/ipv4/conf/"+p.Bridge+"/rp_filter", []byte("2"), 0644)
	if err := syncRoutes(p); err != nil {
		return err
	}
	if err := syncRules(p.clients); err != nil {
		return err
	}
	if _, err := hostnet.Run(RestoreInput(p), "iptables-restore", "--noflush", "-w"); err != nil {
		return fmt.Errorf("firewall VPN: %w", err)
	}
	if err := ensureFirstJump("", "FORWARD", killChain); err != nil {
		return err
	}
	if err := ensureFirstJump("nat", "PREROUTING", natChain); err != nil {
		return err
	}
	return EnsureJumpAfterHotspot()
}

// teardown desfaz tudo (VPN desligada ou hotspot parado). Best-effort: com o
// hotspot parado as interfaces podem nem existir.
func teardown() {
	flushAllRules()
	hostnet.RemoveJump("", "FORWARD", killChain)
	hostnet.RemoveJump("", "FORWARD", FwdChain)
	hostnet.RemoveJump("nat", "PREROUTING", natChain)
	for _, chain := range []string{killChain, FwdChain} {
		_, _ = hostnet.Run("", "iptables", "-w", "-F", chain)
		_, _ = hostnet.Run("", "iptables", "-w", "-X", chain)
	}
	_, _ = hostnet.Run("", "iptables", "-w", "-t", "nat", "-F", natChain)
	_, _ = hostnet.Run("", "iptables", "-w", "-t", "nat", "-X", natChain)
}

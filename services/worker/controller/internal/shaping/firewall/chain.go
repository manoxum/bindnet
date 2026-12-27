package firewall

import "bindnet/worker/internal/shaping/iptables"

// chainRule e uma regra a instalar num chain: o comentario (assinatura
// deterministica, usada para detectar mudanca) e os argumentos iptables
// completos apos "-A <chain>".
type chainRule struct {
	comment string
	args    []string
}

// syncChainRules reconstroi o chain so quando a assinatura ordenada de
// comentarios muda (caso comum a cada reconciliacao = no-op, so uma
// leitura). A ordem importa: o firewall casa a primeira regra.
func syncChainRules(chain string, rules []chainRule) error {
	_ = iptables.Run("-N", chain)
	desired := make([]string, len(rules))
	for i, rule := range rules {
		desired[i] = rule.comment
	}
	if iptables.EqualStringSlices(iptables.Comments(chain), desired) {
		return nil
	}
	if err := iptables.Run("-F", chain); err != nil {
		return err
	}
	for _, rule := range rules {
		if err := iptables.Run(append([]string{"-A", chain}, rule.args...)...); err != nil {
			return err
		}
	}
	return nil
}

func teardownFirewallZones() {
	iptables.DeleteByComment("", "FORWARD", fwWanJumpComment)
	iptables.DeleteByComment("", "INPUT", fwLocalJumpComment)
	_ = iptables.Run("-F", fwWanChain)
	_ = iptables.Run("-X", fwWanChain)
	_ = iptables.Run("-F", fwLocalChain)
	_ = iptables.Run("-X", fwLocalChain)
}

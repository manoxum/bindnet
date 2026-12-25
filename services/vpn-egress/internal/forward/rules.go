package forward

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

const (
	rulePriorityBase = 18000 // from <ip> lookup <tabela do slot>, +slot
	prohibitPriority = 18100 // from <ip> prohibit: sem tunel nao ha saida direta
	tableBase        = 0x5745
)

// Runner executa um comando; separado para os testes nao tocarem no kernel.
type Runner func(ctx context.Context, name string, args ...string) error

func execRunner(ctx context.Context, name string, args ...string) error {
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %s", name, strings.Join(args, " "), strings.TrimSpace(string(out)))
	}
	return nil
}

func lookupRule(op, ip string, slot int) []string {
	return []string{"-4", "rule", op, "from", ip + "/32", "priority", strconv.Itoa(rulePriorityBase + slot),
		"lookup", strconv.Itoa(tableBase + slot)}
}

func prohibitRule(op, ip string) []string {
	return []string{"-4", "rule", op, "from", ip + "/32", "priority", strconv.Itoa(prohibitPriority), "prohibit"}
}

// Ruleset e a firewall do encaminhamento: politica drop no forward, so passa
// eth*->tun* e mob*->tun* (celulares, ver pacote mobile), e as respostas, e NAT
// so na saida pelo tunel. Um celular nunca fala com este contentor.
const ruleset = `table inet bindnet_vpn_fwd {
 chain forward {
  type filter hook forward priority 0; policy drop;
  ct state established,related accept
  iifname "eth*" oifname "tun*" accept
  iifname "mob*" oifname "tun*" accept
 }
 chain input {
  type filter hook input priority 0; policy accept;
  iifname "mob*" drop
 }
}
table ip bindnet_vpn_nat {
 chain postrouting {
  type nat hook postrouting priority 100; policy accept;
  oifname "tun*" masquerade
 }
}
`

// InstallFirewall instala (de novo) as tabelas nft do encaminhamento.
func InstallFirewall(ctx context.Context) error {
	for _, table := range [][]string{{"inet", "bindnet_vpn_fwd"}, {"ip", "bindnet_vpn_nat"}} {
		if exec.CommandContext(ctx, "nft", "list", "table", table[0], table[1]).Run() == nil {
			if err := execRunner(ctx, "nft", "delete", "table", table[0], table[1]); err != nil {
				return err
			}
		}
	}
	cmd := exec.CommandContext(ctx, "nft", "-f", "-")
	cmd.Stdin = bytes.NewBufferString(ruleset)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("firewall de encaminhamento VPN: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

// Flush apaga todas as regras desta faixa (arranque limpo).
func Flush(ctx context.Context, run Runner) {
	for _, priority := range []int{prohibitPriority} {
		for run(ctx, "ip", "-4", "rule", "del", "priority", strconv.Itoa(priority)) == nil {
		}
	}
	for slot := 0; slot < 8; slot++ {
		for run(ctx, "ip", "-4", "rule", "del", "priority", strconv.Itoa(rulePriorityBase+slot)) == nil {
		}
	}
}

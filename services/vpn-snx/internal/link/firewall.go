package link

import (
	"fmt"
	"os/exec"
	"strings"
)

// Ruleset: so passa da bridge para o tunel e as respostas. A rede do outro lado
// nao abre ligacoes para ca nem fala com este contentor.
const ruleset = `table ip bindnet_snx
delete table ip bindnet_snx
table ip bindnet_snx {
 chain forward {
  type filter hook forward priority 0; policy drop;
  oifname "tun*" tcp flags syn / syn,rst tcp option maxseg size set rt mtu
  ct state established,related accept
  iifname "eth*" oifname "tun*" accept
 }
 chain input {
  type filter hook input priority 0; policy accept;
  ct state established,related accept
  iifname "tun*" drop
 }
 chain postrouting {
  type nat hook postrouting priority 100; policy accept;
  oifname "tun*" masquerade
 }
}
`

func InstallFirewall() error {
	cmd := exec.Command("nft", "-f", "-")
	cmd.Stdin = strings.NewReader(ruleset)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("firewall: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

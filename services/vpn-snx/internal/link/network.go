package link

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"os/exec"
	"slices"
	"strings"
	"time"
)

// Tunnel e o que o SNX abriu: a interface e as redes que o gateway da.
type Tunnel struct {
	Device   string
	Networks []string
	// Skipped sao rotas largas demais (toda a internet): nao se encaminham.
	Skipped []string
}

const (
	// widest: uma rota maior do que um /8 e "todo o trafego", que este tunel nao leva.
	widest      = 8
	maxNetworks = 256
)

type route struct {
	Destination string `json:"dst"`
	Device      string `json:"dev"`
	Type        string `json:"type"`
}

// readTunnel le as rotas do contentor. nil = nao ha tunel.
func readTunnel(ctx context.Context) *Tunnel {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ip", "-4", "-j", "route", "show").Output()
	if err != nil {
		return nil
	}
	var routes []route
	if json.Unmarshal(out, &routes) != nil {
		return nil
	}
	return tunnelFrom(routes)
}

func tunnelFrom(routes []route) *Tunnel {
	var found *Tunnel
	for _, item := range routes {
		if !strings.HasPrefix(item.Device, "tun") {
			continue
		}
		if found == nil {
			found = &Tunnel{Device: item.Device}
		}
		prefix, err := parse(item.Destination)
		if err != nil || prefix.Bits() < widest {
			found.Skipped = append(found.Skipped, item.Destination)
			continue
		}
		if len(found.Networks) < maxNetworks {
			found.Networks = append(found.Networks, prefix.Masked().String())
		}
	}
	if found != nil {
		slices.Sort(found.Networks)
		found.Networks = slices.Compact(found.Networks)
	}
	return found
}

func parse(text string) (netip.Prefix, error) {
	if text == "default" {
		text = "0.0.0.0/0"
	}
	if !strings.Contains(text, "/") {
		text += "/32"
	}
	return netip.ParsePrefix(text)
}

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

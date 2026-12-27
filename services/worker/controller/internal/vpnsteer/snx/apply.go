package snx

import (
	"fmt"
	"net/netip"
	"os"
	"sort"
	"strconv"

	"bindnet/worker/internal/vpnsteer/hostnet"
)

// snxApply poe rotas, regras de origem e, so se ha clientes, o firewall. O acesso
// deste computador fica pronto antes e nao depende do hotspot.
func snxApply(p snxPlan, iface string, resolveAP func(string) (string, error)) ([]Conflict, error) {
	var err error
	if p.bridge, err = hostnet.BridgeFor(p.gateway); err != nil {
		return nil, err
	}
	_ = os.WriteFile("/proc/sys/net/ipv4/conf/"+p.bridge+"/rp_filter", []byte("2"), 0644)
	if err := snxSyncRoutes(p); err != nil {
		return nil, err
	}
	if err := snxSyncRules(snxRules(p)); err != nil {
		return nil, err
	}
	out, err := hostnet.Run("", "ip", "-4", "route", "show", "table", "main")
	if err != nil {
		return nil, err
	}
	local := parseRoutes(out)
	if len(p.clients) == 0 {
		snxRemoveFirewall()
		return snxConflicts(p.networks, local), nil
	}
	if p.apIface, err = resolveAP(iface); err != nil {
		return nil, err
	}
	if _, err := hostnet.Run(snxRestoreInput(p, local), "iptables-restore", "--noflush", "-w"); err != nil {
		return nil, fmt.Errorf("firewall SNX: %w", err)
	}
	return snxConflicts(p.networks, local), snxEnsureJump()
}

func snxTeardown() {
	_ = snxSyncRules(nil)
	_, _ = hostnet.Run("", "ip", "-4", "route", "flush", "table", strconv.Itoa(snxTable))
	snxRemoveFirewall()
}

func snxConflicts(networks []netip.Prefix, routes map[netip.Prefix]string) []Conflict {
	conflicts := []Conflict{}
	for local, device := range routes {
		for _, network := range networks {
			if local.Overlaps(network) {
				conflicts = append(conflicts, Conflict{Network: network.String(), Local: local.String(), Device: device})
			}
		}
	}
	sort.Slice(conflicts, func(i, j int) bool {
		return conflicts[i].Network+conflicts[i].Local < conflicts[j].Network+conflicts[j].Local
	})
	return conflicts
}

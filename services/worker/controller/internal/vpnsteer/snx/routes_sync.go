package snx

import (
	"net/netip"
	"strconv"
	"strings"

	"bindnet/worker/internal/vpnsteer/hostnet"
)

func snxSyncRoutes(p snxPlan) error {
	table := strconv.Itoa(snxTable)
	want := map[netip.Prefix]bool{}
	for _, network := range p.networks {
		want[network] = true
		if _, err := hostnet.Run("", "ip", "-4", "route", "replace", network.String(), "via", p.gateway.String(), "dev", p.bridge, "table", table); err != nil {
			return err
		}
	}
	out, _ := hostnet.Run("", "ip", "-4", "route", "show", "table", table)
	for network := range parseRoutes(out) {
		if !want[network] {
			_, _ = hostnet.Run("", "ip", "-4", "route", "del", network.String(), "table", table)
		}
	}
	return nil
}

// parseRoutes le "ip route show": rede -> interface, sem a rota padrao.
func parseRoutes(output string) map[netip.Prefix]string {
	routes := map[netip.Prefix]string{}
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		network, err := netip.ParsePrefix(fields[0])
		if err != nil {
			ip, err := netip.ParseAddr(fields[0])
			if err != nil {
				continue
			}
			network = netip.PrefixFrom(ip, ip.BitLen())
		}
		routes[network] = ""
		for i := 1; i+1 < len(fields); i++ {
			if fields[i] == "dev" {
				routes[network] = fields[i+1]
			}
		}
	}
	return routes
}

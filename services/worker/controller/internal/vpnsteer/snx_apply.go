package vpnsteer

import (
	"fmt"
	"net/netip"
	"os"
	"sort"
	"strconv"
	"strings"
)

const (
	// Antes das regras da VPN dos clientes (16990+): as redes internas vao pela
	// SNX mesmo para quem tem a internet noutro tunel.
	snxSuppressPrio = 16980 // rotas especificas deste computador (LAN, docker) vencem
	snxLookupPrio   = 16981
	snxTable        = 1910
)

// snxApply poe rotas, regras de origem e, so se ha clientes, o firewall. O acesso
// deste computador fica pronto antes e nao depende do hotspot.
func snxApply(p snxPlan, iface string, resolveAP func(string) (string, error)) ([]Conflict, error) {
	var err error
	if p.bridge, err = bridgeFor(p.gateway); err != nil {
		return nil, err
	}
	_ = os.WriteFile("/proc/sys/net/ipv4/conf/"+p.bridge+"/rp_filter", []byte("2"), 0644)
	if err := snxSyncRoutes(p); err != nil {
		return nil, err
	}
	if err := snxSyncRules(snxRules(p)); err != nil {
		return nil, err
	}
	out, err := run("", "ip", "-4", "route", "show", "table", "main")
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
	if _, err := run(snxRestoreInput(p, local), "iptables-restore", "--noflush", "-w"); err != nil {
		return nil, fmt.Errorf("firewall SNX: %w", err)
	}
	return snxConflicts(p.networks, local), snxEnsureJump()
}

func snxTeardown() {
	_ = snxSyncRules(nil)
	_, _ = run("", "ip", "-4", "route", "flush", "table", strconv.Itoa(snxTable))
	snxRemoveFirewall()
}

// snxRules devolve as regras no mesmo formato em que "ip rule show" as escreve.
func snxRules(p snxPlan) map[string]bool {
	sources := make([]string, 0, len(p.clients)+1)
	for _, ip := range p.clients {
		sources = append(sources, "from "+ip)
	}
	if p.host {
		sources = append(sources, "from all iif lo") // trafego gerado neste computador
	}
	rules := map[string]bool{}
	for _, source := range sources {
		rules[fmt.Sprintf("%d %s lookup main suppress_prefixlength 0", snxSuppressPrio, source)] = true
		rules[fmt.Sprintf("%d %s lookup %d", snxLookupPrio, source, snxTable)] = true
	}
	return rules
}

func snxSyncRules(want map[string]bool) error {
	out, err := run("", "ip", "-4", "rule", "show")
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		prio, rest, _ := strings.Cut(line, ":")
		if prio == strconv.Itoa(snxSuppressPrio) || prio == strconv.Itoa(snxLookupPrio) {
			have[prio+" "+strings.Join(strings.Fields(rest), " ")] = true
		}
	}
	change := func(op, rule string) error {
		fields := strings.Fields(rule)
		_, err := run("", "ip", append([]string{"-4", "rule", op, "priority", fields[0]}, fields[1:]...)...)
		return err
	}
	// "suppress" entra primeiro e sai por ultimo: a rede local nunca vai para o tunel.
	for _, rule := range missing(want, have) {
		if err := change("add", rule); err != nil {
			return err
		}
	}
	stale := missing(have, want)
	for i := len(stale) - 1; i >= 0; i-- {
		_ = change("del", stale[i])
	}
	return nil
}

// missing devolve, por ordem, o que esta em a e nao em b.
func missing(a, b map[string]bool) []string {
	var out []string
	for key := range a {
		if !b[key] {
			out = append(out, key)
		}
	}
	sort.Strings(out)
	return out
}

func snxSyncRoutes(p snxPlan) error {
	table := strconv.Itoa(snxTable)
	want := map[netip.Prefix]bool{}
	for _, network := range p.networks {
		want[network] = true
		if _, err := run("", "ip", "-4", "route", "replace", network.String(), "via", p.gateway.String(), "dev", p.bridge, "table", table); err != nil {
			return err
		}
	}
	out, _ := run("", "ip", "-4", "route", "show", "table", table)
	for network := range parseRoutes(out) {
		if !want[network] {
			_, _ = run("", "ip", "-4", "route", "del", network.String(), "table", table)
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

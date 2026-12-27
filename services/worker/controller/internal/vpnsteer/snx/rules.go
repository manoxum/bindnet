package snx

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"bindnet/worker/internal/vpnsteer/hostnet"
)

const (
	// Antes das regras da VPN dos clientes (16990+): as redes internas vao pela
	// SNX mesmo para quem tem a internet noutro tunel.
	snxSuppressPrio = 16980 // rotas especificas deste computador (LAN, docker) vencem
	snxLookupPrio   = 16981
	snxTable        = 1910
)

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
	out, err := hostnet.Run("", "ip", "-4", "rule", "show")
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
		_, err := hostnet.Run("", "ip", append([]string{"-4", "rule", op, "priority", fields[0]}, fields[1:]...)...)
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

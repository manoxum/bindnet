package steer

import (
	"strconv"

	"bindnet/worker/internal/vpnsteer/hostnet"
)

// syncRules adiciona primeiro (prohibit, suppress, lookup) e so depois apaga
// (lookup, suppress, prohibit). Clientes que saem da politica perdem as regras
// e voltam ao caminho normal.
func syncRules(clients []Client) error {
	out, err := hostnet.Run("", "ip", "-4", "rule", "show")
	if err != nil {
		return err
	}
	have, want := parseRules(out), desiredRules(clients)
	var adds, dels []string
	for key := range want {
		if !have[key] {
			adds = append(adds, key)
		}
	}
	for key := range have {
		if !want[key] {
			dels = append(dels, key)
		}
	}
	for r := 0; r <= 2; r++ {
		for _, key := range adds {
			if rank(key) == r {
				if _, err := hostnet.Run("", "ip", ruleArgs("add", key)...); err != nil {
					return err
				}
			}
		}
	}
	for r := 2; r >= 0; r-- {
		for _, key := range dels {
			if rank(key) == r {
				_, _ = hostnet.Run("", "ip", ruleArgs("del", key)...)
			}
		}
	}
	return nil
}

// syncRoutes garante a rota padrao via vpn-egress nas tabelas dos slots em uso
// e limpa as dos slots sem clientes.
func syncRoutes(p Plan) error {
	used := map[int]bool{}
	for _, c := range p.clients {
		if c.Slot >= 0 {
			used[c.Slot] = true
		}
	}
	for slot := 0; slot <= maxSlot; slot++ {
		table := strconv.Itoa(tableBase + slot)
		if !used[slot] {
			_, _ = hostnet.Run("", "ip", "-4", "route", "flush", "table", table)
			continue
		}
		if _, err := hostnet.Run("", "ip", "-4", "route", "replace", "default", "via", p.gateway.String(), "dev", p.Bridge, "table", table); err != nil {
			return err
		}
	}
	return nil
}

func flushAllRules() {
	out, err := hostnet.Run("", "ip", "-4", "rule", "show")
	if err == nil {
		have := parseRules(out)
		for r := 2; r >= 0; r-- {
			for key := range have {
				if rank(key) == r {
					_, _ = hostnet.Run("", "ip", ruleArgs("del", key)...)
				}
			}
		}
	}
	for slot := 0; slot <= maxSlot; slot++ {
		_, _ = hostnet.Run("", "ip", "-4", "route", "flush", "table", strconv.Itoa(tableBase+slot))
	}
}

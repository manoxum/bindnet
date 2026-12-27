package steer

import (
	"fmt"
	"net/netip"
	"strconv"
	"strings"
)

const (
	suppressPrio = 16990 // from <ip> lookup main suppress_prefixlength 0: rotas especificas (LAN, docker) vencem a VPN
	lookupBase   = 17000 // from <ip> lookup <tabela>, +slot
	prohibitPrio = 17100 // from <ip> prohibit: sem o vpn-egress nao ha saida direta
	tableBase    = 1900  // tabela do slot = tableBase+slot
	maxSlot      = 7
)

// ruleKey identifica uma regra nossa: "<ip> <prioridade>" (+ tabela).
type ruleSet map[string]bool

func lookupKey(ip string, slot int) string { return fmt.Sprintf("%s lookup %d", ip, slot) }

func prohibitKey(ip string) string { return ip + " prohibit" }

func suppressKey(ip string) string { return ip + " suppress" }

func desiredRules(clients []Client) ruleSet {
	set := ruleSet{}
	for _, c := range clients {
		set[prohibitKey(c.IP)] = true
		set[suppressKey(c.IP)] = true
		if c.Slot >= 0 {
			set[lookupKey(c.IP, c.Slot)] = true
		}
	}
	return set
}

// parseRules le "ip -4 rule show" e devolve so as regras da nossa faixa.
// Linha: "17000:\tfrom 10.91.2.5 lookup 1900".
func parseRules(output string) ruleSet {
	set := ruleSet{}
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 || fields[1] != "from" {
			continue
		}
		prio, err := strconv.Atoi(strings.TrimSuffix(fields[0], ":"))
		if err != nil || prio < suppressPrio || prio > prohibitPrio {
			continue
		}
		ip := strings.TrimSuffix(fields[2], "/32")
		if _, err := netip.ParseAddr(ip); err != nil { // "all" ou prefixo: regra de outro dono
			continue
		}
		switch {
		case prio == suppressPrio && fields[3] == "lookup" && len(fields) > 5 && fields[4] == "main" && fields[5] == "suppress_prefixlength":
			set[suppressKey(ip)] = true
		case prio == prohibitPrio && fields[3] == "prohibit":
			set[prohibitKey(ip)] = true
		case prio >= lookupBase && prio < prohibitPrio && fields[3] == "lookup" && len(fields) > 4:
			if table, err := strconv.Atoi(fields[4]); err == nil && table-tableBase == prio-lookupBase {
				set[lookupKey(ip, table-tableBase)] = true
			}
		}
	}
	return set
}

func ruleArgs(op, key string) []string {
	f := strings.Fields(key)
	ip := f[0] + "/32"
	if f[1] == "suppress" {
		return []string{"-4", "rule", op, "from", ip, "priority", strconv.Itoa(suppressPrio), "lookup", "main", "suppress_prefixlength", "0"}
	}
	if f[1] == "prohibit" {
		return []string{"-4", "rule", op, "from", ip, "priority", strconv.Itoa(prohibitPrio), "prohibit"}
	}
	slot, _ := strconv.Atoi(f[2])
	return []string{"-4", "rule", op, "from", ip, "priority", strconv.Itoa(lookupBase + slot), "lookup", strconv.Itoa(tableBase + slot)}
}

// rank ordena as regras: na adicao prohibit(0) -> suppress(1) -> lookup(2); na
// remocao, ao contrario. Assim nunca ha um instante com saida direta.
func rank(key string) int {
	switch {
	case strings.HasSuffix(key, " prohibit"):
		return 0
	case strings.HasSuffix(key, " suppress"):
		return 1
	}
	return 2
}

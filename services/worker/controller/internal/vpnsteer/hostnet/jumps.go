package hostnet

import (
	"fmt"
	"strings"
)

const (
	jumpComment = "bn-vpn-jump"
	// HotspotChain e o gate do hotspot (credito/bloqueios), criado por
	// services/worker/hotspot/uplink.sh; o nosso ACCEPT tem de vir depois dele.
	HotspotChain = "BINDNET-HOTSPOT"
)

func tableArgs(table string) []string {
	if table == "" {
		return []string{"-w"}
	}
	return []string{"-w", "-t", table}
}

// ChainRules devolve as regras "-A <parent> ..." pela ordem do chain.
func ChainRules(table, parent string) ([]string, error) {
	out, err := Run("", "iptables", append(tableArgs(table), "-S", parent)...)
	if err != nil {
		return nil, err
	}
	var rules []string
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "-A "+parent+" ") {
			rules = append(rules, line)
		}
	}
	return rules, nil
}

// JumpIndex acha (0-based) a primeira regra que salta para chain, ou -1.
func JumpIndex(rules []string, chain string) int {
	for i, line := range rules {
		if strings.HasSuffix(line, "-j "+chain) {
			return i
		}
	}
	return -1
}

func InsertJump(table, parent string, pos int, chain string) error {
	args := append(tableArgs(table), "-I", parent, fmt.Sprint(pos))
	_, err := Run("", "iptables", append(args, "-m", "comment", "--comment", jumpComment, "-j", chain)...)
	return err
}

func RemoveJump(table, parent, chain string) {
	for i := 0; i < 8; i++ {
		args := append(tableArgs(table), "-D", parent, "-m", "comment", "--comment", jumpComment, "-j", chain)
		if _, err := Run("", "iptables", args...); err != nil {
			return
		}
	}
}

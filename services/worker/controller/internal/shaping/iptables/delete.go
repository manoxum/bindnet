package iptables

import (
	"os/exec"
	"strings"
)

// DeleteByComment apaga, em loop, toda regra do chain informado
// que contenha o comentario dado - mesmo padrao de
// remove_iptables_jump em interfaces.sh (repete ate o -D falhar). table
// vazia = tabela default (filter), usado pelo bloqueio de trafego por
// credito em BINDNET-HOTSPOT (ver pacote trafficblock); table "mangle" e
// usado pelo shaping (ver pacote bandwidth).
func DeleteByComment(table, chain, comment string) {
	listArgs := listChainArgs(table, chain)
	output, err := exec.Command("iptables", listArgs...).CombinedOutput()
	if err != nil {
		return
	}
	for {
		lineNumber := findRuleLineByComment(string(output), comment)
		if lineNumber == "" {
			return
		}
		deleteArgs := deleteRuleArgs(table, chain, lineNumber)
		if err := Run(deleteArgs...); err != nil {
			return
		}
		output, err = exec.Command("iptables", listArgs...).CombinedOutput()
		if err != nil {
			return
		}
	}
}

func listChainArgs(table, chain string) []string {
	args := []string{"-w"}
	if table != "" {
		args = append(args, "-t", table)
	}
	return append(args, "-L", chain, "--line-numbers", "-n")
}

func deleteRuleArgs(table, chain, lineNumber string) []string {
	var args []string
	if table != "" {
		args = append(args, "-t", table)
	}
	return append(args, "-D", chain, lineNumber)
}

func findRuleLineByComment(listing, comment string) string {
	for _, line := range strings.Split(listing, "\n") {
		if strings.Contains(line, "/* "+comment+" */") {
			fields := strings.Fields(line)
			if len(fields) > 0 {
				return fields[0]
			}
		}
	}
	return ""
}

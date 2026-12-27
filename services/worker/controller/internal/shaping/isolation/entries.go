package isolation

import (
	"strconv"
	"strings"
)

// isolationChain e o chain de filter/FORWARD da zona 'clients' do
// firewall: so ve o trafego hairpin cliente->cliente (-i ap -o ap, ver
// o jump em ensureIsolationJump) - o caminho cliente->internet
// (-o uplink) e o trafego para o proprio gateway (INPUT) nunca passam
// por aqui. Estrutura: RELATED,ESTABLISHED no topo, as entradas de
// firewall na ordem que o backend calculou (mais especifico primeiro,
// ver hotspot_isolation_policy.go) e um DROP no fim - default deny.
const isolationChain = "BINDNET-ISOLATION"

const (
	isolationJumpComment        = "bn-iso-jump"
	isolationEstablishedComment = "bniso:established"
	isolationDropComment        = "bniso:drop"
)

// isolationEntryComment codifica o conteudo completo de uma entrada (e
// sua posicao) num comentario deterministico - e a assinatura que
// syncIsolationChain compara para decidir se o chain ja esta no estado
// desejado sem precisar reconstruir.
func isolationEntryComment(index int, pair isolationPairPayload) string {
	ports := pair.DstPorts
	if ports == "" {
		ports = "any"
	}
	return strings.Join([]string{
		"bniso", strconv.Itoa(index), pair.Action, pair.Protocol, ports,
		strings.ReplaceAll(pair.MAC, ":", ""), pair.IP,
	}, "-")
}

// isolationEntryArgs monta os argumentos iptables de uma entrada:
// casa por MAC de origem + IP de destino, opcionalmente protocolo e
// portas de destino, com alvo ACCEPT (allow) ou DROP (deny).
func isolationEntryArgs(index int, pair isolationPairPayload) []string {
	args := []string{"-A", isolationChain, "-m", "mac", "--mac-source", pair.MAC, "-d", pair.IP}
	if pair.Protocol != "" && pair.Protocol != "any" {
		args = append(args, "-p", pair.Protocol)
		if pair.DstPorts != "" {
			args = append(args, "-m", "multiport", "--dports", pair.DstPorts)
		}
	}
	target := "ACCEPT"
	if pair.Action == "deny" {
		target = "DROP"
	}
	return append(args, "-m", "comment", "--comment", isolationEntryComment(index, pair), "-j", target)
}

// desiredIsolationComments e a assinatura ordenada do chain no estado
// desejado (established + entradas + drop) - comparada com a atual.
func desiredIsolationComments(pairs []isolationPairPayload) []string {
	comments := make([]string, 0, len(pairs)+2)
	comments = append(comments, isolationEstablishedComment)
	for index, pair := range pairs {
		comments = append(comments, isolationEntryComment(index, pair))
	}
	return append(comments, isolationDropComment)
}

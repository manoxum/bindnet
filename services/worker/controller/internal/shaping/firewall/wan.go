package firewall

import (
	"strings"

	"bindnet/worker/internal/shaping/iptables"
)

// Zona wan (cliente->internet). O chain BINDNET-FW-WAN e avaliado no
// FORWARD para o trafego -i ap -o uplink e usa RETURN para "permitir"
// (deixa o pacote seguir para BINDNET-HOTSPOT, onde ainda passam o
// bloqueio por credito e o MASQUERADE) e DROP para "bloquear". Por isso
// o jump precisa ficar ACIMA do jump de BINDNET-HOTSPOT no FORWARD:
// senao o ACCEPT generico do hotspot liberaria o pacote antes das
// nossas regras de bloqueio serem avaliadas.
const fwWanJumpComment = "bn-fw-wan-jump"

func syncWanChain(apIface, uplinkIface, policy string, rules []firewallZonePayload) error {
	// Cria o chain ANTES de inserir o jump: apos um restart do worker os
	// chains somem (sao runtime), e inserir "-j BINDNET-FW-WAN" antes de
	// o chain existir falha com "Chain does not exist", quebrando o apply
	// do firewall a cada ciclo.
	_ = iptables.Run("-N", fwWanChain)
	if err := ensureWanJumpAboveHotspot(apIface, uplinkIface); err != nil {
		return err
	}
	return syncChainRules(fwWanChain, buildWanChainRules(policy, rules))
}

// buildWanChainRules monta, em ordem: RETURN para conexoes ja
// estabelecidas, uma entrada por regra (RETURN=permitir, DROP=bloquear)
// e a politica padrao no fim (RETURN se allow, DROP se deny).
func buildWanChainRules(policy string, rules []firewallZonePayload) []chainRule {
	out := []chainRule{{
		comment: "bn-fw-wan-est",
		args: []string{
			"-m", "conntrack", "--ctstate", "RELATED,ESTABLISHED",
			"-m", "comment", "--comment", "bn-fw-wan-est", "-j", "RETURN",
		},
	}}
	for index, rule := range rules {
		out = append(out, zoneChainRule(fwWanChain, index, rule, wanTarget(rule.Action), true))
	}
	defaultTarget := "RETURN"
	if policy == "deny" {
		defaultTarget = "DROP"
	}
	return append(out, chainRule{
		comment: "bn-fw-wan-default",
		args:    []string{"-m", "comment", "--comment", "bn-fw-wan-default", "-j", defaultTarget},
	})
}

func wanTarget(action string) string {
	if action == "deny" {
		return "DROP"
	}
	return "RETURN"
}

// ensureWanJumpAboveHotspot garante o jump do chain wan no FORWARD e,
// crucialmente, acima do jump de BINDNET-HOTSPOT. So mexe quando esta
// ausente ou abaixo do hotspot (esteve-vel no regime normal).
func ensureWanJumpAboveHotspot(apIface, uplinkIface string) error {
	wanIdx, hotspotIdx := forwardJumpPositions()
	if wanIdx >= 0 && (hotspotIdx < 0 || wanIdx < hotspotIdx) {
		return nil
	}
	iptables.DeleteByComment("", "FORWARD", fwWanJumpComment)
	return iptables.Run(
		"-I", "FORWARD", "1",
		"-i", apIface, "-o", uplinkIface,
		"-m", "comment", "--comment", fwWanJumpComment, "-j", fwWanChain,
	)
}

// forwardJumpPositions devolve os indices (ordem em "iptables -S
// FORWARD") do nosso jump wan e do jump de BINDNET-HOTSPOT, ou -1 se
// ausentes.
func forwardJumpPositions() (wanIdx, hotspotIdx int) {
	wanIdx, hotspotIdx = -1, -1
	for index, line := range strings.Split(iptables.Listing("FORWARD"), "\n") {
		if strings.Contains(line, fwWanJumpComment) {
			wanIdx = index
		}
		if strings.Contains(line, "-j "+iptables.HotspotFilterChain) {
			hotspotIdx = index
		}
	}
	return wanIdx, hotspotIdx
}

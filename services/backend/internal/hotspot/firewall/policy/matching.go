package policy

import (
	"sort"

	"bindnet/backend/internal/hotspot/store/commstore"
)

type applicableRule struct {
	endpointSpec int
	l4Spec       int
	action       string
	protocol     string
	dstPorts     string
}

func endpointSpecificity(kind string) int {
	switch kind {
	case commstore.CommEndpointDevice:
		return 2
	case commstore.CommEndpointProfile:
		return 1
	default:
		return 0
	}
}

func endpointMatches(kind string, ref *string, mac, profileID string) bool {
	switch kind {
	case commstore.CommEndpointDevice:
		return ref != nil && *ref == mac
	case commstore.CommEndpointProfile:
		return ref != nil && *ref == profileID
	case commstore.CommEndpointAny:
		return true
	default:
		return false
	}
}

// l4Specificity pontua o quao especifico e o casamento L4 de uma regra:
// protocolo concreto conta, portas contam - para uma regra "tcp 443"
// sobrepor uma "any" mesmo com a mesma especificidade de ponta.
func l4Specificity(protocol, dstPorts string) int {
	score := 0
	if protocol != "" && protocol != commstore.CommProtocolAny {
		score++
	}
	if dstPorts != "" {
		score++
	}
	return score
}

func ruleAppliesToPair(rule commstore.CommRule, srcMAC, srcProfile, dstMAC, dstProfile string) bool {
	forward := endpointMatches(rule.SourceKind, &rule.SourceRef, srcMAC, srcProfile) &&
		endpointMatches(rule.TargetKind, rule.TargetRef, dstMAC, dstProfile)
	if forward {
		return true
	}
	if rule.Direction == commstore.CommDirectionBoth {
		return endpointMatches(rule.SourceKind, &rule.SourceRef, dstMAC, dstProfile) &&
			endpointMatches(rule.TargetKind, rule.TargetRef, srcMAC, srcProfile)
	}
	return false
}

// applicableRulesForPair reune as regras da zona clients que casam com o
// par (mais o allow implicito do perfil interno) e as ordena como o
// firewall avalia: ponta mais especifica primeiro, L4 mais especifico
// primeiro, bloquear antes de permitir em empate.
func applicableRulesForPair(srcMAC, dstMAC string, profileOf map[string]string, internalAllow map[string]bool, rules []commstore.CommRule) []applicableRule {
	srcProfile := profileOf[srcMAC]
	dstProfile := profileOf[dstMAC]

	var entries []applicableRule
	if srcProfile != "" && srcProfile == dstProfile && internalAllow[srcProfile] {
		entries = append(entries, applicableRule{endpointSpec: 2, action: commstore.CommActionAllow, protocol: commstore.CommProtocolAny})
	}
	for _, rule := range rules {
		if !rule.Enabled || rule.Zone != commstore.CommZoneClients {
			continue
		}
		if !ruleAppliesToPair(rule, srcMAC, srcProfile, dstMAC, dstProfile) {
			continue
		}
		ports := ""
		if rule.DstPorts != nil {
			ports = *rule.DstPorts
		}
		entries = append(entries, applicableRule{
			endpointSpec: endpointSpecificity(rule.SourceKind) + endpointSpecificity(rule.TargetKind),
			l4Spec:       l4Specificity(rule.Protocol, ports),
			action:       rule.Action,
			protocol:     rule.Protocol,
			dstPorts:     ports,
		})
	}

	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].endpointSpec != entries[j].endpointSpec {
			return entries[i].endpointSpec > entries[j].endpointSpec
		}
		if entries[i].l4Spec != entries[j].l4Spec {
			return entries[i].l4Spec > entries[j].l4Spec
		}
		// Empate total: bloquear antes de permitir (deny vence).
		return entries[i].action == commstore.CommActionDeny && entries[j].action == commstore.CommActionAllow
	})
	return entries
}

func hasAllow(entries []applicableRule) bool {
	for _, entry := range entries {
		if entry.action == commstore.CommActionAllow {
			return true
		}
	}
	return false
}

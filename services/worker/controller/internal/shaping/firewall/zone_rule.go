package firewall

import (
	"strconv"
	"strings"
)

// zoneChainRule monta a entrada iptables de uma regra de zona (wan ou
// local): casa MAC de origem (quando houver), protocolo/portas e, na
// wan, host de destino; com o alvo ja resolvido pela zona.
func zoneChainRule(chain string, index int, rule firewallZonePayload, target string, withHost bool) chainRule {
	comment := zoneRuleComment(chain, index, rule)
	args := []string{}
	if rule.MAC != "" {
		args = append(args, "-m", "mac", "--mac-source", rule.MAC)
	}
	if withHost && rule.DstHost != "" {
		args = append(args, "-d", rule.DstHost)
	}
	if rule.Protocol != "" && rule.Protocol != "any" {
		args = append(args, "-p", rule.Protocol)
		if rule.DstPorts != "" {
			args = append(args, "-m", "multiport", "--dports", rule.DstPorts)
		}
	}
	return chainRule{comment: comment, args: append(args, "-m", "comment", "--comment", comment, "-j", target)}
}

func zoneRuleComment(chain string, index int, rule firewallZonePayload) string {
	ports := rule.DstPorts
	if ports == "" {
		ports = "any"
	}
	host := rule.DstHost
	if host == "" {
		host = "any"
	}
	mac := rule.MAC
	if mac == "" {
		mac = "all"
	}
	return strings.Join([]string{
		strings.ToLower(chain), strconv.Itoa(index), rule.Action, rule.Protocol, ports, host,
		strings.ReplaceAll(mac, ":", ""),
	}, "-")
}

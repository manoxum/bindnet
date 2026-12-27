package firewall

import (
	"fmt"
	"net"

	"bindnet/worker/internal/network"
	"bindnet/worker/internal/shaping/iptables"
)

func isValidPolicy(policy string) bool { return policy == "allow" || policy == "deny" }

// sanitizeZoneRules normaliza/valida cada regra (MAC, protocolo, portas,
// host). allowHost=true so na zona wan (destino externo).
func sanitizeZoneRules(rules []firewallZonePayload, allowHost bool) ([]firewallZonePayload, error) {
	out := make([]firewallZonePayload, 0, len(rules))
	for _, rule := range rules {
		if rule.MAC != "" {
			mac, err := network.NormalizeMAC(rule.MAC)
			if err != nil {
				return nil, fmt.Errorf("mac invalido: %s", rule.MAC)
			}
			rule.MAC = mac
		}
		if !iptables.IsValidProtocol(rule.Protocol) {
			return nil, fmt.Errorf("protocolo invalido: %s", rule.Protocol)
		}
		if rule.DstPorts != "" && !iptables.IsValidPortList(rule.DstPorts) {
			return nil, fmt.Errorf("portas invalidas: %s", rule.DstPorts)
		}
		if rule.DstHost != "" {
			if !allowHost || !isValidHostOrCIDR(rule.DstHost) {
				return nil, fmt.Errorf("host de destino invalido: %s", rule.DstHost)
			}
		}
		if rule.Action != "allow" && rule.Action != "deny" {
			return nil, fmt.Errorf("acao invalida: %s", rule.Action)
		}
		out = append(out, rule)
	}
	return out, nil
}

func isValidHostOrCIDR(value string) bool {
	if net.ParseIP(value) != nil {
		return true
	}
	_, _, err := net.ParseCIDR(value)
	return err == nil
}

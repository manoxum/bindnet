package commstore

import (
	"errors"
	"net"
	"regexp"
	"strconv"
	"strings"
)

// portListPattern valida "80", "80,443", "8000-8100", "53,80,443,1000-2000".
var portListPattern = regexp.MustCompile(`^\d{1,5}(-\d{1,5})?(,\d{1,5}(-\d{1,5})?)*$`)

func validateCommRuleL4(req CommRuleRequest) error {
	switch req.Protocol {
	case CommProtocolAny, CommProtocolTCP, CommProtocolUDP, CommProtocolICMP:
	default:
		return errors.New("campo 'protocol' deve ser 'any', 'tcp', 'udp' ou 'icmp'")
	}
	if req.DstPorts != nil && *req.DstPorts != "" {
		if req.Protocol != CommProtocolTCP && req.Protocol != CommProtocolUDP {
			return errors.New("portas so podem ser usadas com protocolo 'tcp' ou 'udp'")
		}
		if err := ValidatePortList(*req.DstPorts); err != nil {
			return err
		}
	}
	if req.DstHost != nil && *req.DstHost != "" {
		if req.Zone != CommZoneWAN {
			return errors.New("campo 'dstHost' so e valido na zona 'wan'")
		}
		if !isValidHostOrCIDR(*req.DstHost) {
			return errors.New("campo 'dstHost' deve ser um IP ou CIDR valido")
		}
	}
	return nil
}

func isValidHostOrCIDR(value string) bool {
	if net.ParseIP(value) != nil {
		return true
	}
	_, _, err := net.ParseCIDR(value)
	return err == nil
}

// ValidatePortList aceita "80", "80,443", "8000-8100" - portas 1..65535,
// intervalos com inicio <= fim. Devolve nil para lista valida.
func ValidatePortList(list string) error {
	if !portListPattern.MatchString(list) {
		return errors.New("lista de portas invalida (use ex.: 80,443,8000-8100)")
	}
	for _, part := range strings.Split(list, ",") {
		lo, hi, ok := strings.Cut(part, "-")
		start, err := strconv.Atoi(lo)
		if err != nil || start < 1 || start > 65535 {
			return errors.New("porta fora do intervalo 1-65535: " + lo)
		}
		if !ok {
			continue
		}
		end, err := strconv.Atoi(hi)
		if err != nil || end < 1 || end > 65535 {
			return errors.New("porta fora do intervalo 1-65535: " + hi)
		}
		if start > end {
			return errors.New("intervalo de portas invertido: " + part)
		}
	}
	return nil
}

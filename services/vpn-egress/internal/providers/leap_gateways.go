package providers

import (
	"bindnet/vpn-egress/internal/vpngate"
	"encoding/json"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
)

type leapEndpoint struct{ ip, country, protocol, port string }
type leapV3Gateway struct {
	IP           string `json:"ip_address"`
	Location     string `json:"location"`
	Capabilities struct {
		Transport []struct {
			Type      string   `json:"type"`
			Ports     []string `json:"ports"`
			Protocols []string `json:"protocols"`
		} `json:"transport"`
	} `json:"capabilities"`
}
type leapV5Gateway struct {
	IP         string `json:"ip_addr"`
	Location   string `json:"location"`
	Healthy    bool   `json:"healthy"`
	Overloaded bool   `json:"overloaded"`
	Type       string `json:"type"`
	Transport  string `json:"transport"`
	Port       int    `json:"port"`
}

func publicEndpoint(ip, protocol, port string) bool {
	address, err := netip.ParseAddr(ip)
	number, e := strconv.Atoi(port)
	return err == nil && vpngate.Public(address) && (protocol == "tcp" || protocol == "udp") && e == nil && number > 0 && number < 65536
}
func leapCountry(location string, locations map[string]leapLocation) string {
	code := ""
	for key, row := range locations {
		if strings.EqualFold(key, location) || strings.EqualFold(row.Name, location) || strings.EqualFold(row.DisplayName, location) {
			code = vpngate.CountryCode(row.Country)
			break
		}
	}
	if len(code) != 2 || code[0] < 'A' || code[0] > 'Z' || code[1] < 'A' || code[1] > 'Z' {
		return ""
	}
	return code
}
func parseLEAPv3(service leapService) ([]leapEndpoint, error) {
	if len(service.Gateways) > 128 {
		return nil, fmt.Errorf("demasiados servidores LEAP")
	}
	out := []leapEndpoint{}
	for _, gateway := range service.Gateways {
		for _, transport := range gateway.Capabilities.Transport {
			if transport.Type != "openvpn" {
				continue
			}
			// Uma porta por transporte mantém a lista pequena sem duplicar saídas.
			port := ""
			for _, candidate := range transport.Ports {
				if candidate == "1194" {
					port = candidate
					break
				}
			}
			if port == "" && len(transport.Ports) > 0 {
				port = transport.Ports[0]
			}
			for _, protocol := range transport.Protocols {
				if publicEndpoint(gateway.IP, protocol, port) {
					out = append(out, leapEndpoint{gateway.IP, leapCountry(gateway.Location, service.Locations), protocol, port})
				}
			}
		}
	}
	if len(out) > 256 {
		return nil, fmt.Errorf("demasiados transportes LEAP")
	}
	return out, nil
}
func parseLEAPv5(raw []byte, locations map[string]leapLocation) ([]leapEndpoint, error) {
	var gateways []leapV5Gateway
	if json.Unmarshal(raw, &gateways) != nil || len(gateways) > 256 {
		return nil, fmt.Errorf("catálogo LEAP v5 inválido")
	}
	out := []leapEndpoint{}
	for _, gateway := range gateways {
		port := strconv.Itoa(gateway.Port)
		if gateway.Type != "openvpn" || !gateway.Healthy || gateway.Overloaded || !publicEndpoint(gateway.IP, gateway.Transport, port) {
			continue
		}
		out = append(out, leapEndpoint{gateway.IP, leapCountry(gateway.Location, locations), gateway.Transport, port})
	}
	return out, nil
}

package providers

import (
	"bindnet/vpn-egress/internal/vpngate"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

func leapOptions(configuration map[string]json.RawMessage) (string, error) {
	required := []string{"auth", "cipher", "data-ciphers", "tls-cipher", "tls-version-min"}
	permitted := map[string]bool{}
	for _, key := range required {
		permitted[key] = true
	}
	ignored := map[string]bool{"dev": true, "float": true, "keepalive": true, "key-direction": true, "nobind": true, "persist-key": true, "rcvbuf": true, "sndbuf": true, "verb": true}
	for key := range configuration {
		if !permitted[key] && !ignored[key] {
			return "", fmt.Errorf("opção OpenVPN não suportada no catálogo LEAP")
		}
	}
	lines := []string{}
	for _, key := range required {
		var value string
		if json.Unmarshal(configuration[key], &value) != nil || value == "" || strings.ContainsAny(value, " \t\r\n\x00") {
			return "", fmt.Errorf("configuração OpenVPN LEAP incompleta ou inválida")
		}
		lines = append(lines, key+" "+value)
	}
	var cipher string
	_ = json.Unmarshal(configuration["cipher"], &cipher)
	lines = append(lines, "data-ciphers-fallback "+cipher)
	sort.Strings(lines)
	return strings.Join(lines, "\n") + "\n", nil
}
func leapProfile(provider string, endpoint leapEndpoint, material leapMaterial, options string) (vpngate.Server, error) {
	raw := fmt.Sprintf("client\ndev tun\nproto %s\nremote %s %s\n%s<ca>\n%s</ca>\n<cert>\n%s</cert>\n<key>\n%s</key>\n", endpoint.protocol, endpoint.ip, endpoint.port, options, material.ca, material.certificate, material.key)
	server, err := vpngate.Profile(raw, vpngate.Server{IP: endpoint.ip, Country: endpoint.country, Provider: provider, CertificateOnly: true, ExpiresAt: material.expiresAt})
	if err != nil {
		return vpngate.Server{}, err
	}
	server.ID = provider + "-" + endpoint.ip + "-" + endpoint.protocol + "-" + endpoint.port
	return server, nil
}

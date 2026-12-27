package netaddr

import (
	"net"
	"regexp"
	"strings"

	"bindnet/backend/internal/pairing/model"
)

// PortPattern e uma porta numerica.
var PortPattern = regexp.MustCompile(`^[0-9]{1,5}$`)

// orderedChannels poe os canais diretos antes do gateway.
func Ordered(p model.Pairing) []string {
	var direct, gateways []string
	seen := map[string]bool{}
	for _, channel := range append(append(append([]string{}, p.Channels...), p.ManualChannels...), p.PeerGateway) {
		if channel == "" || seen[channel] {
			continue
		}
		seen[channel] = true
		if Own(channel) {
			continue
		}
		if strings.HasPrefix(channel, "https://") {
			gateways = append(gateways, channel)
		} else {
			direct = append(direct, channel)
		}
	}
	return append(direct, gateways...)
}

// ownChannel: canal direto cujo IP e deste computador. Dois nos com a mesma
// sub-rede de hotspot anunciam o mesmo IP; usa-lo levaria o pedido ao
// proprio backend, que conhece o mesmo emparelhamento (mesma chave).
func Own(channel string) bool {
	host, _, err := net.SplitHostPort(channel)
	ip := net.ParseIP(host)
	return err == nil && ip != nil && IsHostOwn(ip)
}

// withoutOwn descarta os canais anunciados pelo outro que sao IPs deste.
func WithoutOwn(channels []string) []string {
	result := []string{}
	for _, channel := range channels {
		if !Own(channel) {
			result = append(result, channel)
		}
	}
	return result
}

// cleanChannels aceita so canais diretos IPv4:porta (no maximo 8): os
// canais anunciados pelo outro no entram na config e nos pedidos deste.
func Clean(values []string) []string {
	result := []string{}
	for _, value := range values {
		host, port, err := net.SplitHostPort(strings.TrimSpace(value))
		ip := net.ParseIP(host)
		if err != nil || ip == nil || ip.To4() == nil || ip.IsLoopback() || ip.IsUnspecified() || ip.IsMulticast() || !PortPattern.MatchString(port) {
			continue
		}
		channel := net.JoinHostPort(ip.String(), port)
		if !Contains(result, channel) && len(result) < 8 {
			result = append(result, channel)
		}
	}
	return result
}

func Contains(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}

// mergeChannels junta canais sem repetir, mantendo a ordem.
func Merge(lists ...[]string) []string {
	result := []string{}
	for _, list := range lists {
		for _, channel := range list {
			if channel != "" && !Contains(result, channel) {
				result = append(result, channel)
			}
		}
	}
	return result
}

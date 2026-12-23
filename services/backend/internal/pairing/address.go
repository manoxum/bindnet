package pairing

import (
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Canal de um no: host:porta da descoberta (rede) ou URL do gateway
// Pangolin (https://dominio). O painel (backend) do outro no atende em
// http://host:<porta do painel> ou, pelo gateway, em /_bindnet/pairing.

// normalizeGateway devolve https://host[:porta] ou "".
func normalizeGateway(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return ""
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if net.ParseIP(host) != nil || !servicePattern.MatchString(host) {
		return ""
	}
	if port := u.Port(); port != "" && port != "443" {
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
			return ""
		}
		return "https://" + host + ":" + port
	}
	return "https://" + host
}

// normalizeChannel valida host:porta ou URL de gateway.
func normalizeChannel(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.Contains(raw, "://") {
		return normalizeGateway(raw)
	}
	host, port, err := net.SplitHostPort(raw)
	if err != nil || host == "" || strings.ContainsAny(host, "/?#@ ") {
		return ""
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return ""
	}
	return net.JoinHostPort(strings.ToLower(host), port)
}

// DirectDomain e o Host que o nginx de borda do outro no reconhece para o
// canal direto (ver meshtunnel.renderDirect): o backend nao e publicado fora
// do host, so o nginx (porta 80), que encaminha /_bindnet/pairing/.
const DirectDomain = "mesh-direct.bindnet.internal"

// directPort e a porta HTTP do nginx de borda do outro no.
const directPort = "80"

// ApplyHost poe o Host do canal direto nos pedidos HTTP em claro (os do
// gateway, HTTPS, ja levam o dominio publico).
func ApplyHost(req *http.Request) {
	if req.URL.Scheme == "http" {
		req.Host = DirectDomain
	}
}

// pairingBase devolve a base da API de emparelhamento do outro no; o
// canal direto passa pelo nginx de borda (panelPort e a porta dele).
func pairingBase(channel, panelPort string) string {
	if strings.HasPrefix(channel, "https://") {
		return channel + "/_bindnet/pairing"
	}
	host, _, err := net.SplitHostPort(channel)
	if err != nil {
		return ""
	}
	return "http://" + net.JoinHostPort(host, panelPort) + "/_bindnet/pairing"
}

// orderedChannels poe os canais diretos antes do gateway.
func orderedChannels(p Pairing) []string {
	var direct, gateways []string
	seen := map[string]bool{}
	for _, channel := range append(append([]string{}, p.Channels...), p.PeerGateway) {
		if channel == "" || seen[channel] {
			continue
		}
		seen[channel] = true
		if ownChannel(channel) {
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
func ownChannel(channel string) bool {
	host, _, err := net.SplitHostPort(channel)
	ip := net.ParseIP(host)
	return err == nil && ip != nil && isHostOwn(ip)
}

// withoutOwn descarta os canais anunciados pelo outro que sao IPs deste.
func withoutOwn(channels []string) []string {
	result := []string{}
	for _, channel := range channels {
		if !ownChannel(channel) {
			result = append(result, channel)
		}
	}
	return result
}

// cleanChannels aceita so canais diretos IPv4:porta (no maximo 8): os
// canais anunciados pelo outro no entram na config e nos pedidos deste.
func cleanChannels(values []string) []string {
	result := []string{}
	for _, value := range values {
		host, port, err := net.SplitHostPort(strings.TrimSpace(value))
		ip := net.ParseIP(host)
		if err != nil || ip == nil || ip.To4() == nil || ip.IsLoopback() || ip.IsUnspecified() || ip.IsMulticast() || !portPattern.MatchString(port) {
			continue
		}
		channel := net.JoinHostPort(ip.String(), port)
		if !containsChannel(result, channel) && len(result) < 8 {
			result = append(result, channel)
		}
	}
	return result
}

func containsChannel(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}

// mergeChannels junta canais sem repetir, mantendo a ordem.
func mergeChannels(lists ...[]string) []string {
	result := []string{}
	for _, list := range lists {
		for _, channel := range list {
			if channel != "" && !containsChannel(result, channel) {
				result = append(result, channel)
			}
		}
	}
	return result
}

// announcedChannels sao os canais que este no anuncia ao outro: nenhum com a
// localizacao desligada.
func announcedChannels(me Identity) []string {
	if !me.Visible {
		return nil
	}
	return localChannels(me.DiscoverPort)
}

// localChannels sao os IPv4 deste computador (o backend corre na rede do
// host) com a porta da descoberta, fora loopback e pontes Docker.
func localChannels(discoverPort string) []string {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var channels []string
	for _, iface := range interfaces {
		name := iface.Name
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagRunning == 0 || iface.Flags&net.FlagLoopback != 0 ||
			strings.HasPrefix(name, "docker") || strings.HasPrefix(name, "br-") || strings.HasPrefix(name, "veth") ||
			strings.HasPrefix(name, "virbr") || strings.HasPrefix(name, "bn-") {
			continue
		}
		addresses, _ := iface.Addrs()
		for _, address := range addresses {
			if network, ok := address.(*net.IPNet); ok && network.IP.To4() != nil {
				channels = append(channels, net.JoinHostPort(network.IP.String(), discoverPort))
			}
		}
	}
	return cleanChannels(channels)
}

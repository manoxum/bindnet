package hostnet

import (
	"fmt"
	"net"
	"net/netip"
)

// BridgeFor acha a interface do host cuja sub-rede contem o gateway (a bridge
// "proxy" do Docker, onde mora o vpn-egress).
func BridgeFor(gateway netip.Addr) (string, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}
	for _, iface := range ifaces {
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok && ipnet.IP.To4() != nil && ipnet.Contains(gateway.AsSlice()) {
				return iface.Name, nil
			}
		}
	}
	return "", fmt.Errorf("nenhuma interface do host alcanca o gateway %s", gateway)
}

func PrivateIPv4(raw string) (netip.Addr, error) {
	ip, err := netip.ParseAddr(raw)
	if err != nil || !ip.Is4() || !ip.IsPrivate() {
		return netip.Addr{}, fmt.Errorf("IP invalido (so IPv4 privado): %q", raw)
	}
	return ip, nil
}

const MaxClients = 1024

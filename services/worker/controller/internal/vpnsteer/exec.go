package vpnsteer

import (
	"fmt"
	"net"
	"net/netip"
	"os/exec"
	"strings"
)

// run e substituivel nos testes; devolve a saida combinada.
var run = func(stdin string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%s %s: %s", name, strings.Join(args, " "), strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// bridgeFor acha a interface do host cuja sub-rede contem o gateway (a bridge
// "proxy" do Docker, onde mora o vpn-egress).
func bridgeFor(gateway netip.Addr) (string, error) {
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

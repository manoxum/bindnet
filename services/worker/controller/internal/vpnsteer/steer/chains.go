package steer

import (
	"fmt"
	"strings"
)

const (
	killChain = "BINDNET-VPN-KILL" // 1.a regra do FORWARD: nunca deixa um cliente com VPN sair por outro lado
	FwdChain  = "BINDNET-VPN-FWD"  // logo DEPOIS do jump BINDNET-HOTSPOT: aceita AP<->vpn-egress
	natChain  = "BINDNET-VPN-DNS"
)

var privateRanges = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}

// RestoreInput monta, para o iptables-restore --noflush (atomico), o conteudo
// dos tres chains (com -F explicito: em --noflush uma declaracao ":chain" nao
// esvazia um chain de usuario ja existente).
//
//   - KILL: destinos privados passam (sao da LAN/docker, a regra de rota
//     "suppress" ja os mantem fora do tunel); o resto, vindo de um cliente com
//     VPN, so segue se for para a bridge do vpn-egress - senao DROP.
//   - FWD: so ACCEPT (AP->bridge e a volta); fica depois do gate do hotspot.
//   - DNS: o :53 do cliente com tunel vai para o resolver publico, pelo tunel.
func RestoreInput(p Plan) string {
	var b strings.Builder
	fmt.Fprintf(&b, "*filter\n:%s - [0:0]\n-F %s\n:%s - [0:0]\n-F %s\n", killChain, killChain, FwdChain, FwdChain)
	for _, r := range privateRanges {
		fmt.Fprintf(&b, "-A %s -d %s -j RETURN\n", killChain, r)
	}
	for _, c := range p.clients {
		fmt.Fprintf(&b, "-A %s -s %s ! -o %s -j DROP\n", killChain, c.IP, p.Bridge)
		if c.Slot >= 0 {
			fmt.Fprintf(&b, "-A %s -i %s -s %s -o %s -j ACCEPT\n", FwdChain, p.APIface, c.IP, p.Bridge)
			fmt.Fprintf(&b, "-A %s -i %s -d %s -o %s -m conntrack --ctstate RELATED,ESTABLISHED -j ACCEPT\n", FwdChain, p.Bridge, c.IP, p.APIface)
		}
	}
	fmt.Fprintf(&b, "COMMIT\n*nat\n:%s - [0:0]\n-F %s\n", natChain, natChain)
	for _, c := range p.clients {
		if c.Slot < 0 {
			continue
		}
		for _, proto := range []string{"udp", "tcp"} {
			fmt.Fprintf(&b, "-A %s -i %s -s %s -p %s --dport 53 -j DNAT --to-destination %s:53\n", natChain, p.APIface, c.IP, proto, p.DNS)
		}
	}
	b.WriteString("COMMIT\n")
	return b.String()
}

package vpnsteer

import (
	"fmt"
	"strings"
)

const (
	killChain   = "BINDNET-VPN-KILL" // 1.a regra do FORWARD: nunca deixa um cliente com VPN sair por outro lado
	fwdChain    = "BINDNET-VPN-FWD"  // logo DEPOIS do jump BINDNET-HOTSPOT: aceita AP<->vpn-egress
	natChain    = "BINDNET-VPN-DNS"
	jumpComment = "bn-vpn-jump"
	// hotspotChain e o gate do hotspot (credito/bloqueios), criado por
	// services/worker/hotspot/uplink.sh; o nosso ACCEPT tem de vir depois dele.
	hotspotChain = "BINDNET-HOTSPOT"
)

var privateRanges = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}

// restoreInput monta, para o iptables-restore --noflush (atomico), o conteudo
// dos tres chains (com -F explicito: em --noflush uma declaracao ":chain" nao
// esvazia um chain de usuario ja existente).
//
//   - KILL: destinos privados passam (sao da LAN/docker, a regra de rota
//     "suppress" ja os mantem fora do tunel); o resto, vindo de um cliente com
//     VPN, so segue se for para a bridge do vpn-egress - senao DROP.
//   - FWD: so ACCEPT (AP->bridge e a volta); fica depois do gate do hotspot.
//   - DNS: o :53 do cliente com tunel vai para o resolver publico, pelo tunel.
func restoreInput(p plan) string {
	var b strings.Builder
	fmt.Fprintf(&b, "*filter\n:%s - [0:0]\n-F %s\n:%s - [0:0]\n-F %s\n", killChain, killChain, fwdChain, fwdChain)
	for _, r := range privateRanges {
		fmt.Fprintf(&b, "-A %s -d %s -j RETURN\n", killChain, r)
	}
	for _, c := range p.clients {
		fmt.Fprintf(&b, "-A %s -s %s ! -o %s -j DROP\n", killChain, c.IP, p.bridge)
		if c.Slot >= 0 {
			fmt.Fprintf(&b, "-A %s -i %s -s %s -o %s -j ACCEPT\n", fwdChain, p.apIface, c.IP, p.bridge)
			fmt.Fprintf(&b, "-A %s -i %s -d %s -o %s -m conntrack --ctstate RELATED,ESTABLISHED -j ACCEPT\n", fwdChain, p.bridge, c.IP, p.apIface)
		}
	}
	fmt.Fprintf(&b, "COMMIT\n*nat\n:%s - [0:0]\n-F %s\n", natChain, natChain)
	for _, c := range p.clients {
		if c.Slot < 0 {
			continue
		}
		for _, proto := range []string{"udp", "tcp"} {
			fmt.Fprintf(&b, "-A %s -i %s -s %s -p %s --dport 53 -j DNAT --to-destination %s:53\n", natChain, p.apIface, c.IP, proto, p.dns)
		}
	}
	b.WriteString("COMMIT\n")
	return b.String()
}

func tableArgs(table string) []string {
	if table == "" {
		return []string{"-w"}
	}
	return []string{"-w", "-t", table}
}

// chainRules devolve as regras "-A <parent> ..." pela ordem do chain.
func chainRules(table, parent string) ([]string, error) {
	out, err := run("", "iptables", append(tableArgs(table), "-S", parent)...)
	if err != nil {
		return nil, err
	}
	var rules []string
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "-A "+parent+" ") {
			rules = append(rules, line)
		}
	}
	return rules, nil
}

// jumpIndex acha (0-based) a primeira regra que salta para chain, ou -1.
func jumpIndex(rules []string, chain string) int {
	for i, line := range rules {
		if strings.HasSuffix(line, "-j "+chain) {
			return i
		}
	}
	return -1
}

func insertJump(table, parent string, pos int, chain string) error {
	args := append(tableArgs(table), "-I", parent, fmt.Sprint(pos))
	_, err := run("", "iptables", append(args, "-m", "comment", "--comment", jumpComment, "-j", chain)...)
	return err
}

// ensureFirstJump deixa o salto para chain como PRIMEIRA regra de parent: tem de
// vencer o redirect de DNS do reforco de conteudo e as regras do hotspot.
func ensureFirstJump(table, parent, chain string) error {
	rules, err := chainRules(table, parent)
	if err != nil {
		return err
	}
	if jumpIndex(rules, chain) == 0 {
		return nil
	}
	removeJump(table, parent, chain)
	return insertJump(table, parent, 1, chain)
}

// ensureJumpAfterHotspot poe o nosso ACCEPT logo a seguir ao gate do hotspot no
// FORWARD, para que bloqueios por credito/tempo/manual ja tenham decidido. Sem o
// chain do hotspot (hotspot desligado) falha: os clientes ficam sem saida.
func ensureJumpAfterHotspot() error {
	rules, err := chainRules("", "FORWARD")
	if err != nil {
		return err
	}
	if h := jumpIndex(rules, hotspotChain); h >= 0 && h+1 < len(rules) && strings.HasSuffix(rules[h+1], "-j "+fwdChain) {
		return nil
	}
	removeJump("", "FORWARD", fwdChain)
	if rules, err = chainRules("", "FORWARD"); err != nil {
		return err
	}
	h := jumpIndex(rules, hotspotChain)
	if h < 0 {
		return fmt.Errorf("o chain %s nao existe: hotspot desligado", hotspotChain)
	}
	return insertJump("", "FORWARD", h+2, fwdChain)
}

func removeJump(table, parent, chain string) {
	for i := 0; i < 8; i++ {
		args := append(tableArgs(table), "-D", parent, "-m", "comment", "--comment", jumpComment, "-j", chain)
		if _, err := run("", "iptables", args...); err != nil {
			return
		}
	}
}

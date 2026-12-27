package steer

import (
	"fmt"
	"strings"

	"bindnet/worker/internal/vpnsteer/hostnet"
)

// ensureFirstJump deixa o salto para chain como PRIMEIRA regra de parent: tem de
// vencer o redirect de DNS do reforco de conteudo e as regras do hotspot.
func ensureFirstJump(table, parent, chain string) error {
	rules, err := hostnet.ChainRules(table, parent)
	if err != nil {
		return err
	}
	if hostnet.JumpIndex(rules, chain) == 0 {
		return nil
	}
	hostnet.RemoveJump(table, parent, chain)
	return hostnet.InsertJump(table, parent, 1, chain)
}

// EnsureJumpAfterHotspot poe o nosso ACCEPT logo a seguir ao gate do hotspot no
// FORWARD, para que bloqueios por credito/tempo/manual ja tenham decidido. Sem o
// chain do hotspot (hotspot desligado) falha: os clientes ficam sem saida.
func EnsureJumpAfterHotspot() error {
	rules, err := hostnet.ChainRules("", "FORWARD")
	if err != nil {
		return err
	}
	if h := hostnet.JumpIndex(rules, hostnet.HotspotChain); h >= 0 && h+1 < len(rules) && strings.HasSuffix(rules[h+1], "-j "+FwdChain) {
		return nil
	}
	hostnet.RemoveJump("", "FORWARD", FwdChain)
	if rules, err = hostnet.ChainRules("", "FORWARD"); err != nil {
		return err
	}
	h := hostnet.JumpIndex(rules, hostnet.HotspotChain)
	if h < 0 {
		return fmt.Errorf("o chain %s nao existe: hotspot desligado", hostnet.HotspotChain)
	}
	return hostnet.InsertJump("", "FORWARD", h+2, FwdChain)
}

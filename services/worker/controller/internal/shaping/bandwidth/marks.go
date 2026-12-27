package bandwidth

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"bindnet/worker/internal/shaping/iptables"
)

// shapingChain e um chain proprio na tabela mangle, independente do
// BINDNET-HOTSPOT existente (filter/nat) criado por
// services/worker/hotspot/interfaces.sh - so marca/conta trafego por
// dispositivo, nunca decide accept/drop.
const shapingChain = "BINDNET-SHAPING"

// ensureShapingChain cria o chain (idempotente, ignora erro "already
// exists") e garante o jump a partir de mangle/FORWARD, mesmo padrao
// de ensure_iptables_chain/ensure_iptables_jump em interfaces.sh.
func ensureShapingChain() error {
	_ = iptables.Run("-t", "mangle", "-N", shapingChain)
	if err := iptables.Check("-t", "mangle", "-C", "FORWARD", "-j", shapingChain); err != nil {
		if err := iptables.Run("-t", "mangle", "-I", "FORWARD", "1", "-j", shapingChain); err != nil {
			return fmt.Errorf("jump mangle/FORWARD -> %s: %w", shapingChain, err)
		}
	}
	return nil
}

// ensureDeviceMarkRules garante a regra de upload (casada por MAC de
// origem, estavel - nao muda com renovacao de DHCP) e sempre
// reaplica a regra de download (casada por IP de destino) com o IP
// atual, ja que o worker nao guarda o IP anterior - reenviar a cada
// ciclo de reconciliacao do backend resolve a renovacao de DHCP sem
// precisar detectar a mudanca.
func ensureDeviceMarkRules(apIface, uplinkIface, mac, ip string, fwmark int) error {
	upComment := "bn-up-" + mac
	markHex := "0x" + strconv.FormatInt(int64(fwmark), 16)
	if !deviceUploadRuleMatches(apIface, uplinkIface, mac, upComment, markHex) {
		iptables.DeleteByComment("mangle", shapingChain, upComment)
	}
	if err := iptables.Check("-t", "mangle", "-C", shapingChain,
		"-i", apIface, "-o", uplinkIface, "-m", "mac", "--mac-source", mac,
		"-m", "comment", "--comment", upComment, "-j", "MARK", "--set-mark", markHex); err != nil {
		if err := iptables.Run("-t", "mangle", "-A", shapingChain,
			"-i", apIface, "-o", uplinkIface, "-m", "mac", "--mac-source", mac,
			"-m", "comment", "--comment", upComment, "-j", "MARK", "--set-mark", markHex); err != nil {
			return fmt.Errorf("regra de upload para %s: %w", mac, err)
		}
	}
	return refreshDeviceIP(apIface, uplinkIface, mac, ip, fwmark)
}

func deviceUploadRuleMatches(apIface, uplinkIface, mac, comment, markHex string) bool {
	return iptables.Check("-t", "mangle", "-C", shapingChain,
		"-i", apIface, "-o", uplinkIface, "-m", "mac", "--mac-source", mac,
		"-m", "comment", "--comment", comment, "-j", "MARK", "--set-mark", markHex) == nil
}

// refreshDeviceIP e um no-op quando a regra de download do dispositivo
// ja casa com o IP atual (preserva o contador de bytes entre chamadas -
// ensureDeviceShaping e chamada a cada poll de 2-3s da pagina de
// detalhe e a cada ciclo de reconciliacao, entao um "sempre recria"
// aqui zerava a contagem de download constantemente, impedindo a
// velocidade ao vivo de refletir tráfego real). So apaga (por
// comentario) e recria quando o IP realmente mudou - renovacao de DHCP
// - sem precisar saber qual era o IP antigo.
func refreshDeviceIP(apIface, uplinkIface, mac, ip string, fwmark int) error {
	downComment := "bn-down-" + mac
	markHex := "0x" + strconv.FormatInt(int64(fwmark), 16)
	if net.ParseIP(strings.TrimSpace(ip)) == nil {
		iptables.DeleteByComment("mangle", shapingChain, downComment)
		return nil
	}
	if err := iptables.Check("-t", "mangle", "-C", shapingChain,
		"-i", uplinkIface, "-o", apIface, "-d", ip,
		"-m", "comment", "--comment", downComment, "-j", "MARK", "--set-mark", markHex); err == nil {
		return nil
	}
	iptables.DeleteByComment("mangle", shapingChain, downComment)
	if err := iptables.Run("-t", "mangle", "-A", shapingChain,
		"-i", uplinkIface, "-o", apIface, "-d", ip,
		"-m", "comment", "--comment", downComment, "-j", "MARK", "--set-mark", markHex); err != nil {
		return fmt.Errorf("regra de download para %s: %w", mac, err)
	}
	return nil
}

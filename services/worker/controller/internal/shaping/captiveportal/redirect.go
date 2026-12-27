package captiveportal

import (
	"strconv"

	"bindnet/worker/internal/shaping/iptables"
)

// ensureDeviceCaptiveRedirect insere, na tabela nat (nao no
// filter/FORWARD onde vive o DROP do pacote trafficblock), uma regra
// REDIRECT por MAC que desvia so a porta 80 para o responder local -
// PREROUTING e avaliada antes da decisao de roteamento (FORWARD vs
// INPUT), entao essa regra intercepta o pacote antes mesmo do DROP
// existente ser avaliado, sem precisar reordenar nada entre os dois
// chains.
func ensureDeviceCaptiveRedirect(apIface, mac string) error {
	comment := "bn-captiveportal-" + mac
	if iptables.Check(
		"-t", "nat", "-C", "PREROUTING",
		"-i", apIface, "-m", "mac", "--mac-source", mac,
		"-p", "tcp", "--dport", "80",
		"-m", "comment", "--comment", comment, "-j", "REDIRECT", "--to-port", strconv.Itoa(captivePortalRedirectPort),
	) == nil {
		return nil
	}
	return iptables.Run(
		"-t", "nat", "-I", "PREROUTING", "1",
		"-i", apIface, "-m", "mac", "--mac-source", mac,
		"-p", "tcp", "--dport", "80",
		"-m", "comment", "--comment", comment, "-j", "REDIRECT", "--to-port", strconv.Itoa(captivePortalRedirectPort),
	)
}

func removeDeviceCaptiveRedirect(mac string) {
	iptables.DeleteByComment("nat", "PREROUTING", "bn-captiveportal-"+mac)
}

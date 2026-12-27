package trafficblock

import (
	"net"

	"bindnet/worker/internal/shaping/iptables"
)

// ensureDeviceTrafficBlock insere DROP de upload (por MAC, estavel) no
// topo do HotspotFilterChain, e de download (por IP, best-effort - so
// se ja soubermos o IP atual) - dispositivo continua associado ao
// Wi-Fi (sem deauth/deny_acl), so o trafego para de passar.
func ensureDeviceTrafficBlock(apIface, uplinkIface, mac, ip string) error {
	upComment := "bn-creditblock-up-" + mac
	if iptables.Check(
		"-C", iptables.HotspotFilterChain,
		"-i", apIface, "-o", uplinkIface, "-m", "mac", "--mac-source", mac,
		"-m", "comment", "--comment", upComment, "-j", "DROP",
	) != nil {
		if err := iptables.Run(
			"-I", iptables.HotspotFilterChain, "1",
			"-i", apIface, "-o", uplinkIface, "-m", "mac", "--mac-source", mac,
			"-m", "comment", "--comment", upComment, "-j", "DROP",
		); err != nil {
			return err
		}
	}
	return refreshDeviceTrafficBlockIP(apIface, uplinkIface, mac, ip)
}

// refreshDeviceTrafficBlockIP e um no-op quando a regra de download ja
// casa com o IP atual (mesma ideia de refreshDeviceIP para o shaping) -
// so apaga e recria quando o IP mudou (renovacao de DHCP) ou ainda nao
// existia (dispositivo bloqueado antes de reconectar).
func refreshDeviceTrafficBlockIP(apIface, uplinkIface, mac, ip string) error {
	downComment := "bn-creditblock-down-" + mac
	if net.ParseIP(ip) == nil {
		return nil
	}
	if iptables.Check(
		"-C", iptables.HotspotFilterChain,
		"-i", uplinkIface, "-o", apIface, "-d", ip,
		"-m", "comment", "--comment", downComment, "-j", "DROP",
	) == nil {
		return nil
	}
	iptables.DeleteByComment("", iptables.HotspotFilterChain, downComment)
	return iptables.Run(
		"-I", iptables.HotspotFilterChain, "1",
		"-i", uplinkIface, "-o", apIface, "-d", ip,
		"-m", "comment", "--comment", downComment, "-j", "DROP",
	)
}

func removeDeviceTrafficBlock(mac string) {
	iptables.DeleteByComment("", iptables.HotspotFilterChain, "bn-creditblock-up-"+mac)
	iptables.DeleteByComment("", iptables.HotspotFilterChain, "bn-creditblock-down-"+mac)
}

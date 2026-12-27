package isolation

import (
	"fmt"
	"os"
	"strings"
)

// ensureIsolationSysctls prepara o hairpin L3 na interface AP: com o
// ap_isolate do hostapd cortando o L2 direto entre estacoes,
// proxy_arp_pvlan=1 (RFC 3069) faz o host responder ARP em nome dos
// outros clientes e rotear cliente->host->cliente pela MESMA interface
// - e so esse trafego roteado que atravessa FORWARD e o chain
// BINDNET-ISOLATION consegue filtrar. send_redirects=0 evita o kernel
// anunciar via ICMP redirect um atalho L2 que o ap_isolate bloqueia.
func ensureIsolationSysctls(apIface string) error {
	if err := writeIsolationSysctl(apIface, "proxy_arp_pvlan", "1"); err != nil {
		return err
	}
	return writeIsolationSysctl(apIface, "send_redirects", "0")
}

func revertIsolationSysctls(apIface string) {
	_ = writeIsolationSysctl(apIface, "proxy_arp_pvlan", "0")
	_ = writeIsolationSysctl(apIface, "send_redirects", "1")
}

func writeIsolationSysctl(iface, key, value string) error {
	if iface == "" || strings.ContainsAny(iface, "/.") {
		return fmt.Errorf("interface invalida para sysctl: %q", iface)
	}
	path := "/proc/sys/net/ipv4/conf/" + iface + "/" + key
	if err := os.WriteFile(path, []byte(value), 0644); err != nil {
		return fmt.Errorf("falha ao escrever %s=%s: %w", path, value, err)
	}
	return nil
}

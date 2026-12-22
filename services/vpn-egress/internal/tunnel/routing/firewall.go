package routing

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

func Firewall() string {
	var out strings.Builder
	out.WriteString("table inet bindnet_vpn {\n chain output {\n  type filter hook output priority -150; policy accept;\n")
	for slot := range Slots {
		fmt.Fprintf(&out, "  meta mark 0x%x oifname != \"tun%d\" reject\n", BaseMark+slot, slot)
	}
	out.WriteString(" }\n}\n")
	return out.String()
}

func InstallFirewall() error {
	if exec.Command("nft", "list", "table", "inet", "bindnet_vpn").Run() == nil {
		if err := exec.Command("nft", "delete", "table", "inet", "bindnet_vpn").Run(); err != nil {
			return err
		}
	}
	cmd := exec.Command("nft", "-f", "-")
	cmd.Stdin = bytes.NewBufferString(Firewall())
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("container VPN kill switch: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

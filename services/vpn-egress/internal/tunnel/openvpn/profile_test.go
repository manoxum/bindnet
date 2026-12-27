package openvpn

import (
	"strconv"
	"strings"
	"testing"
)

func TestWorkerProfileCannotReuseSharedAuthOrChangeMainRoutes(t *testing.T) {
	legacy := "client\ndev tun0\nredirect-gateway def1\nauth-user-pass /run/vpn/auth\n<ca>\ncertificate\n</ca>\n"
	for slot := range 2 {
		device := "tun" + strconv.Itoa(slot)
		profile := workerProfile(legacy, device, "/run/vpn/"+device)
		if strings.Contains(profile, "redirect-gateway") || !strings.Contains(profile, "route-noexec\n") ||
			!strings.Contains(profile, "dev "+device+"\n") || !strings.Contains(profile, "auth-user-pass /run/vpn/"+device+"/auth\n") ||
			!strings.Contains(profile, "<ca>\ncertificate\n</ca>\n") {
			t.Fatal("worker configuration leaked paths, routes or changed inline credentials", profile)
		}
	}
}

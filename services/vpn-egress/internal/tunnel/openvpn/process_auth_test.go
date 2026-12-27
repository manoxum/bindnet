package openvpn

import (
	"bindnet/vpn-egress/internal/vpngate"
	"os"
	"path/filepath"
	"testing"
)

func TestCertificateAuthenticationNeverCreatesPasswordFile(t *testing.T) {
	dir := t.TempDir()
	args, err := prepareAuthentication(vpngate.Server{CertificateOnly: true}, dir)
	if err != nil || len(args) != 0 {
		t.Fatal("certificate auth uses password arguments")
	}
	if _, err := os.Stat(filepath.Join(dir, "auth")); !os.IsNotExist(err) {
		t.Fatal("password file created for certificate auth")
	}
}
func TestPasswordAuthenticationKeepsPrivateFileAndExistingDefault(t *testing.T) {
	for _, test := range []struct {
		server vpngate.Server
		want   string
	}{{vpngate.Server{}, "vpn\nvpn\n"}, {vpngate.Server{Username: "account", Password: "password"}, "account\npassword\n"}} {
		dir := t.TempDir()
		args, err := prepareAuthentication(test.server, dir)
		if err != nil || len(args) != 2 || args[0] != "--auth-user-pass" {
			t.Fatal("password auth arguments missing")
		}
		data, err := os.ReadFile(args[1])
		if err != nil || string(data) != test.want {
			t.Fatal("password credentials changed")
		}
		info, err := os.Stat(args[1])
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("password file not private")
		}
	}
}

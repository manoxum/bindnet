package openvpn

import (
	"bindnet/vpn-egress/internal/vpngate"
	"os"
	"path/filepath"
)

// Credenciais LEAP usam o certificado do cliente; VPN Gate e contas com senha
// mantêm o ficheiro de autenticação existente. Não se envia uma senha fictícia
// a servidores que só esperam autenticação TLS por certificado.
func prepareAuthentication(server vpngate.Server, dir string) ([]string, error) {
	if server.CertificateOnly {
		return nil, nil
	}
	username, password := "vpn", "vpn"
	if server.Username != "" {
		username, password = server.Username, server.Password
	}
	path := filepath.Join(dir, "auth")
	if err := os.WriteFile(path, []byte(username+"\n"+password+"\n"), 0600); err != nil {
		return nil, err
	}
	return []string{"--auth-user-pass", path}, nil
}

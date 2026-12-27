package gateway

import (
	"errors"
	"net"
	"regexp"
	"strings"

	"bindnet/backend/internal/pairing/meshssh/records"
)

var (
	sshUserPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,31}$`)
	// host_user: nome de utilizador POSIX; root so passa se o dono o pedir de
	// proposito (ver validateSSHAccount).
	hostUserPattern = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)
	startDirPattern = regexp.MustCompile(`^/[A-Za-z0-9._/@+-]*$`)
)

// ValidateAccount confere o mapeamento. root nunca e aceite aqui: dar a um
// no remoto privilegios de root exige entrar no sshd do host como outro
// utilizador e usar sudo, de forma consciente.
func ValidateAccount(item records.SSHPeer) error {
	if item.Username != "" && !sshUserPattern.MatchString(item.Username) {
		return errors.New("utilizador SSH inválido (minúsculas, números, - e _, 2 a 32 caracteres)")
	}
	if item.Offer && item.HostUser == "" {
		return errors.New("indique o utilizador do host a que este nó fica equivalente")
	}
	if item.HostUser != "" {
		if !hostUserPattern.MatchString(item.HostUser) {
			return errors.New("utilizador do host inválido")
		}
		if item.HostUser == "root" {
			return errors.New("o utilizador do host não pode ser root: use um utilizador normal (com sudo, se for preciso)")
		}
	}
	if item.StartDir != "" && (!startDirPattern.MatchString(item.StartDir) || strings.Contains(item.StartDir, "..")) {
		return errors.New("pasta inicial inválida (caminho absoluto, sem ..)")
	}
	if item.Target != "" {
		if _, _, err := net.SplitHostPort(item.Target); err != nil {
			return errors.New("destino do sshd inválido (host:porta)")
		}
	}
	return nil
}

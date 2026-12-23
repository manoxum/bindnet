package pairing

import (
	"bufio"
	"os"
	"sort"
	"strconv"
	"strings"
)

// hostPasswdPath e o /etc/passwd do host montado so para leitura no backend
// (docker-compose.services.yml). Nao tem senhas; serve para listar os
// utilizadores a que um no pode ficar equivalente.
var hostPasswdPath = "/host-passwd"

// HostUser e um utilizador normal do host.
type HostUser struct {
	Name  string `json:"name"`
	UID   int    `json:"uid"`
	Home  string `json:"home"`
	Shell string `json:"shell"`
}

// listHostUsers devolve os utilizadores com sessao (uid >= 1000, com shell
// de login); root e contas de sistema nunca aparecem. available=false quando
// o ficheiro nao esta montado (o painel volta a pedir o nome escrito).
func listHostUsers() (users []HostUser, available bool) {
	file, err := os.Open(hostPasswdPath)
	if err != nil {
		return nil, false
	}
	defer file.Close()
	users = []HostUser{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), ":")
		if len(fields) < 7 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		uid, err := strconv.Atoi(fields[2])
		shell := fields[6]
		if err != nil || uid < 1000 || uid >= 65534 || !hostUserPattern.MatchString(fields[0]) {
			continue
		}
		if strings.HasSuffix(shell, "/nologin") || strings.HasSuffix(shell, "/false") || shell == "" {
			continue
		}
		users = append(users, HostUser{Name: fields[0], UID: uid, Home: fields[5], Shell: shell})
	}
	sort.Slice(users, func(i, j int) bool { return users[i].Name < users[j].Name })
	return users, true
}

// hostUserExists confere o utilizador mapeado contra a lista do host (quando
// ha lista): nao se mapeia um no a um utilizador que nao existe ou de sistema.
func hostUserExists(name string) (known bool, exists bool) {
	users, available := listHostUsers()
	if !available {
		return false, true
	}
	for _, user := range users {
		if user.Name == name {
			return true, true
		}
	}
	return true, false
}

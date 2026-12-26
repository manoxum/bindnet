// Package link mantem a ligacao SNX de pe: guarda as credenciais, liga, vigia o
// tunel e volta a ligar.
package link

import (
	"encoding/json"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"bindnet/vpn-snx/internal/client"
)

// Config vive no volume privado do servico (0600); a senha nunca volta a API.
type Config struct {
	Server   string `json:"server"`
	Port     int    `json:"port,omitempty"`
	Username string `json:"username"`
	Password string `json:"password"`
	Trusted  string `json:"trusted,omitempty"`
	Enabled  bool   `json:"enabled"`
}

func (c Config) ready() bool { return c.Server != "" && c.Username != "" && c.Password != "" }

func (c Config) target() client.Target {
	return client.Target{Server: c.Server, Port: c.Port, Username: c.Username, Password: c.Password, Trusted: c.Trusted}
}

var (
	hostPattern = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]{0,251}[A-Za-z0-9])?$`)
	userPattern = regexp.MustCompile(`^[^\s\-][^\s]{0,127}$`)
)

// change aplica o que veio do painel. Senha vazia mantem a guardada, exceto se
// mudar o gateway: nunca se manda a senha de um a outro.
func (c Config) change(address, username, password string) (Config, error) {
	server, port := strings.TrimSpace(address), 0
	if host, raw, found := strings.Cut(server, ":"); found {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 65535 {
			return c, errors.New("porta do gateway invalida")
		}
		server, port = host, value
	}
	if ip, err := netip.ParseAddr(server); err == nil && !ip.Is4() || !hostPattern.MatchString(server) {
		return c, errors.New("indique o gateway como nome ou IPv4, com a porta se nao for a 443")
	}
	username = strings.TrimSpace(username)
	if !userPattern.MatchString(username) {
		return c, errors.New("utilizador invalido")
	}
	if len(password) > 256 || strings.ContainsFunc(password, unicode.IsControl) {
		return c, errors.New("senha invalida")
	}
	same := c.Server == server && c.Port == port
	if password == "" {
		if !same || c.Password == "" {
			return c, errors.New("indique a senha")
		}
		password = c.Password
	}
	next := Config{Server: server, Port: port, Username: username, Password: password, Enabled: c.Enabled}
	if same {
		next.Trusted = c.Trusted
	}
	return next, nil
}

type store struct{ path string }

func (s store) load() Config {
	var config Config
	if data, err := os.ReadFile(s.path); err == nil {
		_ = json.Unmarshal(data, &config)
	}
	return config
}

func (s store) save(config Config) error {
	data, err := json.Marshal(config)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	fresh := s.path + ".novo"
	if err := os.WriteFile(fresh, data, 0o600); err != nil {
		return err
	}
	return os.Rename(fresh, s.path)
}

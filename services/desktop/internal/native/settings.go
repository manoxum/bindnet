//go:build linux

package native

import (
	"crypto/rand"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/user"
	"slices"
	"strings"
)

const settingsFile = ConfigDir + "/bindnet.env"

// loadSettings lê a configuração instalada; na primeira vez gera as senhas.
func loadSettings(manifest Manifest, home string) (map[string]string, error) {
	env, err := readSettings()
	if errors.Is(err, os.ErrNotExist) {
		env = map[string]string{"HOME": home, "STAGE": "main", "ADMIN_USERNAME": "admin", "POSTGRES_USER": "bindnet", "POSTGRES_DB": "bindnet"}
		for _, key := range []string{"ADMIN_PASSWORD", "POSTGRES_PASSWORD", "REDIS_PASSWORD", "VPN_EGRESS_TOKEN"} {
			env[key] = rand.Text()
		}
		if link, err := os.Readlink("/etc/localtime"); err == nil {
			if _, zone, found := strings.Cut(link, "zoneinfo/"); found {
				env["TZ"] = zone
			}
		}
	} else if err != nil {
		return nil, err
	}
	env["VERSION"] = manifest.Version
	var out strings.Builder
	out.WriteString("# Bindnet sem Docker. Depois de alterar: sudo bindnet-native apply\n")
	for _, key := range slices.Sorted(maps.Keys(env)) {
		fmt.Fprintf(&out, "%s=%s\n", key, env[key])
	}
	return env, writeFile(settingsFile, out.String(), 0o600)
}

func readSettings() (map[string]string, error) {
	data, err := os.ReadFile(settingsFile)
	if err != nil {
		return nil, err
	}
	env := map[string]string{}
	for line := range strings.Lines(string(data)) {
		key, value, found := strings.Cut(strings.TrimSpace(line), "=")
		if found && !strings.HasPrefix(key, "#") {
			env[key] = value
		}
	}
	return env, nil
}

// Credentials devolve o utilizador e a senha com que o painel foi criado.
func Credentials() (string, string, error) {
	env, err := readSettings()
	return env["ADMIN_USERNAME"], env["ADMIN_PASSWORD"], err
}

// invokingHome é a pasta de quem pediu a instalação, não a do root.
func invokingHome() string {
	for _, key := range []string{"PKEXEC_UID", "SUDO_UID"} {
		if account, err := user.LookupId(os.Getenv(key)); err == nil {
			return account.HomeDir
		}
	}
	return "/root"
}

// Package local le e importa perfis e contas VPN privados do operador.
package local

import (
	"bindnet/vpn-egress/internal/vpngate/relay"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type AccountProfile struct {
	Profile  string `json:"profile"`
	Username string `json:"username"`
	Password string `json:"password"`
	Provider string `json:"provider"`
}

func Account(data []byte) (relay.Server, error) {
	var a AccountProfile
	if json.Unmarshal(data, &a) != nil || a.Username == "" || a.Password == "" || len(a.Username) > 256 || len(a.Password) > 256 ||
		strings.ContainsAny(a.Username+a.Password, "\r\n\x00") || len(a.Provider) > 64 {
		return relay.Server{}, fmt.Errorf("invalid private VPN account")
	}
	s, err := LocalProfile(a.Profile)
	if err != nil {
		return relay.Server{}, err
	}
	s.Username, s.Password, s.Provider = a.Username, a.Password, a.Provider
	return s, nil
}

// Credentials enter through stdin and remain only in the private named volume.
func ImportAccount(dir string, data []byte) (relay.Server, error) {
	s, err := Account(data)
	if err != nil {
		return relay.Server{}, err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return relay.Server{}, err
	}
	encoded, _ := json.Marshal(AccountProfile{Profile: s.Profile, Username: s.Username, Password: s.Password, Provider: s.Provider})
	f, err := os.CreateTemp(dir, ".account-*")
	if err != nil {
		return relay.Server{}, err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(encoded)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(f.Name(), filepath.Join(dir, s.ID+".json"))
	}
	return s, err
}

// Renew only managed public accounts matched to the same relay endpoint.
// Operator accounts from other providers and relay identities are preserved.
func RefreshAccounts(dir string, feed []relay.Server) error {
	local, err := ReadLocal(dir)
	if err != nil {
		return err
	}
	for _, old := range local {
		if old.Provider != "vpnbook" {
			continue
		}
		for _, fresh := range feed {
			if fresh.Provider != old.Provider || fresh.IP != old.IP || fresh.Port != old.Port || fresh.Protocol != old.Protocol {
				continue
			}
			data, _ := json.Marshal(AccountProfile{Profile: fresh.Profile, Username: fresh.Username, Password: fresh.Password, Provider: fresh.Provider})
			if _, err := ImportAccount(dir, data); err != nil {
				return err
			}
			break
		}
	}
	return nil
}

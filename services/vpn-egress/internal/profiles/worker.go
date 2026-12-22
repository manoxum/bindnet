package profiles

import (
	"bindnet/vpn-egress/internal/vpngate"
	"fmt"
	"strings"
)

// InstallWorker retains the exact profile ID used by extension policy and revalidates directives.
func (s *Store) InstallWorker(server vpngate.Server) error {
	if !validID(server.ID) {
		return fmt.Errorf("invalid worker profile ID")
	}
	clean, err := vpngate.LocalProfile(server.Profile)
	if err != nil {
		return err
	}
	if strings.ContainsAny(server.Username+server.Password, "\r\n\x00") {
		return fmt.Errorf("invalid credentials")
	}
	clean.ID, clean.Country, clean.Provider = server.ID, server.Country, "uploaded"
	clean.Username, clean.Password = server.Username, server.Password
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.write(saved{Metadata: Metadata{ID: clean.ID, Name: clean.ID, Country: clean.Country, Provider: "uploaded", HasCredentials: clean.Username != ""}, Server: clean})
}

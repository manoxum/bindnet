package tunnel

import (
	"bindnet/vpn-egress/internal/providers"
	"bindnet/vpn-egress/internal/vpngate"
	"encoding/json"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDashboardOnlyExposesPublicRelayMetadataAndStableConnectionStart(t *testing.T) {
	m, _ := readyWorker(t, 0, "US")
	m.pool.Records[0].Server.ID = "specific-server"
	m.pool.Records[0].Server.Username, m.pool.Records[0].Server.Password = "private-user", "private-password"
	m.pool.Records[0].Server.Profile = "private-inline-key"
	connected := m.connectedAt
	status := m.Status()
	data, err := json.Marshal(status)
	if err != nil || status["currentServerId"] != "specific-server" || status["connectedAt"] != connected {
		t.Fatal("dashboard lost the current connection identity", err, status)
	}
	for _, secret := range []string{"private-user", "private-password", "private-inline-key"} {
		if strings.Contains(string(data), secret) {
			t.Fatal("dashboard exposed private profile content")
		}
	}
	if err := m.verify(t.Context(), 0, netip.MustParseAddr("9.9.9.9")); err != nil || m.connectedAt != connected {
		t.Fatal("periodic health refresh reset uptime", err)
	}
}

func TestProviderToggleAffectsFutureCandidatesAndNeverRevokesActiveLease(t *testing.T) {
	m, _ := readyWorker(t, 0, "US")
	if _, err := providers.SetEnabled(m.dataRoot, "vpngate", false); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	index := m.nextCandidate()
	m.mu.Unlock()
	if index != -1 || !m.Ready() || m.lease.Err() != nil {
		t.Fatal("provider preference selected a disabled relay or revoked live connection")
	}
	m.pool.Records = append(m.pool.Records, vpngate.Record{Server: vpngate.Server{ID: "manual", Country: "US", Local: true}, RetryAt: time.Now()})
	if err := os.WriteFile(filepath.Join(m.dataRoot, "providers.json"), []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	index = m.nextCandidate()
	m.mu.Unlock()
	if index != 1 {
		t.Fatal("invalid public preferences blocked an operator's private relay", index)
	}
}

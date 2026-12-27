package store

import (
	"testing"

	"bindnet/backend/internal/vpn/policies"
)

func TestSettingsValidateRejectsPrivateDNS(t *testing.T) {
	for _, dns := range []string{"192.168.1.1", "127.0.0.1", "x", ""} {
		if _, err := (Settings{DefaultPolicy: policies.Policy{Mode: "direct"}, DNS: dns}).Validate(); err == nil {
			t.Errorf("dns %q devia ser recusado", dns)
		}
	}
}

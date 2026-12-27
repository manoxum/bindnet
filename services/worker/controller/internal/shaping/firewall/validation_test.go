package firewall

import "testing"

func TestIsValidHostOrCIDR(t *testing.T) {
	for _, ok := range []string{"1.2.3.4", "10.0.0.0/24", "192.168.1.255"} {
		if !isValidHostOrCIDR(ok) {
			t.Fatalf("%q deveria ser valido", ok)
		}
	}
	for _, bad := range []string{"", "999.1.1.1", "abc", "10.0.0.0/40"} {
		if isValidHostOrCIDR(bad) {
			t.Fatalf("%q deveria ser invalido", bad)
		}
	}
}

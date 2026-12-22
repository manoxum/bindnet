package dns

import "testing"

func TestNormalizePeerAddresses(t *testing.T) {
	got, err := normalizePeerAddresses([]string{"10.0.0.2:8531", "https://Ahmed.Example.org/", "https://ahmed.example.org:8443"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"10.0.0.2:8531", "https://ahmed.example.org", "https://ahmed.example.org:8443"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	for _, bad := range []string{"http://ahmed.example.org", "https://10.0.0.2", "10.0.0.2:8531/x", "https://ahmed.example.org/path", "ftp://x.y"} {
		if _, err := normalizePeerAddresses([]string{bad}); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

package dnsfilter

import "testing"

func TestNormalizeDomains(t *testing.T) {
	got, err := normalizeDomains([]string{" Ads.Example.COM. ", "ads.example.com", "", "sub_x.tracker.io"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "ads.example.com" || got[1] != "sub_x.tracker.io" {
		t.Fatalf("normalizacao inesperada: %v", got)
	}
	for _, bad := range []string{"exa mple.com", "-bad.com", "a..b", "http://x.com"} {
		if _, err := normalizeDomains([]string{bad}); err == nil {
			t.Errorf("esperava erro para %q", bad)
		}
	}
}

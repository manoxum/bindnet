package vpngate

import (
	"os"
	"testing"
)

func TestOfficialFeedDownloadedSeparately(t *testing.T) {
	path := os.Getenv("VPNGATE_FEED_FIXTURE")
	if path == "" {
		t.Skip("optional official HTTPS feed file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	servers, err := Parse(string(data))
	if err != nil {
		t.Fatal(err)
	}
	t.Log("validated public OpenVPN candidates:", len(servers))
	if len(servers) < 10 {
		t.Fatal("official feed did not yield a useful pool")
	}
}

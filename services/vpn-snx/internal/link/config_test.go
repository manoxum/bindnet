package link

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestConfigChange(t *testing.T) {
	old := Config{Server: "g", Username: "ana", Password: "x", Trusted: "AA", Enabled: true}
	if got, err := old.change("g", "rui", ""); err != nil || got.Password != "x" || got.Trusted != "AA" || got.Username != "rui" || !got.Enabled {
		t.Fatal(got, err)
	}
	if _, err := old.change("outro", "ana", ""); err == nil {
		t.Fatal("a senha guardada nunca vai para outro gateway")
	}
	if got, err := old.change("outro:4443", "ana", "y"); err != nil || got.Trusted != "" || got.Port != 4443 {
		t.Fatal(got, err)
	}
	for _, bad := range [][3]string{{"-d", "a", "x"}, {"g h", "a", "x"}, {"g:0", "a", "x"}, {"::1", "a", "x"}, {"g", "-c", "x"}, {"g", "a b", "x"}, {"g", "", "x"}, {"", "a", "x"}, {"g", "a", "x\ny"}} {
		if _, err := (Config{}).change(bad[0], bad[1], bad[2]); err == nil {
			t.Errorf("devia recusar %q", bad)
		}
	}
}

func TestTunnelFrom(t *testing.T) {
	var routes []route
	must(t, json.Unmarshal([]byte(`[{"dst":"default","gateway":"10.91.0.1","dev":"eth0"},{"dst":"10.91.0.0/24","dev":"eth0"},
		{"dst":"172.16.10.6","dev":"tunsnx"},{"dst":"10.20.0.0/16","dev":"tunsnx"},{"dst":"10.20.0.0/16","dev":"tunsnx"},{"dst":"default","dev":"tunsnx"},{"dst":"0.0.0.0/1","dev":"tunsnx"}]`), &routes))
	got := tunnelFrom(routes)
	if got.Device != "tunsnx" || strings.Join(got.Networks, " ") != "10.20.0.0/16 172.16.10.6/32" || strings.Join(got.Skipped, " ") != "default 0.0.0.0/1" {
		t.Fatalf("%+v", got)
	}
	if tunnelFrom(routes[:2]) != nil {
		t.Fatal("sem tunel")
	}
}

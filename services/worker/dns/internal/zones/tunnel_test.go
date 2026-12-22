package zones

import (
	"testing"

	"bindnet/dns-provider/internal/core"
)

func tunnelTestConfig() *core.Config {
	routes := core.NewTable()
	routes.Replace(map[string]core.Route{
		"ahmed.bnet.com": {Domain: "ahmed.bnet.com", Owner: "Ahmed", NextHop: "10.234.2.140",
			NextHops: []string{"10.234.2.140", "192.168.15.1"}, Source: "10.234.2.140:8531", State: core.StateOK},
		"flowcore.ahmed.bnet.com": {Domain: "flowcore.ahmed.bnet.com", Owner: "Ahmed", NextHop: "10.234.2.140",
			Source: "10.234.2.140:8531", State: core.StateOK},
	})
	return &core.Config{
		TLDs:        map[string]bool{"local.com": true},
		DomainZones: map[string]bool{"xcosta.bnet.com": true},
		NginxHosts:  map[string]bool{},
		NginxZones:  map[string]bool{},
		Routes:      routes,
	}
}

func TestRemoteRouteWithoutTunnelIsForwarded(t *testing.T) {
	_, kind, hops := For("flowcore.ahmed.bnet.com.", tunnelTestConfig())
	if kind != Remote || len(hops) == 0 {
		t.Fatalf("sem tunel o nome remoto deve ser encaminhado: kind=%v hops=%v", kind, hops)
	}
}

func TestTunneledZoneAnswersLocallyForAllNamesBelowIt(t *testing.T) {
	cfg := tunnelTestConfig()
	cfg.SetTunnels([]string{"ahmed.bnet.com"})
	for _, name := range []string{"ahmed.bnet.com.", "flowcore.ahmed.bnet.com.", "app.flowcore.ahmed.bnet.com."} {
		if _, kind, _ := For(name, cfg); kind != Tunneled {
			t.Fatalf("For(%s) kind=%v, want Tunneled", name, kind)
		}
	}
	if _, kind, _ := For("outro.bnet.com.", cfg); kind == Tunneled {
		t.Fatal("nome fora da zona do tunel nao pode ser Tunneled")
	}
}

package steer

import (
	"net/netip"
	"strings"
	"testing"

	"bindnet/worker/internal/vpnsteer/hostnet"
)

func TestBuildPlanValidates(t *testing.T) {
	good := applyRequest{Interface: "wlan0", Enabled: true, Gateway: "10.91.0.30", DNS: "1.1.1.1",
		Clients: []Client{{IP: "10.91.2.5", Slot: 0}, {IP: "10.91.2.6", Slot: -1}}}
	if _, err := buildPlan(good); err != nil {
		t.Fatal(err)
	}
	bad := map[string]applyRequest{
		"dns privado":     {Interface: "w", Gateway: "10.91.0.30", DNS: "192.168.1.1"},
		"gateway publico": {Interface: "w", Gateway: "8.8.8.8", DNS: "1.1.1.1"},
		"cliente publico": {Interface: "w", Gateway: "10.91.0.30", DNS: "1.1.1.1", Clients: []Client{{IP: "8.8.8.8"}}},
		"slot invalido":   {Interface: "w", Gateway: "10.91.0.30", DNS: "1.1.1.1", Clients: []Client{{IP: "10.91.2.5", Slot: 9}}},
		"ip repetido":     {Interface: "w", Gateway: "10.91.0.30", DNS: "1.1.1.1", Clients: []Client{{IP: "10.91.2.5"}, {IP: "10.91.2.5"}}},
		"cliente=gateway": {Interface: "w", Gateway: "10.91.0.30", DNS: "1.1.1.1", Clients: []Client{{IP: "10.91.0.30"}}},
		"injecao":         {Interface: "w", Gateway: "10.91.0.30", DNS: "1.1.1.1", Clients: []Client{{IP: "10.91.2.5 -j ACCEPT"}}},
		"sem interface":   {Gateway: "10.91.0.30", DNS: "1.1.1.1"},
	}
	for name, req := range bad {
		if _, err := buildPlan(req); err == nil {
			t.Errorf("%s devia ser recusado", name)
		}
	}
}

func TestParseRulesOnlyOurBand(t *testing.T) {
	out := "0:\tfrom all lookup local\n17000:\tfrom 10.91.2.5 lookup 1900\n17002:\tfrom 10.91.2.6/32 lookup 1902\n" +
		"17100:\tfrom 10.91.2.5 prohibit\n17001:\tfrom 10.91.2.7 lookup 1999\n32766:\tfrom all lookup main\n" +
		"16990:\tfrom 10.91.2.5 lookup main suppress_prefixlength 0\n16990:\tfrom all lookup main suppress_prefixlength 0\n"
	got := parseRules(out)
	for _, want := range []string{"10.91.2.5 lookup 0", "10.91.2.6 lookup 2", "10.91.2.5 prohibit", "10.91.2.5 suppress"} {
		if !got[want] {
			t.Errorf("falta %q em %v", want, got)
		}
	}
	if len(got) != 4 {
		t.Errorf("regras alheias ou inconsistentes entraram: %v", got)
	}
}

func TestSyncRulesOrder(t *testing.T) {
	var calls []string
	old := hostnet.Run
	defer func() { hostnet.Run = old }()
	hostnet.Run = func(_ string, name string, args ...string) (string, error) {
		calls = append(calls, strings.Join(args, " "))
		if len(args) > 2 && args[2] == "show" {
			return "17001:\tfrom 10.91.2.9 lookup 1901\n16990:\tfrom 10.91.2.9 lookup main suppress_prefixlength 0\n17100:\tfrom 10.91.2.9 prohibit\n", nil
		}
		return "", nil
	}
	if err := syncRules([]Client{{IP: "10.91.2.5", Slot: 0}}); err != nil {
		t.Fatal(err)
	}
	idx := func(sub string) int { return strings.Index(strings.Join(calls, "\n"), sub) }
	order := []int{
		idx("rule add from 10.91.2.5/32 priority 17100 prohibit"),
		idx("rule add from 10.91.2.5/32 priority 16990 lookup main suppress_prefixlength 0"),
		idx("rule add from 10.91.2.5/32 priority 17000 lookup 1900"),
		idx("rule del from 10.91.2.9/32 priority 17001 lookup 1901"),
		idx("rule del from 10.91.2.9/32 priority 16990"),
		idx("rule del from 10.91.2.9/32 priority 17100 prohibit"),
	}
	for i := 1; i < len(order); i++ {
		if order[i-1] < 0 || order[i] < order[i-1] {
			t.Fatalf("ordem errada (%v):\n%s", order, strings.Join(calls, "\n"))
		}
	}
}

func TestRestoreInputKillSwitchAndOrder(t *testing.T) {
	p := Plan{APIface: "ap0", Bridge: "br-x", DNS: netip.MustParseAddr("1.1.1.1"),
		clients: []Client{{IP: "10.91.2.5", Slot: 1}, {IP: "10.91.2.6", Slot: -1}}}
	in := RestoreInput(p)
	for _, want := range []string{
		"-F BINDNET-VPN-KILL\n", "-F BINDNET-VPN-FWD\n", "-F BINDNET-VPN-DNS\n",
		"-A BINDNET-VPN-KILL -d 192.168.0.0/16 -j RETURN",
		"-A BINDNET-VPN-KILL -s 10.91.2.5 ! -o br-x -j DROP",
		"-A BINDNET-VPN-KILL -s 10.91.2.6 ! -o br-x -j DROP",
		"-A BINDNET-VPN-FWD -i ap0 -s 10.91.2.5 -o br-x -j ACCEPT",
		"-s 10.91.2.5 -p udp --dport 53 -j DNAT --to-destination 1.1.1.1:53",
	} {
		if !strings.Contains(in, want) {
			t.Errorf("falta %q em:\n%s", want, in)
		}
	}
	if strings.Contains(in, "-s 10.91.2.6 -i") || strings.Contains(in, "-s 10.91.2.6 -p") {
		t.Errorf("cliente sem tunel nao pode ter ACCEPT nem DNAT:\n%s", in)
	}
	if strings.Contains(in, "KILL -s 10.91.2.5 ! -o br-x -j ACCEPT") || strings.Contains(in, "BINDNET-VPN-KILL") && strings.Contains(in, "KILL -i ap0") {
		t.Error("o chain KILL nunca aceita")
	}
}

func TestJumpAfterHotspotGate(t *testing.T) {
	old := hostnet.Run
	defer func() { hostnet.Run = old }()
	var listing string
	var calls []string
	hostnet.Run = func(_ string, name string, args ...string) (string, error) {
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "-S FORWARD") {
			return listing, nil
		}
		calls = append(calls, joined)
		return "", nil
	}
	listing = "-P FORWARD ACCEPT\n-A FORWARD -j BINDNET-VPN-KILL\n-A FORWARD -i ap0 -o eth0 -j BINDNET-WAN\n-A FORWARD -j BINDNET-HOTSPOT\n-A FORWARD -j DOCKER-USER\n"
	if err := EnsureJumpAfterHotspot(); err != nil {
		t.Fatal(err)
	}
	if got := calls[len(calls)-1]; !strings.Contains(got, "-I FORWARD 4") || !strings.Contains(got, "-j BINDNET-VPN-FWD") {
		t.Fatalf("o ACCEPT tem de ficar na posicao 4 (logo apos o gate): %v", calls)
	}
	calls = nil
	listing = "-A FORWARD -j BINDNET-HOTSPOT\n-A FORWARD -m comment --comment bn-vpn-jump -j BINDNET-VPN-FWD\n"
	if err := EnsureJumpAfterHotspot(); err != nil || len(calls) != 0 {
		t.Fatalf("ja esta bem posicionado, nada a fazer: %v %v", err, calls)
	}
	listing = "-A FORWARD -j DOCKER-USER\n"
	if err := EnsureJumpAfterHotspot(); err == nil {
		t.Fatal("sem o gate do hotspot tem de falhar (fail-closed)")
	}
}

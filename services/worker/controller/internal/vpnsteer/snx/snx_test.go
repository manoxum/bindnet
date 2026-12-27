package snx

import (
	"net/netip"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"bindnet/worker/internal/vpnsteer/hostnet"
	"bindnet/worker/internal/vpnsteer/steer"
)

func TestBuildSnxPlanValidates(t *testing.T) {
	good := snxRequest{Interface: "ap0", Gateway: "10.91.0.31", Networks: []string{"10.20.0.0/16", "192.0.2.7/32"}, Clients: []string{"10.91.2.5"}, Host: true}
	if _, err := buildSnxPlan(good); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*snxRequest){
		"gateway publico":  func(r *snxRequest) { r.Gateway = "8.8.8.8" },
		"toda a internet":  func(r *snxRequest) { r.Networks = []string{"0.0.0.0/0"} },
		"metade":           func(r *snxRequest) { r.Networks = []string{"128.0.0.0/1"} },
		"loopback":         func(r *snxRequest) { r.Networks = []string{"127.0.0.0/8"} },
		"injecao na rede":  func(r *snxRequest) { r.Networks = []string{"10.0.0.0/8 -j ACCEPT"} },
		"cliente publico":  func(r *snxRequest) { r.Clients = []string{"8.8.8.8"} },
		"cliente repetido": func(r *snxRequest) { r.Clients = []string{"10.91.2.5", "10.91.2.5"} },
		"cliente=gateway":  func(r *snxRequest) { r.Clients = []string{"10.91.0.31"} },
		"sem interface":    func(r *snxRequest) { r.Interface = "" },
	} {
		req := good
		change(&req)
		if _, err := buildSnxPlan(req); err == nil {
			t.Errorf("%s devia ser recusado", name)
		}
	}
}

// TestSnxOnKernel corre num espaco de rede proprio e so quando pedido:
// docker run --rm --network none --cap-add NET_ADMIN -e BINDNET_NETNS_TEST=1, com a
// imagem do worker e o binario de "go test -c".
func TestSnxOnKernel(t *testing.T) {
	if os.Getenv("BINDNET_NETNS_TEST") == "" {
		t.Skip("precisa de um espaco de rede isolado")
	}
	sh := func(command string) string {
		t.Helper()
		out, err := exec.Command("sh", "-ec", command).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v %s", command, err, out)
		}
		return string(out)
	}
	if links := strings.Count(sh("ip -o link"), "\n"); links > 1 {
		t.Fatal("isto nao e um espaco de rede vazio")
	}
	sh(`ip link set lo up; ip link add name brx type dummy; ip addr add 10.91.0.1/24 dev brx; ip link set brx up
		ip link add name ap0 type dummy; ip addr add 10.91.2.1/24 dev ap0; ip link set ap0 up
		ip link add name lan type dummy; ip addr add 10.20.5.2/24 dev lan; ip link set lan up; ip route add default via 10.20.5.1
		iptables -N BINDNET-HOTSPOT; iptables -A FORWARD -j BINDNET-HOTSPOT; iptables -A FORWARD -j DROP`)
	resolve := func(name string) (string, error) { return name, nil }
	apply := func(clients []string, networks ...string) []Conflict {
		t.Helper()
		plan, err := buildSnxPlan(snxRequest{Interface: "ap0", Gateway: "10.91.0.31", Networks: networks, Clients: clients, Host: true})
		if err != nil {
			t.Fatal(err)
		}
		conflicts, err := snxApply(plan, "ap0", resolve)
		if err != nil {
			t.Fatal(err)
		}
		return conflicts
	}
	before := sh("ip rule; iptables -S")
	clients := []string{"10.91.2.5"}
	conflicts := apply(clients, "10.0.0.0/8", "192.0.2.7/32")
	state := sh("ip rule; ip route show table 1910; iptables -S")
	apply(clients, "192.0.2.7/32", "10.0.0.0/8")
	if again := sh("ip rule; ip route show table 1910; iptables -S"); !sameLines(again, state) {
		t.Fatalf("repetir mudou o estado:\n%s\n---\n%s", state, again)
	}
	if want := (Conflict{Network: "10.0.0.0/8", Local: "10.20.5.0/24", Device: "lan"}); !slices.Contains(conflicts, want) {
		t.Fatalf("falta o conflito %v em %v", want, conflicts)
	}
	for target, want := range map[string]string{
		"10.30.0.1": "via 10.91.0.31 dev brx", "192.0.2.7": "via 10.91.0.31 dev brx",
		"10.20.5.9": "dev lan", "1.1.1.1": "via 10.20.5.1 dev lan",
		"10.30.0.1 from 10.91.2.5 iif ap0": "via 10.91.0.31 dev brx",
	} {
		if got := sh("ip route get " + target); !strings.Contains(got, want) {
			t.Errorf("%s: %s, devia ir %s", target, got, want)
		}
	}
	if got := sh("ip route get 192.0.2.7 from 10.91.2.6 iif ap0 || true"); strings.Contains(got, "10.91.0.31") {
		t.Errorf("um dispositivo nao escolhido foi encaminhado: %s", got)
	}

	// A VPN dos clientes liga-se depois: fica logo a seguir ao gate e nos atras dela.
	if _, err := hostnet.Run(steer.RestoreInput(steer.Plan{APIface: "ap0", Bridge: "brx", DNS: netip.MustParseAddr("1.1.1.1")}), "iptables-restore", "--noflush", "-w"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := steer.EnsureJumpAfterHotspot(); err != nil {
			t.Fatal(err)
		}
		apply(clients, "10.0.0.0/8")
	}
	rules, _ := hostnet.ChainRules("", "FORWARD")
	if len(rules) != 4 || hostnet.JumpIndex(rules, hostnet.HotspotChain) != 0 || hostnet.JumpIndex(rules, steer.FwdChain) != 1 || hostnet.JumpIndex(rules, snxChain) != 2 {
		t.Fatalf("ordem errada: %v", rules)
	}
	if got := sh("ip route show table 1910"); strings.Contains(got, "192.0.2.7") {
		t.Errorf("rota antiga ficou: %s", got)
	}
	hostnet.RemoveJump("", "FORWARD", steer.FwdChain)
	sh("for c in VPN-KILL VPN-FWD; do iptables -F BINDNET-$c; iptables -X BINDNET-$c; done")
	apply(nil, "10.0.0.0/8")
	if got := sh("iptables -S"); strings.Contains(got, "SNX") {
		t.Errorf("sem dispositivos o firewall devia sair: %s", got)
	}
	snxTeardown()
	if after := sh("ip rule; iptables -S"); after != before {
		t.Fatalf("ficaram restos:\n%s", after)
	}
}

func sameLines(a, b string) bool {
	x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
	slices.Sort(x)
	slices.Sort(y)
	return slices.Equal(x, y)
}

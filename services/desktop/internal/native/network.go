//go:build linux

package native

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/netip"
	"os"
	"slices"
	"strings"
)

// Network é o plano da rede interna: um endereço por serviço, os nomes e as portas publicadas.
type Network struct {
	Members []Member          `json:"members"`
	Names   map[string]string `json:"names"`
	Ports   []Publish         `json:"ports"`
}

type Member struct {
	Service string            `json:"service"`
	Address string            `json:"address"`
	Sysctls map[string]string `json:"sysctls,omitempty"`
}

type Publish struct {
	Address   string `json:"address,omitempty"` // vazio: qualquer endereço deste computador
	Published string `json:"published"`
	To        string `json:"to"`
	Target    string `json:"target"`
}

const networkFile = ConfigDir + "/network.json"

// Plan atribui os endereços: os fixos do compose e, para os outros, os primeiros livres a partir de .40.
func Plan(manifest Manifest, env map[string]string) (Network, error) {
	plan := Network{Names: map[string]string{}}
	used, next := map[string]bool{bridgeIP: true}, netip.MustParseAddr("10.91.0.40")
	addresses := map[string]string{}
	var free []string
	for _, name := range manifest.Names() {
		service := manifest.Compose.Services[name]
		if service.NetworkMode == "host" {
			continue
		}
		address := ""
		for _, network := range service.Networks {
			if network != nil && network.Address != "" {
				address = Expand(network.Address, env)
			}
		}
		if address == "" {
			free = append(free, name)
			continue
		}
		if parsed, err := netip.ParseAddr(address); err != nil || !netip.MustParsePrefix("10.91.0.0/24").Contains(parsed) || used[address] {
			return plan, fmt.Errorf("endereço inválido ou repetido em %s: %s", name, address)
		}
		addresses[name], used[address] = address, true
	}
	for _, name := range free {
		for used[next.String()] {
			next = next.Next()
		}
		addresses[name], used[next.String()] = next.String(), true
	}
	for _, name := range slices.Sorted(maps.Keys(addresses)) {
		service := manifest.Compose.Services[name]
		plan.Members = append(plan.Members, Member{name, addresses[name], service.Sysctls})
		plan.Names[name] = addresses[name]
		for _, network := range service.Networks {
			if network != nil {
				for _, alias := range network.Aliases {
					plan.Names[strings.ToLower(Expand(alias, env))] = addresses[name]
				}
			}
		}
		for _, port := range service.Ports {
			plan.Ports = append(plan.Ports, Publish{port.Address, Expand(port.Published, env), addresses[name], Expand(port.Target, env)})
		}
	}
	return plan, nil
}

func loadNetwork() (Network, error) {
	var plan Network
	data, err := os.ReadFile(networkFile)
	if err == nil {
		err = json.Unmarshal(data, &plan)
	}
	return plan, err
}

const (
	natChain    = "BINDNET-NATIVE"
	filterChain = "BINDNET-NATIVE-FWD"
	inputChain  = "BINDNET-NATIVE-IN"
)

// rules são as regras de firewall, na forma de argumentos do iptables. Reproduzem as do Docker para
// uma rede bridge: portas publicadas por DNAT, saída com o endereço do computador e nada mais entra.
func (n Network) rules() [][]string {
	var rules [][]string
	add := func(line string) { rules = append(rules, strings.Fields(line)) }
	for _, port := range n.Ports {
		match := "-m addrtype --dst-type LOCAL"
		if port.Address != "" {
			match = "-d " + port.Address + "/32"
		}
		add(fmt.Sprintf("-t nat -A %s %s -p tcp --dport %s -j DNAT --to-destination %s:%s", natChain, match, port.Published, port.To, port.Target))
	}
	add("-t nat -A " + natChain + "-OUT -s 10.91.0.0/24 ! -o " + bridgeName + " -j MASQUERADE")
	// Entre serviços por uma porta publicada: sem isto a resposta não voltava pelo computador.
	add("-t nat -A " + natChain + "-OUT -s 10.91.0.0/24 -o " + bridgeName + " -m conntrack --ctstate DNAT -j MASQUERADE")
	// O navegador deste computador também entra por 127.0.0.1.
	add("-t nat -A " + natChain + "-OUT -s 127.0.0.0/8 -o " + bridgeName + " -j MASQUERADE")
	// …mas um serviço não pode, pela ponte, chegar ao que só escuta em 127.0.0.1.
	add("-A " + inputChain + " -i " + bridgeName + " -d 127.0.0.0/8 -m conntrack ! --ctstate RELATED,ESTABLISHED,DNAT -j DROP")
	add("-A " + filterChain + " -o " + bridgeName + " -m conntrack --ctstate RELATED,ESTABLISHED,DNAT -j ACCEPT")
	add("-A " + filterChain + " -i " + bridgeName + " -j ACCEPT")
	add("-A " + filterChain + " -o " + bridgeName + " -j DROP")
	return rules
}

// hooks ligam as nossas cadeias às do sistema.
var hooks = []string{
	"-t nat %s PREROUTING -j " + natChain,
	"-t nat %s OUTPUT -j " + natChain,
	"-t nat %s POSTROUTING -j " + natChain + "-OUT",
	"%s FORWARD -j " + filterChain,
	"%s INPUT -j " + inputChain,
}

var chains = []string{"-t nat %s " + natChain, "-t nat %s " + natChain + "-OUT", "%s " + filterChain, "%s " + inputChain}

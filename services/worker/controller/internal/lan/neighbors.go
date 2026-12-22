// Package lan expoe ao backend operacoes de rede local de leitura (tabela
// ARP do host, para o inventario) e o envio de pacotes Wake-on-LAN. Nada
// aqui altera configuracao de rede do host.
package lan

import (
	"bufio"
	"io"
	"os"
	"strings"

	"bindnet/worker/internal/network"
)

// Neighbor e uma entrada valida da tabela ARP do host.
type Neighbor struct {
	IP        string `json:"ip"`
	MAC       string `json:"mac"`
	Interface string `json:"interface"`
}

const arpTablePath = "/proc/net/arp"

// ReadNeighbors le /proc/net/arp e devolve so as entradas completas
// (flag 0x2), ignorando interfaces virtuais do Docker.
func ReadNeighbors() ([]Neighbor, error) {
	file, err := os.Open(arpTablePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return parseARPTable(file)
}

func parseARPTable(reader io.Reader) ([]Neighbor, error) {
	neighbors := []Neighbor{}
	scanner := bufio.NewScanner(reader)
	first := true
	for scanner.Scan() {
		if first {
			first = false // cabecalho
			continue
		}
		fields := strings.Fields(scanner.Text())
		if len(fields) < 6 {
			continue
		}
		ip, flags, rawMAC, iface := fields[0], fields[2], fields[3], fields[5]
		if flags != "0x2" && flags != "0x6" {
			continue
		}
		if skipInterface(iface) {
			continue
		}
		mac, err := network.NormalizeMAC(rawMAC)
		if err != nil || mac == "00:00:00:00:00:00" {
			continue
		}
		neighbors = append(neighbors, Neighbor{IP: ip, MAC: mac, Interface: iface})
	}
	return neighbors, scanner.Err()
}

func skipInterface(name string) bool {
	return name == "lo" || name == "docker0" || strings.HasPrefix(name, "br-") || strings.HasPrefix(name, "veth")
}

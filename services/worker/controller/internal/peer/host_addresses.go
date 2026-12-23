package peer

import (
	"encoding/json"
	"net"
	"net/http"
	"sort"
)

// hostAddressesResponse sao os enderecos deste computador (o backend corre
// numa ponte Docker e nao os ve): os IPv4 de rede (fora loopback, pontes e
// interfaces virtuais) e, se pedido, o IP de origem que o host usa para
// chegar a um destino.
type hostAddressesResponse struct {
	Addresses []string `json:"addresses"`
	Source    string   `json:"source,omitempty"`
}

func handleHostAddresses(w http.ResponseWriter, r *http.Request) {
	interfaces, err := net.Interfaces()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	response := hostAddressesResponse{Addresses: []string{}}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || isVirtualScanInterface(iface.Name) {
			continue
		}
		addresses, _ := iface.Addrs()
		for _, address := range addresses {
			if ip, _, ok := ipv4NetworkFromAddr(address); ok {
				response.Addresses = append(response.Addresses, ip.String())
			}
		}
	}
	sort.Strings(response.Addresses)
	if destination := net.ParseIP(r.URL.Query().Get("to")); destination != nil && destination.To4() != nil {
		response.Source = sourceTowards(destination)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// sourceTowards devolve o IP de origem que o sistema escolhe para chegar a
// destination (um socket UDP "ligado" nao envia nada).
func sourceTowards(destination net.IP) string {
	conn, err := net.Dial("udp4", net.JoinHostPort(destination.String(), "9"))
	if err != nil {
		return ""
	}
	defer conn.Close()
	if address, ok := conn.LocalAddr().(*net.UDPAddr); ok {
		return address.IP.String()
	}
	return ""
}

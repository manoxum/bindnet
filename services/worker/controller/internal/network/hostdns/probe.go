package hostdns

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"time"
)

type dnsTestRequest struct {
	Hostname string `json:"hostname"`
	Server   string `json:"server"` // normalmente HOTSPOT_GATEWAY
}

type dnsTestResponse struct {
	Addresses []string `json:"addresses"`
	Error     string   `json:"error,omitempty"`
}

// HandleDNSTest consulta o dns-provider diretamente pelo endereco onde
// ele escuta - so o worker (network_mode: host) alcanca esse endereco.
func HandleDNSTest(w http.ResponseWriter, r *http.Request) {
	var req dnsTestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Hostname == "" || req.Server == "" {
		http.Error(w, "campos 'hostname' e 'server' obrigatorios", http.StatusBadRequest)
		return
	}

	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: 3 * time.Second}
			return d.DialContext(ctx, "udp", net.JoinHostPort(req.Server, "53"))
		},
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	addresses, err := resolver.LookupHost(ctx, req.Hostname)
	response := dnsTestResponse{Addresses: addresses}
	if err != nil {
		response.Error = err.Error()
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

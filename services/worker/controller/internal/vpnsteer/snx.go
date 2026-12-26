package vpnsteer

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/netip"
)

// snxRequest e o estado desejado COMPLETO da rede interna (SNX): as redes que o
// gateway anunciou e quem pode chegar la. O resto do trafego nao e tocado.
type snxRequest struct {
	Interface string   `json:"interface"` // so precisa de vir quando ha clientes
	Gateway   string   `json:"gateway"`
	Networks  []string `json:"networks"`
	Clients   []string `json:"clients"`
	Host      bool     `json:"host"`
}

// Conflict e uma rota deste computador que vence a rede interna.
type Conflict struct {
	Network string `json:"network"`
	Local   string `json:"local"`
	Device  string `json:"device"`
}

type snxPlan struct {
	apIface  string
	bridge   string
	gateway  netip.Addr
	networks []netip.Prefix
	clients  []string
	host     bool
}

const (
	maxSnxNetworks = 512
	widestNetwork  = 8 // mais larga do que isto ja e "a internet toda"
)

// RegisterSnxRoutes expoe POST /vpn/snx/apply, sem comando nem filtro livre.
func RegisterSnxRoutes(mux *http.ServeMux, resolveAP func(string) (string, error)) {
	mux.HandleFunc("POST /vpn/snx/apply", func(w http.ResponseWriter, r *http.Request) {
		var req snxRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		conflicts := []Conflict{}
		if len(req.Networks) == 0 || (!req.Host && len(req.Clients) == 0) {
			snxTeardown()
		} else {
			plan, err := buildSnxPlan(req)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if conflicts, err = snxApply(plan, req.Interface, resolveAP); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"conflicts": conflicts})
	})
}

func buildSnxPlan(req snxRequest) (snxPlan, error) {
	gateway, err := privateIPv4(req.Gateway)
	if err != nil {
		return snxPlan{}, fmt.Errorf("gateway: %w", err)
	}
	if len(req.Networks) > maxSnxNetworks || len(req.Clients) > maxClients {
		return snxPlan{}, fmt.Errorf("redes ou clientes a mais (maximo %d e %d)", maxSnxNetworks, maxClients)
	}
	if len(req.Clients) > 0 && req.Interface == "" {
		return snxPlan{}, fmt.Errorf("campo 'interface' obrigatorio com clientes")
	}
	p := snxPlan{gateway: gateway, host: req.Host}
	for _, raw := range req.Networks {
		network, err := netip.ParsePrefix(raw)
		if err != nil || !network.Addr().Is4() || network.Bits() < widestNetwork || !network.Addr().IsGlobalUnicast() {
			return snxPlan{}, fmt.Errorf("rede invalida: %q", raw)
		}
		p.networks = append(p.networks, network.Masked())
	}
	seen := map[netip.Addr]bool{gateway: true}
	for _, raw := range req.Clients {
		ip, err := privateIPv4(raw)
		if err != nil {
			return snxPlan{}, err
		}
		if seen[ip] {
			return snxPlan{}, fmt.Errorf("cliente invalido ou repetido: %s", raw)
		}
		seen[ip] = true
		p.clients = append(p.clients, ip.String())
	}
	return p, nil
}

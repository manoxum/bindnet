// Package discover implementa o "discover mode": troca de vetor de
// distancia entre servidores Bindnet vizinhos (via HTTP), calculo das
// rotas proprias deste no e a tabela de rotas aprendida da malha.
package discover

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"sort"
	"strings"
	"time"

	"bindnet/dns-provider/internal/core"
	"bindnet/dns-provider/internal/zones"
)

// advertisedRoute e o formato trocado entre peers via HTTP - so o
// essencial pra reconstruir o vetor de distancia do lado de quem recebe;
// "nextHop"/"source"/"state" sao sempre recalculados localmente por quem
// recebe, nunca repassados como vieram.
type advertisedRoute struct {
	Domain           string `json:"domain"`
	Owner            string `json:"owner"`
	OwnerFingerprint string `json:"ownerFingerprint,omitempty"`
	OwnerGateway     string `json:"ownerGateway,omitempty"`
	Distance         int    `json:"distance"`
}

type discoverInfo struct {
	NodeName    string   `json:"nodeName"`
	Fingerprint string   `json:"fingerprint"`
	Domains     []string `json:"domains"`
	// Gateway e a entrada publica (Pangolin) deste no: a busca na rede
	// mostra-a e os vizinhos podem adiciona-la como canal.
	Gateway string `json:"gateway,omitempty"`
	// Version e a versao deste no: a busca na rede so oferece versoes
	// compativeis com a de quem procura.
	Version string `json:"version,omitempty"`
	// MinCompatible e a versao mais antiga com que este no ainda interopera.
	MinCompatible string `json:"minCompatible,omitempty"`
}

// ownRoutes calcula quais dominios este no anuncia como dono direto
// (distancia 0): todo nome anunciado localmente via nginx-ui
// (NginxHosts/NginxZones) que tambem participa da malha (cai dentro de
// algum sufixo de DOMAINS). Recalculada a cada ciclo de poll - barato o
// suficiente pra nao precisar cachear.
func ownRoutes(cfg *core.Config) map[string]core.Route {
	owned := map[string]core.Route{}
	now := time.Now()

	addOwned := func(name string) {
		owned[name] = core.Route{
			Domain:           name,
			Owner:            cfg.NodeName,
			OwnerFingerprint: cfg.Fingerprint,
			OwnerGateway:     cfg.Gateway(),
			Distance:         0,
			Source:           "self",
			State:            core.StateOK,
			LastSeen:         now,
		}
	}

	addIfInMesh := func(name string) {
		if _, ok := zones.SuffixZoneFor(strings.Split(name, "."), cfg.DomainZones); !ok {
			return
		}
		addOwned(name)
	}
	for zone := range cfg.DomainZones {
		if zones.IsConcreteOwnedDomainZone(zone) {
			addOwned(zone)
		}
	}
	for host := range cfg.NginxHosts {
		addIfInMesh(host)
	}
	for zone := range cfg.NginxZones {
		addIfInMesh(zone)
	}
	// Servicos expostos pelo painel depois do arranque: o site nginx deles
	// nao estava em NginxHosts, mas tem de aparecer nos vizinhos.
	for _, name := range cfg.Exposed() {
		addIfInMesh(name)
	}
	return owned
}

// offeredRoutes monta a resposta para um Bindnet emparelhado: so as rotas
// proprias que este no lhe oferece (nada se nao oferece). Rotas aprendidas
// de outros nos nunca sao repassadas: cada emparelhamento e so entre os
// dois nos, e o outro no nao pode chegar a um terceiro atraves deste.
func offeredRoutes(cfg *core.Config, p core.Pairing) []advertisedRoute {
	result := []advertisedRoute{}
	if !p.OfferEnabled {
		return result
	}
	for _, route := range ownRoutes(cfg) {
		if !core.CoveredBy(route.Domain, p.OfferServices) {
			continue
		}
		result = append(result, advertisedRoute{
			Domain:           route.Domain,
			Owner:            route.Owner,
			OwnerFingerprint: route.OwnerFingerprint,
			OwnerGateway:     route.OwnerGateway,
			Distance:         route.Distance,
		})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Domain < result[j].Domain })
	return result
}

// hostOf extrai o IP de um endereco "host:porta"; devolve o valor original
// se nao tiver esse formato (ex.: a origem sintetica "self", que nunca
// deve bater com um IP de requisitante de verdade). A URL de um gateway
// (https://...) e um canal por si: fica inteira (SplitHostPort partiria
// "https://x" em "https" e "//x").
func hostOf(addr string) string {
	if core.IsGatewayAddress(addr) {
		return strings.TrimRight(strings.TrimSpace(addr), "/")
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return host
}

// StartServer expoe a tabela de rotas deste no para os peers - unico
// servidor HTTP do dns-provider, que ate aqui so tinha sockets UDP:53.
// Sobe mesmo sem peer direto configurado, porque um no "folha" ainda
// precisa responder quando outro no o lista como vizinho.
func StartServer(cfg *core.Config, port string, db *sql.DB) {
	mux := http.NewServeMux()
	var visible *settings
	if db != nil {
		visible = settingsOf(db)
	} else {
		visible = newSettings(nil)
	}
	mux.HandleFunc("GET /discover/info", func(w http.ResponseWriter, r *http.Request) {
		// Localizacao desligada: a busca na rede nao ve este no.
		if r.URL.Query().Get(scanQuery) != "" && !visible.visible() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(discoverInfo{
			NodeName:      cfg.NodeName,
			Fingerprint:   cfg.Fingerprint,
			Domains:       routeDomains(ownRoutes(cfg)),
			Gateway:       cfg.Gateway(),
			Version:       localVersion(),
			MinCompatible: localMinCompatible(),
		})
	})
	// As rotas so saem para um Bindnet emparelhado (pedido assinado com a
	// chave do emparelhamento); a identidade (/discover/info) e publica,
	// para a busca na rede.
	mux.HandleFunc("GET /discover/routes", func(w http.ResponseWriter, r *http.Request) {
		p, ok := requestPairing(cfg, r)
		if !ok {
			http.Error(w, "pedido sem emparelhamento ativo", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		// Malha sem envio: o emparelhamento responde, mas nao oferece nada.
		if !currentMeshMode(cfg.DB).send {
			_ = json.NewEncoder(w).Encode([]advertisedRoute{})
			return
		}
		_ = json.NewEncoder(w).Encode(offeredRoutes(cfg, p))
	})
	addr := ":" + port
	log.Printf("[dns-provider] endpoint de descoberta escutando em %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("[dns-provider] erro no servidor de descoberta: %v", err)
	}
}

func routeDomains(routes map[string]core.Route) []string {
	domains := make([]string, 0, len(routes))
	for domain := range routes {
		domains = append(domains, domain)
	}
	sort.Strings(domains)
	return domains
}

// fetchRoutes consulta o endpoint de descoberta de um peer.
func fetchRoutes(peer string, p core.Pairing) ([]advertisedRoute, error) {
	client := http.Client{Timeout: discoverTimeout(peer)}
	req, err := signedRequest(peer, "/discover/routes", p)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	var routes []advertisedRoute
	if err := json.NewDecoder(resp.Body).Decode(&routes); err != nil {
		return nil, err
	}
	return routes, nil
}

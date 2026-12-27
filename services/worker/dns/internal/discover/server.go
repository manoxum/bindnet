// Package discover implementa o "discover mode": troca de vetor de
// distancia entre servidores Bindnet vizinhos (via HTTP), calculo das
// rotas proprias deste no e a tabela de rotas aprendida da malha.
package discover

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"bindnet/dns-provider/internal/core"
	"bindnet/dns-provider/internal/discover/routing"
	"bindnet/dns-provider/internal/discover/settings"
	"bindnet/dns-provider/internal/discover/wire"
)

// StartServer expoe a tabela de rotas deste no para os peers - unico
// servidor HTTP do dns-provider, que ate aqui so tinha sockets UDP:53.
// Sobe mesmo sem peer direto configurado, porque um no "folha" ainda
// precisa responder quando outro no o lista como vizinho.
func StartServer(cfg *core.Config, port string, db *sql.DB) {
	mux := http.NewServeMux()
	var visible *settings.Settings
	if db != nil {
		visible = settings.Of(db)
	} else {
		visible = settings.New(nil)
	}
	mux.HandleFunc("GET /discover/info", func(w http.ResponseWriter, r *http.Request) {
		// Localizacao desligada: a busca na rede nao ve este no.
		if r.URL.Query().Get(settings.ScanQuery) != "" && !visible.Visible() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(wire.Info{
			NodeName:      cfg.NodeName,
			Fingerprint:   cfg.Fingerprint,
			Domains:       routing.Domains(routing.Own(cfg)),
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
		if !settings.CurrentMeshMode(cfg.DB).Send {
			_ = json.NewEncoder(w).Encode([]wire.AdvertisedRoute{})
			return
		}
		_ = json.NewEncoder(w).Encode(routing.Offered(cfg, p))
	})
	addr := ":" + port
	log.Printf("[dns-provider] endpoint de descoberta escutando em %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("[dns-provider] erro no servidor de descoberta: %v", err)
	}
}

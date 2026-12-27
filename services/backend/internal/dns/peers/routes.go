// routes.go expoe a busca manual de servidores Bindnet na rede local.
// A tabela discover_peers guarda o ultimo resultado de busca acionada pelo
// operador; nenhum peer entra automaticamente na malha sem virar
// registro em discover_configured_peers.
package peers

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/dns/dnsconfig"
	"bindnet/backend/internal/workerapi"
)

type discoveredPeer struct {
	Address       string   `json:"address"`
	Addresses     []string `json:"addresses,omitempty"`
	NodeName      string   `json:"nodeName"`
	Fingerprint   string   `json:"fingerprint,omitempty"`
	Source        string   `json:"source"`
	LastSeenAt    string   `json:"lastSeenAt"`
	Domains       []string `json:"domains,omitempty"`
	Gateway       string   `json:"gateway,omitempty"`
	Version       string   `json:"version,omitempty"`
	MinCompatible string   `json:"minCompatible,omitempty"`
}

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	mux.HandleFunc("GET /api/dns/peers", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.QueryContext(r.Context(), `
			SELECT address, node_name, COALESCE(fingerprint, ''), COALESCE(array_to_string(domains, ','), ''), gateway, version, min_compatible, source, last_seen_at
			FROM discover_peers ORDER BY node_name, address
		`)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		peers := []discoveredPeer{}
		for rows.Next() {
			var peer discoveredPeer
			var domains string
			if err := rows.Scan(&peer.Address, &peer.NodeName, &peer.Fingerprint, &domains, &peer.Gateway, &peer.Version, &peer.MinCompatible, &peer.Source, &peer.LastSeenAt); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			peer.Domains = ParseList(domains)
			peers = append(peers, peer)
		}
		writeGroupedPeers(w, r.Context(), db, peers)
	}))

	mux.HandleFunc("POST /api/dns/peers/search", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var peers []discoveredPeer
		if err := worker.Call(r.Context(), http.MethodPost, "/network/peer-scan", map[string]string{"port": dnsconfig.DiscoverPort()}, &peers); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		if err := replaceDiscoveredPeers(r.Context(), db, peers); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "discover_peers_scanned", username, map[string]any{"count": len(peers)})
		writeGroupedPeers(w, r.Context(), db, peers)
	}))
}

// writeGroupedPeers responde com um item por servidor (ver
// groupDiscoveredPeers). discover_peers continua com uma linha por endereco,
// porque ReplaceConfigured copia o fingerprint pelo endereco.
func writeGroupedPeers(w http.ResponseWriter, ctx context.Context, db *sql.DB, peers []discoveredPeer) {
	localFingerprint, err := LocalFingerprint(ctx, db)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(groupDiscoveredPeers(peers, localFingerprint))
}

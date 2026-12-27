package peer

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// RegisterRoutes expoe a busca manual de peers Bindnet na rede local.
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /network/peer-scan", handlePeerScan)
	mux.HandleFunc("GET /network/host-addresses", handleHostAddresses)
}

type peerScanRequest struct {
	Port string `json:"port"`
}

type peerScanResult struct {
	Address     string   `json:"address"`
	NodeName    string   `json:"nodeName"`
	Fingerprint string   `json:"fingerprint,omitempty"`
	Source      string   `json:"source"`
	LastSeenAt  string   `json:"lastSeenAt"`
	Domains     []string `json:"domains,omitempty"`
	// Gateway e a entrada publica (Pangolin) anunciada pelo Bindnet
	// encontrado: o painel oferece-a como canal alternativo.
	Gateway string `json:"gateway,omitempty"`
	// Version e a versao anunciada pelo Bindnet encontrado (vazia nas antigas).
	Version string `json:"version,omitempty"`
	// MinCompatible e a versao mais antiga com que o Bindnet encontrado interopera.
	MinCompatible string `json:"minCompatible,omitempty"`
}

func handlePeerScan(w http.ResponseWriter, r *http.Request) {
	var req peerScanRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	port := strings.TrimSpace(req.Port)
	if port == "" {
		port = defaultPeerScanPort
	}
	if _, err := strconv.Atoi(port); err != nil {
		log.Printf("[worker] busca de peers: porta invalida recebida: %q", port)
		http.Error(w, "porta invalida", http.StatusBadRequest)
		return
	}

	results, err := scanLocalBindnetPeers(r.Context(), port)
	if err != nil {
		log.Printf("[worker] busca de peers: falhou: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(results)
}

func (r peerScanResult) String() string {
	if r.NodeName == "" {
		return r.Address
	}
	return fmt.Sprintf("%s (%s)", r.NodeName, r.Address)
}

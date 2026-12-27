package peerca

import (
	"database/sql"
	"net"
	"net/http"
	"strconv"
	"strings"

	"bindnet/backend/internal/cert/authority"
)

// O pacote peerca busca, pelo backend, a CA publica de outro Bindnet
// (GET /api/mesh/ca dele). O painel corre em HTTPS e o browser bloqueia o
// pedido direto a http://<ip-do-peer>:8090 (conteudo misto); por aqui o
// pedido sai do servidor e chega ao browser na mesma origem. Sem sessao,
// como /api/mesh/ca, para os comandos de instalacao rapida funcionarem
// noutros dispositivos. So vai a hosts que este no ja conhece como peers
// (emparelhados ou canais das rotas da malha) e so ao caminho fixo da CA.

const defaultRemotePanelPort = 8090

func RegisterRoute(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("GET /api/mesh/peers/ca", func(w http.ResponseWriter, r *http.Request) {
		port := defaultRemotePanelPort
		if raw := r.URL.Query().Get("port"); raw != "" {
			value, err := strconv.Atoi(raw)
			if err != nil || value < 1 || value > 65535 {
				http.Error(w, "porta inválida", http.StatusBadRequest)
				return
			}
			port = value
		}
		known, err := knownPeerHosts(r.Context(), db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var failures []string
		for _, address := range r.URL.Query()["address"] {
			if gateway := gatewayOrigin(address); gateway != "" {
				if !known[gateway] {
					failures = append(failures, gateway+": não é um Bindnet conhecido por este nó")
					continue
				}
				body, err := fetchCA(r.Context(), gateway+"/_bindnet/ca")
				if err != nil {
					failures = append(failures, err.Error())
					continue
				}
				w.Header().Set("Access-Control-Allow-Origin", "*")
				authority.ServeCertificate(w, string(body), "bindnet-ca-"+strings.TrimPrefix(gateway, "https://")+".crt")
				return
			}
			host := strings.TrimSpace(address)
			if h, _, err := net.SplitHostPort(host); err == nil {
				host = h
			}
			if !known[strings.ToLower(host)] {
				failures = append(failures, host+": não é um Bindnet conhecido por este nó")
				continue
			}
			body, err := fetchRemoteCA(r.Context(), host, port)
			if err != nil {
				failures = append(failures, err.Error())
				continue
			}
			w.Header().Set("Access-Control-Allow-Origin", "*")
			authority.ServeCertificate(w, string(body), "bindnet-ca-"+host+".crt")
			return
		}
		if len(failures) == 0 {
			http.Error(w, "indique o endereço do Bindnet (address)", http.StatusBadRequest)
			return
		}
		http.Error(w, "não foi possível obter a CA: "+strings.Join(failures, "; "), http.StatusBadGateway)
	})
}

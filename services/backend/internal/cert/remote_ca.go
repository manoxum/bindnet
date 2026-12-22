package cert

import (
	"context"
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	neturl "net/url"
	"strconv"
	"strings"
	"time"
)

// remote_ca.go busca, pelo backend, a CA publica de outro Bindnet
// (GET /api/mesh/ca dele). O painel corre em HTTPS e o browser bloqueia o
// pedido direto a http://<ip-do-peer>:8090 (conteudo misto); por aqui o
// pedido sai do servidor e chega ao browser na mesma origem. Sem sessao,
// como /api/mesh/ca, para os comandos de instalacao rapida funcionarem
// noutros dispositivos. So vai a hosts que este no ja conhece como peers
// (emparelhados ou canais das rotas da malha) e so ao caminho fixo da CA.

const defaultRemotePanelPort = 8090

// knownPeerHosts devolve os canais e gateways dos emparelhamentos ativos e os canais
// das rotas da malha.
func knownPeerHosts(ctx context.Context, db *sql.DB) (map[string]bool, error) {
	hosts := map[string]bool{}
	add := func(value string) {
		value = strings.TrimSpace(value)
		if gateway := gatewayOrigin(value); gateway != "" {
			hosts[gateway] = true
			return
		}
		if host, _, err := net.SplitHostPort(value); err == nil {
			value = host
		}
		if value != "" {
			hosts[strings.ToLower(value)] = true
		}
	}
	rows, err := db.QueryContext(ctx, `SELECT unnest(channels) FROM mesh_pairings WHERE state = 'active'
UNION SELECT peer_gateway FROM mesh_pairings WHERE state = 'active' AND peer_gateway <> ''
UNION SELECT next_hop FROM discover_routes
UNION SELECT unnest(next_hops) FROM discover_routes
UNION SELECT owner_gateway FROM discover_routes WHERE owner_gateway <> ''`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		add(value)
	}
	return hosts, rows.Err()
}

// validateRemoteCA aceita so um certificado PEM de CA.
func validateRemoteCA(body []byte) error {
	block, _ := pem.Decode(body)
	if block == nil || block.Type != "CERTIFICATE" {
		return errors.New("a resposta não é um certificado PEM")
	}
	certificate, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return err
	}
	if !certificate.IsCA {
		return errors.New("o certificado devolvido não é uma CA")
	}
	return nil
}

func fetchRemoteCA(ctx context.Context, host string, port int) ([]byte, error) {
	return fetchCA(ctx, fmt.Sprintf("http://%s/api/mesh/ca", net.JoinHostPort(host, strconv.Itoa(port))))
}

// gatewayOrigin devolve https://host[:porta] de um endereco de gateway
// Pangolin (peer configurado pela URL), ou "" para host:porta.
func gatewayOrigin(value string) string {
	u, err := neturl.Parse(strings.TrimSpace(value))
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || (u.Path != "" && u.Path != "/") {
		return ""
	}
	return "https://" + strings.ToLower(u.Host)
}

// fetchCA busca a CA num endereco ja validado (canal direto em HTTP ou
// gateway em HTTPS, com o certificado publico verificado).
func fetchCA(ctx context.Context, url string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s respondeu %d", url, response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	if err != nil {
		return nil, err
	}
	if err := validateRemoteCA(body); err != nil {
		return nil, fmt.Errorf("%s: %w", url, err)
	}
	return body, nil
}

func registerRemoteCARoute(mux *http.ServeMux, db *sql.DB) {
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
				serveCertificate(w, string(body), "bindnet-ca-"+strings.TrimPrefix(gateway, "https://")+".crt")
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
			serveCertificate(w, string(body), "bindnet-ca-"+host+".crt")
			return
		}
		if len(failures) == 0 {
			http.Error(w, "indique o endereço do Bindnet (address)", http.StatusBadRequest)
			return
		}
		http.Error(w, "não foi possível obter a CA: "+strings.Join(failures, "; "), http.StatusBadGateway)
	})
}

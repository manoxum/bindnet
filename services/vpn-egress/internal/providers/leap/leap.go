// Package leap descobre servidores dos provedores LEAP (RiseupVPN e CoopVPN).
package leap

import (
	"bindnet/vpn-egress/internal/providers/fetch"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type leapLocation struct {
	Country     string `json:"country_code"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
}
type leapService struct {
	Locations     map[string]leapLocation    `json:"locations"`
	Configuration map[string]json.RawMessage `json:"openvpn_configuration"`
	Gateways      []leapV3Gateway            `json:"gateways"`
}
type leapProvider struct{ id, service, gateways, certificate, ca string }

var riseupSource = leapProvider{id: "riseup", service: "https://api.black.riseup.net/3/config/eip-service.json", certificate: "https://api.black.riseup.net/3/cert", ca: "https://black.riseup.net/ca.crt"}
var coopSource = leapProvider{id: "coopvpn", service: "https://beta.coopvpn.net/api/5/service", gateways: "https://beta.coopvpn.net/api/5/gateways", certificate: "https://beta.coopvpn.net/api/5/openvpn/cert"}

func Riseup(ctx context.Context) ([]vpngate.Server, error)  { return discoverLEAP(ctx, riseupSource) }
func CoopVPN(ctx context.Context) ([]vpngate.Server, error) { return discoverLEAP(ctx, coopSource) }

// As URLs são constantes do registo; dados remotos nunca escolhem os destinos
// HTTPS. A PKI normal do sistema valida cada pedido e não se seguem redirects.
func discoverLEAP(ctx context.Context, source leapProvider) ([]vpngate.Server, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	client := &http.Client{Transport: transport, Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	return fetchLEAP(ctx, client, source, time.Now())
}
func fetchLEAP(ctx context.Context, client *http.Client, source leapProvider, now time.Time) ([]vpngate.Server, error) {
	raw, err := fetch.Read(ctx, client, source.service, 2<<20)
	if err != nil {
		return nil, fmt.Errorf("%s: catálogo indisponível: %w", source.id, err)
	}
	var service leapService
	if json.Unmarshal([]byte(raw), &service) != nil || len(service.Locations) > 256 {
		return nil, fmt.Errorf("%s: catálogo inválido", source.id)
	}
	var endpoints []leapEndpoint
	if source.gateways != "" {
		raw, err = fetch.Read(ctx, client, source.gateways, 2<<20)
		if err != nil {
			return nil, fmt.Errorf("%s: servidores indisponíveis: %w", source.id, err)
		}
		endpoints, err = parseLEAPv5([]byte(raw), service.Locations)
	} else {
		endpoints, err = parseLEAPv3(service)
	}
	if err != nil {
		return nil, err
	}
	if len(endpoints) == 0 {
		return nil, fmt.Errorf("%s: nenhum servidor OpenVPN público compatível", source.id)
	}
	ca := ""
	if source.ca != "" {
		ca, err = fetch.Read(ctx, client, source.ca, 64<<10)
		if err != nil {
			return nil, fmt.Errorf("%s: CA indisponível: %w", source.id, err)
		}
	}
	bundle, err := fetch.Read(ctx, client, source.certificate, 128<<10)
	if err != nil {
		return nil, fmt.Errorf("%s: credencial indisponível: %w", source.id, err)
	}
	material, err := parseLEAPMaterial(ca, bundle, now)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", source.id, err)
	}
	options, err := leapOptions(service.Configuration)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", source.id, err)
	}
	servers := []vpngate.Server{}
	seen := map[string]bool{}
	for _, endpoint := range endpoints {
		server, err := leapProfile(source.id, endpoint, material, options)
		if err != nil {
			return nil, fmt.Errorf("%s: perfil OpenVPN incompatível: %w", source.id, err)
		}
		if !seen[server.ID] {
			servers = append(servers, server)
			seen[server.ID] = true
		}
	}
	return servers, nil
}

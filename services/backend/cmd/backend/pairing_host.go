package main

import (
	"context"
	"net/http"
	"net/url"

	"bindnet/backend/internal/pairing"
	"bindnet/backend/internal/platform/config"
	"bindnet/backend/internal/workerapi"
)

// wirePairingHost liga o emparelhamento ao worker (rede do host): o backend
// corre numa ponte Docker e nao ve os IPs do computador nem a rede onde os
// outros Bindnets estao.
func wirePairingHost(pairings *pairing.Service, worker *workerapi.Client) {
	pairing.SetHost(func(ctx context.Context, to string) (pairing.HostInfo, error) {
		var info pairing.HostInfo
		path := "/network/host-addresses"
		if to != "" {
			path += "?to=" + url.QueryEscape(to)
		}
		err := worker.Call(ctx, http.MethodGet, path, nil, &info)
		return info, err
	})
	scan := func(port string) pairing.Locator {
		return func(ctx context.Context) ([]pairing.Found, error) {
			var found []pairing.Found
			err := worker.Call(ctx, http.MethodPost, "/network/peer-scan", map[string]string{"port": port}, &found)
			return found, err
		}
	}
	pairings.SetLocator(scan(config.Getenv("DISCOVER_PORT", "8531")))
	pairings.SetPhoneLocator(scan(pairing.PhonePort))
}

package network

import (
	"net/http"

	"bindnet/worker/internal/network/hostdns"
	"bindnet/worker/internal/network/networkmanager"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /network/interfaces", handleInterfaces)
	mux.HandleFunc("GET /network/local-client", handleLocalClient)
	mux.HandleFunc("POST /network/wifi-unmanage", networkmanager.HandleWifiUnmanage)
	mux.HandleFunc("POST /network/wifi-manage", networkmanager.HandleWifiManage)
	mux.HandleFunc("POST /network/dns-test", hostdns.HandleDNSTest)
	RegisterWifiScanRoute(mux)
}

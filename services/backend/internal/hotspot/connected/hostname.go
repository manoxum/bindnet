package connected

import (
	"database/sql"
	"net/http"
	"net/url"

	"bindnet/backend/internal/workerapi"
)

func HostnameOf(r *http.Request, db *sql.DB, worker *workerapi.Client, mac string) string {
	iface, err := WifiInterface(r.Context(), db)
	if err != nil {
		return ""
	}
	var clients []Client
	err = worker.Call(r.Context(), http.MethodGet, "/hotspot/clients?interface="+url.QueryEscape(iface), nil, &clients)
	if err != nil {
		return ""
	}
	for _, client := range clients {
		normalized, err := NormalizeMAC(client.MAC)
		if err == nil && normalized == mac {
			return client.Hostname
		}
	}
	return ""
}

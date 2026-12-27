package vpn

import (
	"net/http"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/vpn/jantit"
)

func (r *routes) registerJantitCatalog(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/vpn/jantit/locations", auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
		client := jantit.NewClient()
		defer client.Close()
		rows, err := client.Locations(req.Context())
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		writeJSON(w, rows)
	}))
	mux.HandleFunc("GET /api/vpn/jantit/servers/{location}", auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
		client := jantit.NewClient()
		defer client.Close()
		rows, err := client.Servers(req.Context(), req.PathValue("location"))
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		writeJSON(w, rows)
	}))
}

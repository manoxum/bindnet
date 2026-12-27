package vpn

import (
	"bindnet/vpn-egress/internal/broker/respond"
	"bindnet/vpn-egress/internal/profiles"
	"encoding/json"
	"net/http"
	"strings"
)

func (h *Handler) profiles(w http.ResponseWriter, r *http.Request) {
	if h.store == nil {
		http.Error(w, "VPN profile storage unavailable", 503)
		return
	}
	switch {
	case r.URL.Path == "/vpn/profiles" && r.Method == "GET":
		rows, err := h.store.List()
		if err != nil {
			http.Error(w, "VPN profile storage unavailable", 503)
			return
		}
		countries := []map[string]string{}
		seen := map[string]bool{}
		add := func(code string) {
			if code != "" && !seen[code] {
				seen[code] = true
				countries = append(countries, map[string]string{"code": code})
			}
		}
		for _, row := range rows {
			add(row.Country)
		}
		if servers, ok := h.gate.Status()["servers"].([]map[string]any); ok {
			for _, row := range servers {
				country, _ := row["country"].(string)
				add(country)
			}
		}
		respond.JSON(w, 200, map[string]any{"profiles": rows, "countries": countries})
	case r.URL.Path == "/vpn/profiles" && r.Method == "POST":
		var input profiles.Upload
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512<<10))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&input) != nil {
			http.Error(w, "invalid VPN profile upload", 422)
			return
		}
		row, err := h.store.Import(r.Context(), input, nil)
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		// Um perfil novo é testado logo (liga um túnel verdadeiro), sem o operador pedir.
		if tester, ok := h.gate.(interface{ QueueTests([]string) int }); ok {
			tester.QueueTests([]string{row.ID})
		}
		respond.JSON(w, 201, map[string]any{"profile": row})
	case strings.HasPrefix(r.URL.Path, "/vpn/profiles/") && strings.HasSuffix(r.URL.Path, "/test") && r.Method == "POST":
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/vpn/profiles/"), "/test")
		rows, err := h.store.List()
		found := false
		for _, row := range rows {
			found = found || row.ID == id
		}
		tester, ok := h.gate.(interface{ QueueTests([]string) int })
		if err != nil || !ok {
			http.Error(w, "VPN profile tests unavailable", 503)
			return
		}
		if !found {
			http.Error(w, "uploaded VPN profile not found", 404)
			return
		}
		tester.QueueTests([]string{id})
		respond.JSON(w, 202, map[string]bool{"queued": true})
	case strings.HasPrefix(r.URL.Path, "/vpn/profiles/") && r.Method == "DELETE":
		id := strings.TrimPrefix(r.URL.Path, "/vpn/profiles/")
		if err := h.store.Delete(id); err != nil {
			http.Error(w, "uploaded VPN profile not found", 404)
			return
		}
		respond.JSON(w, 200, map[string]bool{"deleted": true})
	default:
		http.Error(w, "unsupported profile operation", 405)
	}
}

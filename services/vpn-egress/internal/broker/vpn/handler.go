// Package vpn exposes the authenticated broker's general extension VPN routes.
package vpn

import (
	"bindnet/vpn-egress/internal/profiles"
	"bindnet/vpn-egress/internal/selection"
	"encoding/json"
	"net/http"
	"strings"
)

type Gate interface {
	ClientFor(selection.Policy) *http.Client
	Status() map[string]any
}
type Handler struct {
	gate  Gate
	store *profiles.Store
}

func New(gate Gate, store *profiles.Store) *Handler {
	return &Handler{gate: gate, store: store}
}
func reply(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/vpn/overview" || r.URL.Path == "/vpn/discovery" || strings.HasPrefix(r.URL.Path, "/vpn/providers/") || strings.HasPrefix(r.URL.Path, "/vpn/servers/") || strings.HasPrefix(r.URL.Path, "/vpn/workers/"):
		h.management(w, r)
	case r.URL.Path == "/vpn/status" && r.Method == "GET":
		reply(w, 200, h.gate.Status())
	case r.URL.Path == "/vpn/profiles" || strings.HasPrefix(r.URL.Path, "/vpn/profiles/"):
		h.profiles(w, r)
	case r.URL.Path == "/vpn/rotate" && r.Method == "POST":
		h.rotate(w, r)
	case r.URL.Path == "/vpn/request" && r.Method == "POST":
		h.request(w, r)
	case r.URL.Path == "/vpn/resource" && (r.Method == "GET" || r.Method == "HEAD"):
		h.resource(w, r)
	case r.URL.Path == "/vpn/connect" && r.Method == "CONNECT":
		h.connect(w, r)
	default:
		http.NotFound(w, r)
	}
}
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
		reply(w, 200, map[string]any{"profiles": rows, "countries": countries})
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
		reply(w, 201, map[string]any{"profile": row})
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
		reply(w, 202, map[string]bool{"queued": true})
	case strings.HasPrefix(r.URL.Path, "/vpn/profiles/") && r.Method == "DELETE":
		id := strings.TrimPrefix(r.URL.Path, "/vpn/profiles/")
		if err := h.store.Delete(id); err != nil {
			http.Error(w, "uploaded VPN profile not found", 404)
			return
		}
		reply(w, 200, map[string]bool{"deleted": true})
	default:
		http.Error(w, "unsupported profile operation", 405)
	}
}

func (h *Handler) policy(policy selection.Policy) (selection.Policy, error) {
	p, err := policy.Normalize()
	if err == nil && p.Mode == "server" {
		gate, ok := h.gate.(interface{ ServerExists(string) bool })
		if !ok || !gate.ServerExists(p.ServerID) {
			return p, http.ErrMissingFile
		}
		return p, nil
	}
	if err != nil || p.Mode != "profile" {
		return p, err
	}
	if h.store == nil {
		return p, http.ErrNotSupported
	}
	rows, err := h.store.List()
	if err != nil {
		return p, err
	}
	for _, row := range rows {
		if row.ID == p.ProfileID {
			return p, nil
		}
	}
	return p, http.ErrMissingFile
}

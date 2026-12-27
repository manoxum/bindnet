// Package vpn exposes the authenticated broker's general extension VPN routes.
package vpn

import (
	"bindnet/vpn-egress/internal/broker/respond"
	"bindnet/vpn-egress/internal/broker/vpn/management"
	"bindnet/vpn-egress/internal/profiles"
	"bindnet/vpn-egress/internal/selection"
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
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/vpn/overview" || r.URL.Path == "/vpn/discovery" || strings.HasPrefix(r.URL.Path, "/vpn/providers/") || strings.HasPrefix(r.URL.Path, "/vpn/servers/") || strings.HasPrefix(r.URL.Path, "/vpn/workers/"):
		management.Serve(h.gate, w, r)
	case r.URL.Path == "/vpn/status" && r.Method == "GET":
		respond.JSON(w, 200, h.gate.Status())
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

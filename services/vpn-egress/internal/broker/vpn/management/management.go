// Package management serve as rotas de gestao: provedores, servidores, workers e descoberta.
package management

import (
	"bindnet/vpn-egress/internal/broker/respond"
	"bindnet/vpn-egress/internal/catalog"
	"bindnet/vpn-egress/internal/providers"
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

// discoveryGate e a descoberta em segundo plano: o POST arranca-a e responde
// logo (202); o estado le-se em GET /vpn/discovery.
type discoveryGate interface {
	StartDiscovery() catalog.Job
	Discovery() catalog.Job
}

type managementGate interface {
	Overview() (map[string]any, error)
	SetProvider(string, bool) (providers.Metadata, error)
	RefreshProviders(context.Context) error
	RetryServer(string) (bool, error)
	ManageWorker(string, string, uint64) bool
}

func decodeManagement(w http.ResponseWriter, r *http.Request, input any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if decoder.Decode(input) != nil {
		http.Error(w, "invalid VPN management request", 422)
		return false
	}
	return true
}

// Serve responde 503 se o dono dos tuneis nao suportar a gestao.
func Serve(owner any, w http.ResponseWriter, r *http.Request) {
	gate, ok := owner.(managementGate)
	if !ok {
		http.Error(w, "VPN management unavailable", 503)
		return
	}
	if r.URL.Path == "/vpn/overview" {
		if r.Method != "GET" {
			http.Error(w, "method not allowed", 405)
			return
		}
		data, err := gate.Overview()
		if err != nil {
			http.Error(w, "VPN management storage unavailable", 503)
			return
		}
		respond.JSON(w, 200, data)
		return
	}
	if r.URL.Path == "/vpn/discovery" {
		background, ok := owner.(discoveryGate)
		if r.Method != "GET" || !ok {
			http.Error(w, "method not allowed", 405)
			return
		}
		respond.JSON(w, 200, background.Discovery())
		return
	}
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/vpn/"), "/")
	if len(parts) == 2 && parts[0] == "providers" {
		if parts[1] == "refresh" {
			if background, ok := owner.(discoveryGate); ok {
				respond.JSON(w, 202, background.StartDiscovery())
				return
			}
			if err := gate.RefreshProviders(r.Context()); err != nil {
				http.Error(w, "VPN provider discovery failed", 503)
				return
			}
			respond.JSON(w, 200, map[string]bool{"refreshed": true})
			return
		}
		var input struct {
			Enabled *bool `json:"enabled"`
		}
		if !decodeManagement(w, r, &input) {
			return
		}
		if input.Enabled == nil {
			http.Error(w, "enabled is required", 422)
			return
		}
		provider, err := gate.SetProvider(parts[1], *input.Enabled)
		if err != nil {
			http.Error(w, "unknown provider or provider storage unavailable", 422)
			return
		}
		respond.JSON(w, 200, map[string]any{"provider": provider})
		return
	}
	if len(parts) == 3 && parts[0] == "servers" && parts[2] == "retry" {
		found, err := gate.RetryServer(parts[1])
		if err != nil {
			http.Error(w, "VPN candidate storage unavailable", 503)
			return
		}
		if !found {
			http.Error(w, "VPN candidate not found", 404)
			return
		}
		respond.JSON(w, 200, map[string]bool{"retried": true})
		return
	}
	if len(parts) == 3 && parts[0] == "workers" && (parts[2] == "rotate" || parts[2] == "stop") {
		var input struct {
			Generation *uint64 `json:"generation"`
		}
		if !decodeManagement(w, r, &input) {
			return
		}
		if input.Generation == nil {
			http.Error(w, "generation is required", 422)
			return
		}
		if !gate.ManageWorker(parts[1], parts[2], *input.Generation) {
			http.Error(w, "VPN worker changed; refresh its status", 409)
			return
		}
		key := "rotated"
		if parts[2] == "stop" {
			key = "stopped"
		}
		respond.JSON(w, 200, map[string]bool{key: true})
		return
	}
	http.NotFound(w, r)
}

package integrationsites

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"bindnet/backend/internal/dns"
	"bindnet/backend/internal/integrationsites/publishing"
	"bindnet/backend/internal/integrationsites/sitespec"
	"bindnet/backend/internal/integrationsites/zonecheck"
)

func registerChecks(mux *http.ServeMux, svc *publishing.Service, token TokenCheck) {
	mux.HandleFunc("POST /api/integrations/v1/sites/availability", func(w http.ResponseWriter, r *http.Request) {
		tokenID, ok := token(w, r, svc.DB)
		if !ok {
			return
		}
		var req struct {
			Ref     string   `json:"ref"`
			Domains []string `json:"domains"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&req); err != nil || len(req.Domains) > 100 ||
			(req.Ref != "" && !sitespec.RefPattern.MatchString(req.Ref)) {
			http.Error(w, "pedido inválido", http.StatusBadRequest)
			return
		}
		for i, d := range req.Domains {
			req.Domains[i] = strings.ToLower(strings.TrimSpace(d))
		}
		checks, err := svc.Availability(r.Context(), tokenID, req.Ref, req.Domains)
		respond(w, map[string]any{"checks": checks}, err, http.StatusInternalServerError)
	})
	mux.HandleFunc("POST /api/integrations/v1/dns-check", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := token(w, r, svc.DB); !ok {
			return
		}
		var req struct {
			Domains []string `json:"domains"`
			Service string   `json:"service"`
			Stack   string   `json:"stack"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&req); err != nil || len(req.Domains) > 100 {
			http.Error(w, "pedido inválido", http.StatusBadRequest)
			return
		}
		for i, d := range req.Domains {
			req.Domains[i] = strings.ToLower(strings.TrimSpace(d))
		}
		tlds, domains, err := dns.LocalZones(r.Context(), svc.DB)
		if err != nil {
			respond(w, nil, err, http.StatusInternalServerError)
			return
		}
		respond(w, map[string]any{
			"checks": zonecheck.CheckDomains(req.Domains, tlds, domains), "localZones": tlds, "meshZones": domains,
			"suggestion": zonecheck.SuggestDomain(req.Service, req.Stack, tlds),
		}, nil, 0)
	})
}

// checkDomains verifica os dominios contra as zonas locais atuais.
func checkDomains(ctx context.Context, db *sql.DB, domains []string) ([]zonecheck.DomainCheck, error) {
	tlds, mesh, err := dns.LocalZones(ctx, db)
	if err != nil {
		return nil, err
	}
	return zonecheck.CheckDomains(domains, tlds, mesh), nil
}

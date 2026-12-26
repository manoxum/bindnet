package integrationsites

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/dns"
)

// TokenCheck valida o Bearer de integracao (cert.RequireIntegrationToken).
type TokenCheck func(http.ResponseWriter, *http.Request, *sql.DB) (string, bool)

// RegisterRoutes: API v2 de integracao (sites geridos pelo Bindnet e
// verificacao DNS). /certificates (v1) continua em cert/ para as versoes
// antigas do KaxaFirme.
func RegisterRoutes(mux *http.ServeMux, svc *Service, token TokenCheck, aud *audit.Client) {
	mux.HandleFunc("GET /api/integrations/v1/sites", func(w http.ResponseWriter, r *http.Request) {
		tokenID, ok := token(w, r, svc.db)
		if !ok {
			return
		}
		sites, err := listSites(r.Context(), svc.db, tokenID)
		respond(w, sites, err, http.StatusInternalServerError)
	})
	mux.HandleFunc("PUT /api/integrations/v1/sites/{ref}", func(w http.ResponseWriter, r *http.Request) {
		tokenID, ok := token(w, r, svc.db)
		if !ok {
			return
		}
		var req struct {
			Spec
			Replace []string `json:"replace"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&req); err != nil || len(req.Replace) > 100 {
			http.Error(w, "pedido inválido", http.StatusBadRequest)
			return
		}
		spec := req.Spec
		spec.Ref = r.PathValue("ref")
		site, err := svc.Save(context.WithoutCancel(r.Context()), tokenID, spec, req.Replace)
		if err == nil {
			aud.Record(r.Context(), "integration_site_saved", "integration:"+tokenID, map[string]any{"site": site.Name, "domains": site.Domains, "replaced": site.Replaced})
			checks, _ := svc.Check(r.Context(), site.Domains)
			config, _ := svc.edge.Read(site.Name)
			respond(w, map[string]any{"site": site, "dns": checks, "config": config}, nil, 0)
			return
		}
		respond(w, nil, err, statusFor(err))
	})
	mux.HandleFunc("DELETE /api/integrations/v1/sites/{ref}", func(w http.ResponseWriter, r *http.Request) {
		tokenID, ok := token(w, r, svc.db)
		if !ok {
			return
		}
		err := svc.Delete(context.WithoutCancel(r.Context()), tokenID, r.PathValue("ref"))
		if err == nil {
			aud.Record(r.Context(), "integration_site_deleted", "integration:"+tokenID, map[string]any{"ref": r.PathValue("ref")})
			w.WriteHeader(http.StatusNoContent)
			return
		}
		respond(w, nil, err, statusFor(err))
	})
	mux.HandleFunc("POST /api/integrations/v1/sites/availability", func(w http.ResponseWriter, r *http.Request) {
		tokenID, ok := token(w, r, svc.db)
		if !ok {
			return
		}
		var req struct {
			Ref     string   `json:"ref"`
			Domains []string `json:"domains"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&req); err != nil || len(req.Domains) > 100 ||
			(req.Ref != "" && !refPattern.MatchString(req.Ref)) {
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
		if _, ok := token(w, r, svc.db); !ok {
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
		tlds, domains, err := dns.LocalZones(r.Context(), svc.db)
		if err != nil {
			respond(w, nil, err, http.StatusInternalServerError)
			return
		}
		respond(w, map[string]any{
			"checks": CheckDomains(req.Domains, tlds, domains), "localZones": tlds, "meshZones": domains,
			"suggestion": SuggestDomain(req.Service, req.Stack, tlds),
		}, nil, 0)
	})
}

// Check verifica os dominios contra as zonas locais atuais.
func (s *Service) Check(ctx context.Context, domains []string) ([]DomainCheck, error) {
	tlds, mesh, err := dns.LocalZones(ctx, s.db)
	if err != nil {
		return nil, err
	}
	return CheckDomains(domains, tlds, mesh), nil
}

func statusFor(err error) int {
	switch {
	case errors.Is(err, ErrNotOwner):
		return http.StatusForbidden
	case errors.Is(err, ErrConflict):
		return http.StatusConflict
	case strings.HasPrefix(err.Error(), "o nginx recusou") || strings.HasPrefix(err.Error(), "falha ao emitir"):
		return http.StatusBadGateway
	}
	return http.StatusBadRequest
}

func respond(w http.ResponseWriter, value any, err error, status int) {
	w.Header().Set("Cache-Control", "no-store")
	var conflict *ConflictError
	if errors.As(err, &conflict) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": err.Error(), "conflicts": conflict.Domains})
		return
	}
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

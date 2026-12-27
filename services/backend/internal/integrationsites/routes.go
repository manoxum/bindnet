package integrationsites

import (
	"context"
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/integrationsites/publishing"
	"bindnet/backend/internal/integrationsites/registry"
	"bindnet/backend/internal/integrationsites/sitespec"
)

func registerSites(mux *http.ServeMux, svc *publishing.Service, token TokenCheck, aud *audit.Client) {
	mux.HandleFunc("GET /api/integrations/v1/sites", func(w http.ResponseWriter, r *http.Request) {
		tokenID, ok := token(w, r, svc.DB)
		if !ok {
			return
		}
		sites, err := registry.List(r.Context(), svc.DB, tokenID)
		respond(w, sites, err, http.StatusInternalServerError)
	})
	mux.HandleFunc("PUT /api/integrations/v1/sites/{ref}", func(w http.ResponseWriter, r *http.Request) {
		tokenID, ok := token(w, r, svc.DB)
		if !ok {
			return
		}
		var req struct {
			sitespec.Spec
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
			checks, _ := checkDomains(r.Context(), svc.DB, site.Domains)
			config, _ := svc.Edge.Read(site.Name)
			respond(w, map[string]any{"site": site, "dns": checks, "config": config}, nil, 0)
			return
		}
		respond(w, nil, err, statusFor(err))
	})
	mux.HandleFunc("DELETE /api/integrations/v1/sites/{ref}", func(w http.ResponseWriter, r *http.Request) {
		tokenID, ok := token(w, r, svc.DB)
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
}

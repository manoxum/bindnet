package hotspot

import (
	"database/sql"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/content"
	"bindnet/backend/internal/hotspot/content/blocklists"
	"bindnet/backend/internal/hotspot/firewall"
	"bindnet/backend/internal/hotspot/isolation"
	"bindnet/backend/internal/workerapi"
)

// RegisterHotspotIsolationRoutes regista o isolamento e as regras de comunicacao.
func RegisterHotspotIsolationRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	isolation.RegisterRoutes(mux, admin, db, worker, audit)
}

// RegisterHotspotFirewallRoutes regista a politica das zonas wan/local.
func RegisterHotspotFirewallRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	firewall.RegisterRoutes(mux, admin, db, worker, audit)
}

// RegisterHotspotContentRoutes regista os planos de conteudo e as suas regras.
func RegisterHotspotContentRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	content.RegisterRoutes(mux, admin, db, worker, audit)
}

// RegisterHotspotContentCategoryRoutes regista as categorias de conteudo.
func RegisterHotspotContentCategoryRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB) {
	blocklists.RegisterRoutes(mux, admin, db)
}

// RegisterHotspotContentLinkRoutes regista o vinculo de planos a perfis e dispositivos.
func RegisterHotspotContentLinkRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client) {
	content.RegisterLinkRoutes(mux, admin, db, worker)
}

// RegisterHotspotContentScheduleRoutes regista os horarios dos planos.
func RegisterHotspotContentScheduleRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	content.RegisterScheduleRoutes(mux, admin, db, worker, audit)
}

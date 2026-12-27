// Package hotspot e a fachada do dominio do hotspot para o resto do backend:
// regista as rotas e arranca os lacos de fundo. A implementacao vive nos
// subpacotes, um por dominio (credit, timelimit, quota, content, firewall...),
// e o acesso a dados em store/*. As dependencias vao num so sentido:
// fachada -> dominios -> store.
package hotspot

import (
	"database/sql"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/blocklist"
	"bindnet/backend/internal/hotspot/credit"
	"bindnet/backend/internal/hotspot/messages"
	"bindnet/backend/internal/hotspot/panel"
	"bindnet/backend/internal/hotspot/portal"
	"bindnet/backend/internal/hotspot/quota"
	"bindnet/backend/internal/hotspot/sessions"
	"bindnet/backend/internal/hotspot/store/credittrace"
	"bindnet/backend/internal/hotspot/timelimit"
	"bindnet/backend/internal/hotspot/vouchers"
	"bindnet/backend/internal/workerapi"
)

// RegisterHotspotRoutes regista a configuracao, o estado, o ciclo de vida e os logs.
func RegisterHotspotRoutes(mux *http.ServeMux, worker *workerapi.Client, admin *auth.Administrator, audit *audit.Client, db *sql.DB) {
	panel.RegisterRoutes(mux, worker, admin, audit, db)
}

// RegisterHotspotBlocklistRoutes regista o bloqueio manual de dispositivos.
func RegisterHotspotBlocklistRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client) {
	blocklist.RegisterRoutes(mux, admin, db, worker)
}

// RegisterHotspotCreditRoutes regista o credito por dispositivo.
func RegisterHotspotCreditRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	credit.RegisterRoutes(mux, admin, db, worker, audit)
}

// RegisterHotspotCreditHistoryRoutes regista o historico de credito.
func RegisterHotspotCreditHistoryRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB) {
	credit.RegisterHistoryRoutes(mux, admin, db)
}

// RegisterHotspotTimeRoutes regista o limite por tempo.
func RegisterHotspotTimeRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	timelimit.RegisterRoutes(mux, admin, db, worker, audit)
}

// RegisterHotspotDeviceQuotaRoutes regista a cota por dispositivo.
func RegisterHotspotDeviceQuotaRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	quota.RegisterRoutes(mux, admin, db, worker, audit)
}

// RegisterHotspotSessionRoutes regista a consulta das sessoes de ligacao.
func RegisterHotspotSessionRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, creditTrace *credittrace.Client) {
	sessions.RegisterRoutes(mux, admin, db, creditTrace)
}

// RegisterHotspotVoucherRoutes regista os vouchers e os lotes.
func RegisterHotspotVoucherRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, audit *audit.Client) {
	vouchers.RegisterRoutes(mux, admin, db, audit)
}

// RegisterHotspotMessageRoutes regista as mensagens do operador.
func RegisterHotspotMessageRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	messages.RegisterRoutes(mux, admin, db, worker, audit)
}

// RegisterHotspotPortalRoutes regista o portal do cliente (sem sessao de admin).
func RegisterHotspotPortalRoutes(mux *http.ServeMux, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	portal.RegisterRoutes(mux, db, worker, audit)
}

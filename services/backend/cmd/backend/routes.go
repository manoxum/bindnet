package main

import (
	"database/sql"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/dns"
	"bindnet/backend/internal/hotspot"
	"bindnet/backend/internal/hotspot/store"
	"bindnet/backend/internal/workerapi"
)

// registerHotspot regista as rotas do hotspot (fora do main.go para o wiring
// principal nao crescer).
func registerHotspot(mux *http.ServeMux, admin *auth.Administrator, database *sql.DB, worker *workerapi.Client,
	auditClient *audit.Client, creditTrace *store.CreditTraceClient, speedHistory *hotspot.DeviceSpeedHistoryStore) {
	hotspot.RegisterHotspotRoutes(mux, worker, admin, auditClient, database)
	hotspot.RegisterHotspotDeviceRoutes(mux, admin, database, worker)
	hotspot.RegisterHotspotDeviceHistoryRoutes(mux, admin, database, worker)
	hotspot.RegisterHotspotBlocklistRoutes(mux, admin, database, worker)
	hotspot.RegisterHotspotDeviceLimitRoutes(mux, admin, database, worker)
	hotspot.RegisterHotspotDeviceQuotaRoutes(mux, admin, database, worker, auditClient)
	hotspot.RegisterHotspotDeviceSpeedHistoryRoutes(mux, admin, speedHistory)
	hotspot.RegisterHotspotCreditRoutes(mux, admin, database, worker, auditClient)
	hotspot.RegisterHotspotCreditHistoryRoutes(mux, admin, database)
	hotspot.RegisterHotspotTimeRoutes(mux, admin, database, worker, auditClient)
	hotspot.RegisterHotspotContentRoutes(mux, admin, database, worker, auditClient)
	hotspot.RegisterHotspotContentCategoryRoutes(mux, admin, database)
	hotspot.RegisterHotspotContentLinkRoutes(mux, admin, database, worker)
	hotspot.RegisterHotspotSessionRoutes(mux, admin, database, creditTrace)
	hotspot.RegisterHotspotStatsRoutes(mux, admin, database, worker)
	hotspot.RegisterHotspotProfileRoutes(mux, admin, database, worker, auditClient)
	hotspot.RegisterHotspotIsolationRoutes(mux, admin, database, worker, auditClient)
	hotspot.RegisterHotspotFirewallRoutes(mux, admin, database, worker, auditClient)
	hotspot.RegisterHotspotVoucherRoutes(mux, admin, database, auditClient)
	hotspot.RegisterHotspotMessageRoutes(mux, admin, database, worker, auditClient)
	hotspot.RegisterHotspotPortalRoutes(mux, database, worker, auditClient)
}

// registerDNS regista as rotas do DNS.
func registerDNS(mux *http.ServeMux, admin *auth.Administrator, database *sql.DB, worker *workerapi.Client, auditClient *audit.Client) {
	dns.RegisterDNSRoutes(mux, worker, admin, auditClient, database)
	dns.RegisterDNSRouteRoutes(mux, admin, database, auditClient)
	dns.RegisterDNSPeerRoutes(mux, admin, database, worker, auditClient)
	dns.RegisterDNSRecordRoutes(mux, admin, database, auditClient)
	dns.RegisterLocalTLDRoutes(mux, admin, database, auditClient)
}

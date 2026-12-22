package main

import (
	"context"
	"database/sql"
	"net"
	"net/http"
	"os"
	"time"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/backup"
	"bindnet/backend/internal/cert"
	"bindnet/backend/internal/diagnostics"
	"bindnet/backend/internal/dns"
	"bindnet/backend/internal/dnsfilter"
	"bindnet/backend/internal/dnslog"
	"bindnet/backend/internal/files"
	"bindnet/backend/internal/hotspot"
	"bindnet/backend/internal/httplog"
	"bindnet/backend/internal/integrationsites"
	"bindnet/backend/internal/inventory"
	"bindnet/backend/internal/monitor"
	"bindnet/backend/internal/nginxsites"
	"bindnet/backend/internal/notify"
	"bindnet/backend/internal/objstore"
	"bindnet/backend/internal/platform/config"
	"bindnet/backend/internal/workerapi"
)

// featureDeps reune o que as funcionalidades de ferramentas do painel
// (inventario, diagnostico, monitor, backups...) precisam. Fica fora do
// main.go para o wiring principal nao crescer a cada funcionalidade nova.
type featureDeps struct {
	mux    *http.ServeMux
	admin  *auth.Administrator
	db     *sql.DB
	worker *workerapi.Client
	audit  *audit.Client
	caPEM  string
	// edge e o mesmo gestor do nginx da pagina Nginx (um so mutex).
	edge *nginxsites.Manager
	// siteCerts emite/renova os certificados dos sites das integracoes.
	siteCerts *cert.SiteCertificates
}

func registerFeatures(deps featureDeps) {
	ctx := context.Background()
	inventory.RegisterRoutes(deps.mux, deps.admin, deps.db, deps.worker, deps.audit)
	go inventory.StartSamplingLoop(ctx, deps.db, deps.worker, time.Minute)
	dnsfilter.RegisterRoutes(deps.mux, deps.admin, deps.db, deps.audit)
	dnslog.RegisterRoutes(deps.mux, deps.admin, deps.db, deps.audit)
	hotspot.RegisterHotspotContentScheduleRoutes(deps.mux, deps.admin, deps.db, deps.worker, deps.audit)
	hotspot.RegisterHotspotImpairmentRoutes(deps.mux, deps.admin, deps.db, deps.worker, deps.audit)
	diagnostics.RegisterCaptureRoutes(deps.mux, deps.admin, deps.db, deps.worker, deps.audit)
	hotspot.RegisterHotspotDailyUsageRoutes(deps.mux, deps.admin, deps.db)
	go hotspot.StartDailyUsageFlushLoop(ctx, deps.db, time.Minute)
	notify.RegisterRoutes(deps.mux, deps.admin, deps.db, deps.audit)
	monitor.RegisterRoutes(deps.mux, deps.admin, deps.db, deps.audit)
	go monitor.NewLoop(deps.db, monitor.NewChecker(deps.caPEM)).Run(ctx, 15*time.Second)

	minioEndpoint := "http://" + net.JoinHostPort(config.Getenv("MINIO_HOST", "minio"), config.Getenv("MINIO_PORT", "9000"))
	minio := objstore.NewClient(minioEndpoint, os.Getenv("MINIO_ROOT_USER"), os.Getenv("MINIO_ROOT_PASSWORD"))
	fileService := files.NewService(deps.db, minio)
	go fileService.EnsureBucket(ctx)
	files.RegisterRoutes(deps.mux, deps.admin, fileService, deps.audit)

	backups := backup.NewService(deps.db, minio)
	backup.RegisterRoutes(deps.mux, deps.admin, backups, deps.audit)
	go backups.RunSchedule(ctx, 5*time.Minute)

	requestLog := httplog.NewService(dns.NginxConfigRoot(), deps.edge)
	httplog.RegisterRoutes(deps.mux, deps.admin, requestLog, deps.audit)
	go requestLog.RunSizeLimit(ctx, time.Minute)

	sites := integrationsites.NewService(deps.db, deps.edge, deps.siteCerts, dns.NginxConfigRoot())
	integrationsites.RegisterRoutes(deps.mux, sites, cert.RequireIntegrationToken, deps.audit)
	go sites.RenewLoop(ctx, 12*time.Hour)
}

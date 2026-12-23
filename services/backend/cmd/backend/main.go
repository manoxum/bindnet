// Comando backend e a API publica consumida pelo services/frontend.
// Guarda autenticacao e regras de negocio, mas nunca toca o host ou o
// Docker diretamente - qualquer operacao privilegiada e delegada ao
// services/worker via socket Unix (ver internal/workerapi). A logica fica
// nos pacotes internal/{auth,audit,workerapi,setup,dns,cert,hotspot} e
// internal/platform/{config,db}; este main so faz o wiring.
package main

import (
	"bindnet/backend/internal/apps"
	"bindnet/backend/internal/nginxsites"
	"context"
	"log"
	"net/http"
	"time"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/cert"
	"bindnet/backend/internal/dns"
	"bindnet/backend/internal/exposure"
	"bindnet/backend/internal/hotspot"
	"bindnet/backend/internal/hotspot/store"
	"bindnet/backend/internal/localservices"
	"bindnet/backend/internal/meshtunnel"
	"bindnet/backend/internal/notify"
	"bindnet/backend/internal/pairing"
	"bindnet/backend/internal/pangolin"
	"bindnet/backend/internal/platform/config"
	"bindnet/backend/internal/platform/db"
	"bindnet/backend/internal/portal"
	"bindnet/backend/internal/publication"
	"bindnet/backend/internal/settings"
	"bindnet/backend/internal/setup"
	"bindnet/backend/internal/workerapi"
)

func main() {
	log.SetFlags(log.LstdFlags)
	log.Println("[backend] iniciando API do painel de gestao")

	admin, err := auth.LoadOrCreate()
	if err != nil {
		log.Fatalf("[backend] erro ao preparar credenciais de administrador: %v", err)
	}

	database, err := db.Open()
	if err != nil {
		log.Fatalf("[backend] erro ao conectar no Postgres: %v", err)
	}
	defer database.Close()

	// Traz para panel_config o que ainda estiver no ambiente do container
	// (CA_COMMON_NAME). Roda antes de LoadOrImportCA de
	// proposito: numa instalacao nova, o CN importado aqui e o que a CA
	// recem-gerada vai usar. Depois disso o painel e a fonte de verdade e
	// essas variaveis podem sair do .env.
	if err := settings.ImportFromEnv(context.Background(), database); err != nil {
		log.Printf("[backend] aviso: falha ao importar configuracao do painel do ambiente: %v", err)
	}
	settings.ApplyTimezone(context.Background(), database)

	ca, err := cert.LoadOrImportCA(database)
	if err != nil {
		log.Fatalf("[backend] erro ao preparar CA local: %v", err)
	}
	if err := cert.SyncIssuedCertificatesToNginx(database); err != nil {
		log.Printf("[backend] falha no sync inicial de certificados com o nginx: %v", err)
	}

	auditClient, err := audit.Open()
	if err != nil {
		log.Fatalf("[backend] erro ao abrir a CloverDB: %v", err)
	}
	defer auditClient.Disconnect(context.Background())

	creditTrace, err := store.OpenCreditTrace(context.Background(), auditClient.DB())
	if err != nil {
		log.Fatalf("[backend] erro ao preparar trace de consumo de credito na CloverDB: %v", err)
	}

	worker := workerapi.New(config.Getenv("WORKER_SOCKET", "/run/bindnet-admin/worker.sock"))

	speedHistory := hotspot.NewDeviceSpeedHistoryStore()

	mux := http.NewServeMux()
	if err := portal.RegisterRoutes(mux, worker); err != nil {
		log.Fatalf("[backend] erro ao configurar redirecionamento do portal: %v", err)
	}
	setup.RegisterSetupRoutes(mux, admin, database, auditClient)
	settings.RegisterRoutes(mux, admin, database, auditClient)
	tunnels := pangolin.RegisterRoutes(mux, admin, database, worker, auditClient)
	auth.RegisterRoutes(mux, admin, auditClient)
	setup.RegisterDashboardRoutes(mux, worker, admin)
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
	dns.RegisterDNSRoutes(mux, worker, admin, auditClient, database)
	dns.RegisterDNSRouteRoutes(mux, admin, database, auditClient)
	dns.RegisterDNSPeerRoutes(mux, admin, database, worker, auditClient)
	dns.RegisterDNSRecordRoutes(mux, admin, database, auditClient)
	dns.RegisterLocalTLDRoutes(mux, admin, database, auditClient)
	cert.RegisterCertificateRoutes(mux, admin, database, ca, worker, auditClient)
	cert.RegisterIntegrationRoutes(mux, admin, database, ca, auditClient)
	publication.RegisterRoutes(mux, admin)

	ensureCertificate := func(name string, domains []string) error {
		return cert.EnsureLocalServiceCertificate(database, ca, name, domains)
	}
	nginxSites := nginxsites.NewManager(database, worker)
	nginxsites.RegisterRoutes(mux, admin, nginxSites, auditClient)
	applications := apps.NewService(apps.Options{
		DB: database, Worker: worker, Sites: nginxSites, EnsureCert: ensureCertificate, CAPEM: ca.CertificatePEM,
		IssueToken: func(ctx context.Context, name string) (string, string, error) {
			return cert.IssuePermanentIntegrationToken(ctx, database, name)
		},
		Revoke: func(ctx context.Context, id string) error { return cert.RevokeIntegrationToken(ctx, database, id) },
	})
	apps.RegisterRoutes(mux, admin, applications, auditClient)
	exposures := exposure.NewService(database, worker, ensureCertificate)
	exposure.RegisterRoutes(mux, admin, exposures, auditClient)
	go exposures.StartAutoLoop(context.Background(), time.Minute)
	meshTunnels := meshtunnel.NewService(database, worker, ensureCertificate)
	meshtunnel.RegisterRoutes(mux, admin, meshTunnels)
	tunnels.SetMeshGateway(meshTunnels)
	pairings := pairing.NewService(database, ca.CertificatePEM, func() {
		if err := meshTunnels.Reconcile(context.Background()); err != nil {
			log.Printf("[backend] tuneis da malha apos mudanca de emparelhamento: %v", err)
		}
	})
	meshTunnels.SetPairings(pairings)
	wirePairingHost(pairings, worker)
	pairing.RegisterRoutes(mux, admin, pairings, auditClient)
	pairings.SetNotifier(func(kind, title, message, link string, external bool) {
		notify.Publish(context.Background(), database, kind, title, message, link, external)
	})
	// Alem do aviso assinado do outro lado (sincronizacao imediata), o ciclo e a
	// rede de seguranca: 10 s para as mudancas nao esperarem meio minuto.
	go pairings.StartSyncLoop(context.Background(), 10*time.Second)
	go pairings.StartSSH(context.Background())
	go exposures.StartRefreshLoop(context.Background(), 5*time.Minute)
	go meshTunnels.StartLoop(context.Background(), 20*time.Second)
	go localservices.Start(context.Background(), database, worker, ensureCertificate)
	go tunnels.StartConnectorReconciliationLoop(context.Background())
	go hotspot.AutoStartHotspotOnBoot(database, worker, auditClient)
	go hotspot.StartHotspotReconciliationLoop(database, worker, auditClient, 15*time.Second)
	go hotspot.StartHotspotUsageSamplingLoop(database, worker, creditTrace, speedHistory, time.Second)
	go hotspot.StartContentBlocklistSyncLoop(database, 24*time.Hour)
	registerFeatures(featureDeps{mux: mux, admin: admin, db: database, worker: worker, audit: auditClient, caPEM: ca.CertificatePEM, edge: nginxSites, siteCerts: cert.NewSiteCertificates(database, ca), pairings: pairings})

	port := config.Getenv("BACKEND_PORT", "8090")
	log.Println("[backend] ouvindo em :" + port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("[backend] erro no servidor: %v", err)
	}
}

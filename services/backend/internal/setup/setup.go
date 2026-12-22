// setup.go expõe o checklist usado pela tela de configuração inicial
// (hotspot/DNS/status dos serviços) - o administrador em si vem
// exclusivamente de ADMIN_USERNAME/ADMIN_PASSWORD no .env (ver
// admin.go), nunca é criado por esta rota.
package setup

import (
	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/store"
	"bindnet/backend/internal/platform/config"
	"bindnet/backend/internal/settings"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"time"
)

type setupServiceStatus struct {
	Reachable bool   `json:"reachable"`
	Error     string `json:"error,omitempty"`
}

type setupStatusResponse struct {
	HotspotConfigured bool `json:"hotspotConfigured"`
	// SetupCompleted libera o painel: o assistente foi concluido (fuso
	// horario e malha de descoberta) ou a instalacao ja tinha hotspot
	// configurado antes deste passo existir.
	SetupCompleted bool                          `json:"setupCompleted"`
	Timezone       string                        `json:"timezone"`
	Services       map[string]setupServiceStatus `json:"services"`
}

func RegisterSetupRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, audit *audit.Client) {
	mux.HandleFunc("GET /api/setup/status", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		hotspotConfigured, err := hotspotConfigPresent(ctx, db)
		if err != nil {
			hotspotConfigured = false
		}

		completed, _ := settings.Get(ctx, db, settings.KeySetupCompleted)
		response := setupStatusResponse{
			HotspotConfigured: hotspotConfigured,
			SetupCompleted:    completed == "true" || hotspotConfigured,
			Timezone:          settings.Timezone(ctx, db),
			Services: map[string]setupServiceStatus{
				"postgres": pingPostgres(ctx, db),
				"mongo":    pingMongo(ctx, audit),
				"minio":    pingMinio(ctx),
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}))

	// Conclui o assistente: grava o fuso horario (que saiu do .env) e marca
	// o setup como feito. Hotspot, DNS e malha sao gravados pelas rotas
	// proprias antes desta chamada.
	mux.HandleFunc("POST /api/setup/complete", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Timezone string `json:"timezone"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			http.Error(w, "pedido invalido", http.StatusBadRequest)
			return
		}
		if !settings.ValidTimezone(req.Timezone) {
			http.Error(w, "fuso horario invalido", http.StatusBadRequest)
			return
		}
		if err := settings.Save(r.Context(), db, map[string]string{settings.KeyTimezone: req.Timezone, settings.KeySetupCompleted: "true"}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		settings.ApplyTimezone(r.Context(), db)
		user, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "setup_completed", user, map[string]any{"timezone": req.Timezone})
		w.WriteHeader(http.StatusNoContent)
	}))
}

func hotspotConfigPresent(ctx context.Context, db *sql.DB) (bool, error) {
	config, err := store.GetHotspotConfig(ctx, db)
	if err != nil {
		return false, err
	}
	return store.MissingHotspotRuntimeKey(config) == "", nil
}

func pingPostgres(ctx context.Context, db *sql.DB) setupServiceStatus {
	if err := db.PingContext(ctx); err != nil {
		return setupServiceStatus{Reachable: false, Error: "postgres inacessivel"}
	}
	return setupServiceStatus{Reachable: true}
}

func pingMongo(ctx context.Context, audit *audit.Client) setupServiceStatus {
	if audit == nil {
		return setupServiceStatus{Reachable: false, Error: "mongo nao inicializado"}
	}
	if err := audit.Ping(ctx); err != nil {
		return setupServiceStatus{Reachable: false, Error: "mongo inacessivel"}
	}
	return setupServiceStatus{Reachable: true}
}

func pingMinio(ctx context.Context) setupServiceStatus {
	host := config.Getenv("MINIO_HOST", "minio")
	port := config.Getenv("MINIO_PORT", "9000")
	dialer := net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, port))
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return setupServiceStatus{Reachable: false, Error: "minio nao respondeu a tempo"}
		}
		return setupServiceStatus{Reachable: false, Error: "minio inacessivel"}
	}
	_ = conn.Close()
	return setupServiceStatus{Reachable: true}
}

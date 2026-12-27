package backup

import (
	"encoding/json"
	"net/http"
	"time"

	"bindnet/backend/internal/backup/settings"
)

func registerConfigRoutes(mux *http.ServeMux, session guard, svc *Service, record recorder) {
	mux.HandleFunc("GET /api/backup/config", session(func(w http.ResponseWriter, r *http.Request) {
		cfg, err := settings.Load(r.Context(), svc.db)
		respond(w, cfg.Public(), err)
	}))
	mux.HandleFunc("PUT /api/backup/config", session(func(w http.ResponseWriter, r *http.Request) {
		var req settings.PublicConfig
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&req); err != nil {
			http.Error(w, "pedido invalido", http.StatusBadRequest)
			return
		}
		current, err := settings.Load(r.Context(), svc.db)
		if err != nil {
			respond(w, nil, err)
			return
		}
		next, err := settings.Merge(current, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		err = settings.Save(r.Context(), svc.db, next)
		record(r, "backup_config_changed", map[string]any{"schedule": next.ScheduleEnabled, "webdav": next.WebDAVURL != "", "gdrive": next.GDriveRefreshToken != ""})
		respond(w, next.Public(), err)
	}))
}

func registerCopyRoutes(mux *http.ServeMux, session guard, svc *Service, record recorder) {
	mux.HandleFunc("POST /api/backup/export", session(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Passphrase string `json:"passphrase"`
		}
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&req)
		if req.Passphrase == "" {
			cfg, _ := settings.Load(r.Context(), svc.db)
			req.Passphrase = cfg.Passphrase
		}
		data, err := svc.Build(r.Context(), req.Passphrase)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		record(r, "backup_exported", map[string]any{"bytes": len(data)})
		sendFile(w, fileName(time.Now()), data)
	}))
	mux.HandleFunc("POST /api/backup/run", session(func(w http.ResponseWriter, r *http.Request) {
		err := svc.RunNow(r.Context())
		record(r, "backup_run", map[string]any{"ok": err == nil})
		respondStatus(w, map[string]bool{"ok": true}, err, http.StatusBadGateway)
	}))
}

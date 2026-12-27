package backup

import (
	"net/http"
	"sync"
	"time"

	"bindnet/backend/internal/backup/settings"
	"bindnet/backend/internal/backup/targets"
)

// pendingDevice e o fluxo de dispositivo do Google em curso (so um).
var pendingDevice struct {
	sync.Mutex
	code    string
	expires time.Time
}

func registerGDriveRoutes(mux *http.ServeMux, session guard, svc *Service) {
	mux.HandleFunc("POST /api/backup/gdrive/connect", session(func(w http.ResponseWriter, r *http.Request) {
		cfg, err := settings.Load(r.Context(), svc.db)
		if err != nil || cfg.GDriveClientID == "" || cfg.GDriveClientSecret == "" {
			http.Error(w, "guarde primeiro o client ID e o client secret do Google", http.StatusBadRequest)
			return
		}
		code, err := targets.StartDeviceFlow(r.Context(), cfg.GDriveClientID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		pendingDevice.Lock()
		pendingDevice.code, pendingDevice.expires = code.DeviceCode, time.Now().Add(time.Duration(code.ExpiresIn)*time.Second)
		pendingDevice.Unlock()
		respond(w, map[string]any{"userCode": code.UserCode, "verificationUrl": code.VerificationURL, "interval": max(code.Interval, 5)}, nil)
	}))
	mux.HandleFunc("GET /api/backup/gdrive/connect/status", session(func(w http.ResponseWriter, r *http.Request) {
		pendingDevice.Lock()
		code, expires := pendingDevice.code, pendingDevice.expires
		pendingDevice.Unlock()
		if code == "" || time.Now().After(expires) {
			respond(w, map[string]string{"status": "expired"}, nil)
			return
		}
		cfg, err := settings.Load(r.Context(), svc.db)
		if err != nil {
			respond(w, nil, err)
			return
		}
		refresh, state, err := targets.PollDeviceFlow(r.Context(), cfg.GDriveClientID, cfg.GDriveClientSecret, code)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		if state == "connected" {
			cfg.GDriveRefreshToken, cfg.GDriveAccount = refresh, "ligado em "+time.Now().Format("02/01/2006")
			if err := settings.Save(r.Context(), svc.db, cfg); err != nil {
				respond(w, nil, err)
				return
			}
		}
		if state != "pending" {
			pendingDevice.Lock()
			pendingDevice.code = ""
			pendingDevice.Unlock()
		}
		respond(w, map[string]string{"status": state}, nil)
	}))
}

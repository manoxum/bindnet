package backup

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

// confirmWord tem de vir no cabecalho X-Backup-Confirm para restaurar:
// evita um restauro acidental por um pedido mal formado.
const confirmWord = "RESTAURAR"

// pendingDevice e o fluxo de dispositivo do Google em curso (so um).
var pendingDevice struct {
	sync.Mutex
	code    string
	expires time.Time
}

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, svc *Service, aud *audit.Client) {
	session := func(h http.HandlerFunc) http.HandlerFunc { return auth.RequireSession(admin, h) }
	record := func(r *http.Request, action string, details map[string]any) {
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), action, username, details)
	}
	mux.HandleFunc("GET /api/backup/config", session(func(w http.ResponseWriter, r *http.Request) {
		cfg, err := loadConfig(r.Context(), svc.db)
		respond(w, cfg.Public(), err)
	}))
	mux.HandleFunc("PUT /api/backup/config", session(func(w http.ResponseWriter, r *http.Request) {
		var req PublicConfig
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&req); err != nil {
			http.Error(w, "pedido invalido", http.StatusBadRequest)
			return
		}
		current, err := loadConfig(r.Context(), svc.db)
		if err != nil {
			respond(w, nil, err)
			return
		}
		next, err := merge(current, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		err = saveConfig(r.Context(), svc.db, next)
		record(r, "backup_config_changed", map[string]any{"schedule": next.ScheduleEnabled, "webdav": next.WebDAVURL != "", "gdrive": next.GDriveRefreshToken != ""})
		respond(w, next.Public(), err)
	}))
	mux.HandleFunc("POST /api/backup/export", session(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Passphrase string `json:"passphrase"`
		}
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&req)
		if req.Passphrase == "" {
			cfg, _ := loadConfig(r.Context(), svc.db)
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
	mux.HandleFunc("GET /api/backup/local", session(func(w http.ResponseWriter, r *http.Request) {
		list, err := svc.localBackups(r.Context())
		respond(w, list, err)
	}))
	mux.HandleFunc("GET /api/backup/local/{id}/download", session(func(w http.ResponseWriter, r *http.Request) {
		name, data, err := svc.readLocal(r.Context(), r.PathValue("id"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		sendFile(w, name, data)
	}))
	mux.HandleFunc("POST /api/backup/local/{id}/restore", session(func(w http.ResponseWriter, r *http.Request) {
		_, data, err := svc.readLocal(r.Context(), r.PathValue("id"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		restoreHandler(w, r, svc, data, record)
	}))
	mux.HandleFunc("POST /api/backup/restore", session(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBackupBytes))
		if err != nil {
			http.Error(w, "ficheiro demasiado grande ou incompleto", http.StatusBadRequest)
			return
		}
		restoreHandler(w, r, svc, data, record)
	}))
	registerGDriveRoutes(mux, session, svc)
}

func restoreHandler(w http.ResponseWriter, r *http.Request, svc *Service, data []byte, record func(*http.Request, string, map[string]any)) {
	if r.Header.Get("X-Backup-Confirm") != confirmWord {
		http.Error(w, "confirmacao em falta", http.StatusBadRequest)
		return
	}
	// O browser so envia cabecalhos em Latin-1: a frase-passe vem
	// percent-encoded (encodeURIComponent) para aceitar acentos.
	passphrase, err := url.PathUnescape(r.Header.Get("X-Backup-Passphrase"))
	if err != nil {
		http.Error(w, "frase-passe mal codificada", http.StatusBadRequest)
		return
	}
	snap, err := Open(passphrase, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	safety, err := svc.RestoreWithSafetyCopy(r.Context(), snap, passphrase)
	record(r, "backup_restored", map[string]any{"from": snap.CreatedAt, "schema": snap.Schema, "safetyCopy": safety, "ok": err == nil})
	respondStatus(w, map[string]string{"safetyCopy": safety}, err, http.StatusBadRequest)
}

func registerGDriveRoutes(mux *http.ServeMux, session func(http.HandlerFunc) http.HandlerFunc, svc *Service) {
	mux.HandleFunc("POST /api/backup/gdrive/connect", session(func(w http.ResponseWriter, r *http.Request) {
		cfg, err := loadConfig(r.Context(), svc.db)
		if err != nil || cfg.GDriveClientID == "" || cfg.GDriveClientSecret == "" {
			http.Error(w, "guarde primeiro o client ID e o client secret do Google", http.StatusBadRequest)
			return
		}
		code, err := startDeviceFlow(r.Context(), cfg.GDriveClientID)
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
		cfg, err := loadConfig(r.Context(), svc.db)
		if err != nil {
			respond(w, nil, err)
			return
		}
		refresh, state, err := pollDeviceFlow(r.Context(), cfg, code)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		if state == "connected" {
			cfg.GDriveRefreshToken, cfg.GDriveAccount = refresh, "ligado em "+time.Now().Format("02/01/2006")
			if err := saveConfig(r.Context(), svc.db, cfg); err != nil {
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

func sendFile(w http.ResponseWriter, name string, data []byte) {
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	_, _ = w.Write(data)
}

func respond(w http.ResponseWriter, value any, err error) {
	respondStatus(w, value, err, http.StatusInternalServerError)
}

func respondStatus(w http.ResponseWriter, value any, err error, status int) {
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

var errNotFound = errors.New("copia nao encontrada")

func (s *Service) readLocal(ctx context.Context, id string) (string, []byte, error) {
	var name, ref string
	if err := s.db.QueryRowContext(ctx, `SELECT name, ref FROM backup_runs WHERE destination = 'local' AND id::text = $1`, id).Scan(&name, &ref); err != nil {
		return "", nil, errNotFound
	}
	data, err := s.local.read(ctx, ref)
	return name, data, err
}

package backup

import (
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

type (
	// guard exige sessao do painel.
	guard    func(http.HandlerFunc) http.HandlerFunc
	recorder func(r *http.Request, action string, details map[string]any)
)

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, svc *Service, aud *audit.Client) {
	session := func(h http.HandlerFunc) http.HandlerFunc { return auth.RequireSession(admin, h) }
	record := func(r *http.Request, action string, details map[string]any) {
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), action, username, details)
	}
	registerConfigRoutes(mux, session, svc, record)
	registerCopyRoutes(mux, session, svc, record)
	registerLocalRoutes(mux, session, svc, record)
	registerGDriveRoutes(mux, session, svc)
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

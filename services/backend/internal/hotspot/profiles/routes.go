// Package profiles expoe os perfis e os limites por dispositivo.
//
// profiles/routes.go expoe as rotas HTTP de perfis de dispositivo -
// bundle nomeado e reutilizavel de limites de trafego + politica de
// credito que um dispositivo herda por padrao (ver
// store/profilestore/effective.go para a resolucao override > perfil >
// global). Nao confundir com o "perfil" heuristico de identificacao
// (inferHotspotDeviceProfile em devices/identify/infer.go) - sao
// conceitos distintos que so compartilham o nome em portugues.
package profiles

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/isolation"
	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
	"bindnet/backend/internal/workerapi"
)

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	registerProfileCatalogRoutes(mux, admin, db, audit)
	registerProfileChangeRoutes(mux, admin, db, worker, audit)
	registerDeviceProfileRoute(mux, admin, db, worker, audit)
}

// registerProfileCatalogRoutes expoe a listagem, a criacao e a leitura dos
// perfis.
func registerProfileCatalogRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, audit *audit.Client) {
	mux.HandleFunc("GET /api/hotspot/profiles", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		profiles, err := profilestore.ListProfiles(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(profiles)
	}))

	mux.HandleFunc("POST /api/hotspot/profiles", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req profilestore.ProfileRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
			http.Error(w, "campo 'name' obrigatorio", http.StatusBadRequest)
			return
		}
		if req.LimitType != "" && !limitstore.IsValidLimitType(req.LimitType, true) {
			http.Error(w, "campo 'limitType' invalido", http.StatusBadRequest)
			return
		}
		if !validProfileTimePolicy(req) {
			http.Error(w, "politica de tempo invalida (modo/periodo)", http.StatusBadRequest)
			return
		}
		profile, err := profilestore.InsertProfile(db, req)
		if errors.Is(err, profilestore.ErrNameTaken) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "profile_created", username, map[string]any{"id": profile.ID, "name": profile.Name})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(profile)
	}))

	mux.HandleFunc("GET /api/hotspot/profiles/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		profile, found, err := profilestore.GetProfile(db, r.PathValue("id"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !found {
			http.Error(w, "perfil nao encontrado", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(profile)
	}))
}

// registerProfileChangeRoutes expoe a edicao e a remocao de um perfil, que
// reaplicam as regras ao vivo aos dispositivos ligados.
func registerProfileChangeRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	mux.HandleFunc("PATCH /api/hotspot/profiles/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var req profilestore.ProfileRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
			http.Error(w, "campo 'name' obrigatorio", http.StatusBadRequest)
			return
		}
		if req.LimitType != "" && !limitstore.IsValidLimitType(req.LimitType, true) {
			http.Error(w, "campo 'limitType' invalido", http.StatusBadRequest)
			return
		}
		if !validProfileTimePolicy(req) {
			http.Error(w, "politica de tempo invalida (modo/periodo)", http.StatusBadRequest)
			return
		}
		profile, found, err := profilestore.UpdateProfile(db, id, req)
		if errors.Is(err, profilestore.ErrNameTaken) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !found {
			http.Error(w, "perfil nao encontrado", http.StatusNotFound)
			return
		}
		applyProfileShapingLive(r.Context(), db, worker, id)
		// allowInternalCommunication pode ter mudado - reaplica a
		// politica de isolamento dos clientes conectados agora.
		isolation.ApplyLive(r.Context(), db, worker)
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "profile_updated", username, map[string]any{"id": id, "name": profile.Name})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(profile)
	}))

	mux.HandleFunc("DELETE /api/hotspot/profiles/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if err := profilestore.DeleteProfile(db, id); errors.Is(err, profilestore.ErrIsDefault) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		} else if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// Dispositivos do perfil apagado voltaram pro Padrao e as regras
		// que o referenciavam sumiram - reavalia o isolamento ao vivo.
		isolation.ApplyLive(r.Context(), db, worker)
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "profile_deleted", username, map[string]any{"id": id})
		w.WriteHeader(http.StatusNoContent)
	}))
}

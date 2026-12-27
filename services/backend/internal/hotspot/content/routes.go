// Package content expoe as rotas dos planos de conteudo.
package content

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/respond"
	"bindnet/backend/internal/hotspot/store/contentstore"
	"bindnet/backend/internal/workerapi"
)

type contentPlanRequest struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	DefaultAction string `json:"defaultAction"`
}

type contentPlanDetail struct {
	contentstore.ContentPlan
	Rules []contentstore.ContentRule `json:"rules"`
}

func validContentAction(a string) bool { return a == "allow" || a == "block" }

// RegisterRoutes expoe o CRUD de planos e regras de
// conteudo. applyContentLive republica o mapa IP->plano e reaplica as
// zonas do firewall a cada mutacao, para o efeito ser imediato.
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	registerContentPlanRoutes(mux, admin, db, worker, audit)
	registerContentRuleRoutes(mux, admin, db, worker, audit)
}

// registerContentPlanRoutes expoe o CRUD dos planos de conteudo.
func registerContentPlanRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	mux.HandleFunc("GET /api/hotspot/content-plans", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		plans, err := contentstore.ListContentPlans(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respond.JSON(w, plans)
	}))

	mux.HandleFunc("POST /api/hotspot/content-plans", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req contentPlanRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
			http.Error(w, "campo 'name' obrigatorio", http.StatusBadRequest)
			return
		}
		if req.DefaultAction == "" {
			req.DefaultAction = "allow"
		}
		if !validContentAction(req.DefaultAction) {
			http.Error(w, "defaultAction invalido", http.StatusBadRequest)
			return
		}
		plan, err := contentstore.InsertContentPlan(db, strings.TrimSpace(req.Name), req.Description, req.DefaultAction)
		if errors.Is(err, contentstore.ErrContentPlanNameTaken) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "content_plan_created", username, map[string]any{"id": plan.ID, "name": plan.Name})
		w.WriteHeader(http.StatusCreated)
		respond.JSON(w, plan)
	}))

	mux.HandleFunc("GET /api/hotspot/content-plans/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		plan, found, err := contentstore.GetContentPlan(db, r.PathValue("id"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !found {
			http.Error(w, "plano nao encontrado", http.StatusNotFound)
			return
		}
		rules, err := contentstore.ListContentRules(db, plan.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respond.JSON(w, contentPlanDetail{ContentPlan: plan, Rules: rules})
	}))

	mux.HandleFunc("PATCH /api/hotspot/content-plans/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req contentPlanRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
			http.Error(w, "campo 'name' obrigatorio", http.StatusBadRequest)
			return
		}
		if req.DefaultAction == "" {
			req.DefaultAction = "allow"
		}
		if !validContentAction(req.DefaultAction) {
			http.Error(w, "defaultAction invalido", http.StatusBadRequest)
			return
		}
		plan, found, err := contentstore.UpdateContentPlan(db, r.PathValue("id"), strings.TrimSpace(req.Name), req.Description, req.DefaultAction)
		if errors.Is(err, contentstore.ErrContentPlanNameTaken) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !found {
			http.Error(w, "plano nao encontrado", http.StatusNotFound)
			return
		}
		applyContentLive(r.Context(), db, worker)
		respond.JSON(w, plan)
	}))

	mux.HandleFunc("DELETE /api/hotspot/content-plans/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		if err := contentstore.DeleteContentPlan(db, r.PathValue("id")); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		applyContentLive(r.Context(), db, worker)
		w.WriteHeader(http.StatusNoContent)
	}))
}

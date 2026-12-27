// Package isolation trata do isolamento entre clientes e das regras de comunicacao.
//
// isolation/routes.go expoe as rotas HTTP do isolamento de clientes:
// o interruptor geral (chave CLIENT_ISOLATION em hotspot_config -
// mudar exige reiniciar o hotspot, o ap_isolate do hostapd nao e
// ajustavel em runtime) e o CRUD das regras de comunicacao
// (hotspot_comm_rules). A avaliacao de precedencia mora em
// firewall/policy/pairs.go; a aplicacao ao vivo em
// isolation/apply.go.
package isolation

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/store/commstore"
	"bindnet/backend/internal/hotspot/store/settings"
	"bindnet/backend/internal/workerapi"
)

type isolationStateRequest struct {
	Enabled bool `json:"enabled"`
}

type isolationStateResponse struct {
	Enabled bool `json:"enabled"`
	// O interruptor so vale de verdade no proximo start do hotspot
	// (ap_isolate e fixado no hostapd.conf pelo create_ap) - o painel
	// avisa o operador; nunca reiniciamos o hotspot automaticamente.
	RestartRequired bool `json:"restartRequired"`
}

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	mux.HandleFunc("GET /api/hotspot/isolation", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		enabled, err := isolationEnabled(r.Context(), db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(isolationStateResponse{Enabled: enabled})
	}))

	mux.HandleFunc("PUT /api/hotspot/isolation", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req isolationStateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		value := "false"
		if req.Enabled {
			value = "true"
		}
		if err := settings.Save(r.Context(), db, map[string]string{"CLIENT_ISOLATION": value}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		ApplyLive(r.Context(), db, worker)
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "isolation_toggled", username, map[string]any{"enabled": req.Enabled})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(isolationStateResponse{Enabled: req.Enabled, RestartRequired: true})
	}))

	mux.HandleFunc("GET /api/hotspot/isolation/rules", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		rules, err := commstore.ListCommRules(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(rules)
	}))

	mux.HandleFunc("POST /api/hotspot/isolation/rules", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		req, ok := decodeCommRuleRequest(w, r, db)
		if !ok {
			return
		}
		rule, err := commstore.InsertCommRule(db, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		applyCommRuleLive(r.Context(), db, worker)
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "comm_rule_created", username, map[string]any{"id": rule.ID, "action": rule.Action})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(rule)
	}))

	mux.HandleFunc("PATCH /api/hotspot/isolation/rules/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		req, ok := decodeCommRuleRequest(w, r, db)
		if !ok {
			return
		}
		rule, found, err := commstore.UpdateCommRule(db, r.PathValue("id"), req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !found {
			http.Error(w, "regra nao encontrada", http.StatusNotFound)
			return
		}
		applyCommRuleLive(r.Context(), db, worker)
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "comm_rule_updated", username, map[string]any{"id": rule.ID, "action": rule.Action})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(rule)
	}))

	mux.HandleFunc("DELETE /api/hotspot/isolation/rules/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		found, err := commstore.DeleteCommRule(db, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !found {
			http.Error(w, "regra nao encontrada", http.StatusNotFound)
			return
		}
		applyCommRuleLive(r.Context(), db, worker)
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "comm_rule_deleted", username, map[string]any{"id": id})
		w.WriteHeader(http.StatusNoContent)
	}))
}

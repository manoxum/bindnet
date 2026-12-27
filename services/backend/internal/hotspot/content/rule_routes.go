package content

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/respond"
	"bindnet/backend/internal/hotspot/store/contentstore"
	"bindnet/backend/internal/workerapi"
)

type contentRuleRequest struct {
	Kind   string `json:"kind"`
	Value  string `json:"value"`
	Action string `json:"action"`
}

func validContentKind(k string) bool { return k == "domain" || k == "ip" || k == "category" }

// normalizeContentValue valida e normaliza o valor de uma regra conforme
// o kind. Dominio vira minusculo sem ponto/curinga na frente; ip aceita
// IP ou CIDR; category exige um slug existente.
func normalizeContentValue(db *sql.DB, kind, value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", errors.New("valor obrigatorio")
	}
	switch kind {
	case "domain":
		v := strings.ToLower(strings.TrimPrefix(strings.TrimPrefix(value, "*."), "."))
		if v == "" || strings.ContainsAny(v, " /") {
			return "", errors.New("dominio invalido")
		}
		return v, nil
	case "ip":
		if net.ParseIP(value) == nil {
			if _, _, err := net.ParseCIDR(value); err != nil {
				return "", errors.New("ip/cidr invalido")
			}
		}
		return value, nil
	case "category":
		cats, err := contentstore.ListContentCategories(db)
		if err != nil {
			return "", err
		}
		for _, c := range cats {
			if c.Slug == value {
				return value, nil
			}
		}
		return "", errors.New("categoria inexistente")
	}
	return "", errors.New("kind invalido")
}

// registerContentRuleRoutes expoe a criacao e a remocao das regras de um
// plano.
func registerContentRuleRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	mux.HandleFunc("POST /api/hotspot/content-plans/{id}/rules", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		planID := r.PathValue("id")
		if _, found, err := contentstore.GetContentPlan(db, planID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		} else if !found {
			http.Error(w, "plano nao encontrado", http.StatusNotFound)
			return
		}
		var req contentRuleRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		if req.Action == "" {
			req.Action = "block"
		}
		if !validContentKind(req.Kind) || !validContentAction(req.Action) {
			http.Error(w, "kind/action invalido", http.StatusBadRequest)
			return
		}
		value, err := normalizeContentValue(db, req.Kind, req.Value)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		rule, err := contentstore.InsertContentRule(db, planID, req.Kind, value, req.Action)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		applyContentLive(r.Context(), db, worker)
		w.WriteHeader(http.StatusCreated)
		respond.JSON(w, rule)
	}))

	mux.HandleFunc("DELETE /api/hotspot/content-rules/{ruleId}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		found, err := contentstore.DeleteContentRule(db, r.PathValue("ruleId"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !found {
			http.Error(w, "regra nao encontrada", http.StatusNotFound)
			return
		}
		applyContentLive(r.Context(), db, worker)
		w.WriteHeader(http.StatusNoContent)
	}))
}

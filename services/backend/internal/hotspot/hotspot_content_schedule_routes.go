package hotspot

import (
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/store"
	"bindnet/backend/internal/workerapi"
)

// noInternetPlanName e o plano criado sob pedido para "sem internet":
// politica padrao block, sem regras.
const noInternetPlanName = "Sem internet (horário)"

type contentScheduleRequest struct {
	Name        string `json:"name"`
	TargetType  string `json:"targetType"`
	TargetID    string `json:"targetId"`
	PlanID      string `json:"planId"`
	NoInternet  bool   `json:"noInternet"`
	Days        []int  `json:"days"`
	StartMinute int    `json:"startMinute"`
	EndMinute   int    `json:"endMinute"`
	Enabled     bool   `json:"enabled"`
}

// RegisterHotspotContentScheduleRoutes expoe o CRUD dos horarios. Cada
// mudanca reaplica o conteudo ao vivo; as viragens de janela sao aplicadas
// pelo ciclo de reconciliacao do hotspot (15s).
func RegisterHotspotContentScheduleRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, aud *audit.Client) {
	mux.HandleFunc("GET /api/hotspot/content-schedules", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		schedules, err := listContentSchedules(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, schedules)
	}))

	save := func(w http.ResponseWriter, r *http.Request, id string) {
		var req contentScheduleRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&req); err != nil {
			http.Error(w, "pedido invalido", http.StatusBadRequest)
			return
		}
		if err := normalizeScheduleRequest(db, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var err error
		if id == "" {
			err = db.QueryRow(`
				INSERT INTO hotspot_content_schedules (name, target_type, target_id, plan_id, days, start_minute, end_minute, enabled)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
				req.Name, req.TargetType, req.TargetID, req.PlanID, formatDays(req.Days), req.StartMinute, req.EndMinute, req.Enabled).Scan(&id)
		} else {
			var result sql.Result
			result, err = db.Exec(`
				UPDATE hotspot_content_schedules SET name = $2, target_type = $3, target_id = $4, plan_id = $5,
					days = $6, start_minute = $7, end_minute = $8, enabled = $9 WHERE id::text = $1`,
				id, req.Name, req.TargetType, req.TargetID, req.PlanID, formatDays(req.Days), req.StartMinute, req.EndMinute, req.Enabled)
			if n, _ := rowsAffected(result); err == nil && n == 0 {
				http.Error(w, "horario nao encontrado", http.StatusNotFound)
				return
			}
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		applyContentLive(r.Context(), db, worker)
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "content_schedule_saved", username, map[string]any{"id": id, "target": req.TargetID})
		writeJSON(w, map[string]string{"id": id})
	}
	mux.HandleFunc("POST /api/hotspot/content-schedules", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		save(w, r, "")
	}))
	mux.HandleFunc("PUT /api/hotspot/content-schedules/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		save(w, r, r.PathValue("id"))
	}))
	mux.HandleFunc("DELETE /api/hotspot/content-schedules/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		if _, err := db.Exec(`DELETE FROM hotspot_content_schedules WHERE id::text = $1`, r.PathValue("id")); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		applyContentLive(r.Context(), db, worker)
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "content_schedule_deleted", username, map[string]any{"id": r.PathValue("id")})
		w.WriteHeader(http.StatusNoContent)
	}))
}

func rowsAffected(result sql.Result) (int64, error) {
	if result == nil {
		return 0, nil
	}
	return result.RowsAffected()
}

func normalizeScheduleRequest(db *sql.DB, req *contentScheduleRequest) error {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 80 {
		return errText("nome obrigatorio (max. 80 caracteres)")
	}
	switch req.TargetType {
	case "device":
		hw, err := net.ParseMAC(req.TargetID)
		if err != nil {
			return errText("MAC do dispositivo invalido")
		}
		req.TargetID = strings.ToLower(hw.String())
	case "profile":
		if strings.TrimSpace(req.TargetID) == "" {
			return errText("perfil obrigatorio")
		}
	default:
		return errText("alvo deve ser 'profile' ou 'device'")
	}
	req.Days = parseDays(formatDays(req.Days))
	if len(req.Days) == 0 {
		return errText("escolha pelo menos um dia")
	}
	if req.StartMinute < 0 || req.StartMinute > 1439 || req.EndMinute < 0 || req.EndMinute > 1439 || req.StartMinute == req.EndMinute {
		return errText("horario invalido")
	}
	if req.NoInternet {
		planID, err := ensureNoInternetPlan(db)
		if err != nil {
			return err
		}
		req.PlanID = planID
	}
	if _, found, err := store.GetContentPlan(db, req.PlanID); err != nil || !found {
		return errText("plano de conteudo inexistente")
	}
	return nil
}

func ensureNoInternetPlan(db *sql.DB) (string, error) {
	var id string
	err := db.QueryRow(`SELECT id FROM hotspot_content_plans WHERE name = $1`, noInternetPlanName).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return "", err
	}
	plan, err := store.InsertContentPlan(db, noInternetPlanName, "Bloqueia todos os domínios públicos durante os horários de controlo parental.", "block")
	return plan.ID, err
}

type errText string

func (e errText) Error() string { return string(e) }

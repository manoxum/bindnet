package content

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/content/schedule"
	"bindnet/backend/internal/hotspot/respond"
	"bindnet/backend/internal/workerapi"
)

// RegisterScheduleRoutes expoe o CRUD dos horarios. Cada
// mudanca reaplica o conteudo ao vivo; as viragens de janela sao aplicadas
// pelo ciclo de reconciliacao do hotspot (15s).
func RegisterScheduleRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, aud *audit.Client) {
	mux.HandleFunc("GET /api/hotspot/content-schedules", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		schedules, err := schedule.List(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respond.JSON(w, schedules)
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
				req.Name, req.TargetType, req.TargetID, req.PlanID, schedule.FormatDays(req.Days), req.StartMinute, req.EndMinute, req.Enabled).Scan(&id)
		} else {
			var result sql.Result
			result, err = db.Exec(`
				UPDATE hotspot_content_schedules SET name = $2, target_type = $3, target_id = $4, plan_id = $5,
					days = $6, start_minute = $7, end_minute = $8, enabled = $9 WHERE id::text = $1`,
				id, req.Name, req.TargetType, req.TargetID, req.PlanID, schedule.FormatDays(req.Days), req.StartMinute, req.EndMinute, req.Enabled)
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
		respond.JSON(w, map[string]string{"id": id})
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

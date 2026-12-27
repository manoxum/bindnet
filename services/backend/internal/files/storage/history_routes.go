package storage

import (
	"net/http"

	"bindnet/backend/internal/files/reply"
)

// RegisterHistoryRoutes: consultar e limpar o historico (painel).
func RegisterHistoryRoutes(mux *http.ServeMux, session func(http.HandlerFunc) http.HandlerFunc, svc *Service) {
	mux.HandleFunc("GET /api/files/history", session(func(w http.ResponseWriter, r *http.Request) {
		direction := r.URL.Query().Get("direction")
		if direction != "sent" && direction != "received" {
			http.Error(w, "direction deve ser sent ou received", http.StatusBadRequest)
			return
		}
		rows, err := svc.listHistory(r.Context(), direction, 200)
		reply.JSON(w, rows, err)
	}))
	mux.HandleFunc("DELETE /api/files/history", session(func(w http.ResponseWriter, r *http.Request) {
		direction := r.URL.Query().Get("direction")
		if direction != "sent" && direction != "received" {
			http.Error(w, "direction deve ser sent ou received", http.StatusBadRequest)
			return
		}
		_, err := svc.DB.ExecContext(r.Context(), `DELETE FROM file_history WHERE direction = $1`, direction)
		reply.JSON(w, map[string]string{"direction": direction}, err)
	}))
}

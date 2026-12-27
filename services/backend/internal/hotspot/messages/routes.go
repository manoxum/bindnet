// Package messages envia mensagens do operador aos clientes.
//
// messages/routes.go expoe o CRUD de avisos que o operador envia aos
// dispositivos conectados (rotas de admin, protegidas por sessao). A
// entrega em si acontece em dois lugares: o dispositivo le o aviso na
// pagina publica bindnet.local.com (portal/message_routes.go) e, para avisos
// urgentes, tambem via push do portal cativo (messages/captive_push.go).
package messages

import (
	"database/sql"
	"net/http"
	"time"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/respond"
	"bindnet/backend/internal/hotspot/store/messagestore"
	"bindnet/backend/internal/workerapi"
)

type Response struct {
	ID        string  `json:"id"`
	Title     string  `json:"title,omitempty"`
	Body      string  `json:"body"`
	TargetMAC string  `json:"targetMac,omitempty"`
	Urgent    bool    `json:"urgent"`
	ExpiresAt *string `json:"expiresAt,omitempty"`
	CreatedAt string  `json:"createdAt"`
}

// messageToResponse converte a linha do banco no DTO JSON (reusado pela
// listagem do painel e pelas rotas publicas do portal).
func messageToResponse(m messagestore.MessageRow) Response {
	resp := Response{
		ID:        m.ID,
		Title:     m.Title,
		Body:      m.Body,
		TargetMAC: m.TargetMAC,
		Urgent:    m.Urgent,
		CreatedAt: m.CreatedAt.UTC().Format(time.RFC3339),
	}
	if m.ExpiresAt.Valid {
		s := m.ExpiresAt.Time.UTC().Format(time.RFC3339)
		resp.ExpiresAt = &s
	}
	return resp
}

func NewResponses(rows []messagestore.MessageRow) []Response {
	out := make([]Response, 0, len(rows))
	for _, m := range rows {
		out = append(out, messageToResponse(m))
	}
	return out
}

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	mux.HandleFunc("GET /api/hotspot/messages", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		rows, err := messagestore.ListActiveMessages(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respond.JSON(w, NewResponses(rows))
	}))

	mux.HandleFunc("POST /api/hotspot/messages", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		req, expiresAt, err := parseMessageCreate(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		m, err := messagestore.CreateMessage(db, req.Title, req.Body, req.TargetMAC, req.Urgent, expiresAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if m.Urgent {
			ReconcileCaptivePush(r.Context(), db, worker, m.TargetMAC)
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "hotspot_message_created", username, map[string]any{
			"id": m.ID, "targetMac": m.TargetMAC, "urgent": m.Urgent,
		})
		w.WriteHeader(http.StatusCreated)
		respond.JSON(w, messageToResponse(m))
	}))

	mux.HandleFunc("DELETE /api/hotspot/messages/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		m, found, err := messagestore.GetMessage(db, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !found {
			http.Error(w, "aviso nao encontrado", http.StatusNotFound)
			return
		}
		if _, err := messagestore.SetMessageActive(db, id, false); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if m.Urgent {
			ReconcileCaptivePush(r.Context(), db, worker, m.TargetMAC)
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "hotspot_message_removed", username, map[string]any{"id": id})
		w.WriteHeader(http.StatusNoContent)
	}))
}

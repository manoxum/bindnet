package files

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

var tokenPattern = regexp.MustCompile(`^[0-9a-f]{48}$`)

// RegisterRoutes regista as rotas do painel (sessao) e as publicas (token
// de 48 hex, sem login: link de download e caixa de rececao).
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, svc *Service, aud *audit.Client) {
	session := func(h http.HandlerFunc) http.HandlerFunc { return auth.RequireSession(admin, h) }
	mux.HandleFunc("GET /api/files", session(func(w http.ResponseWriter, r *http.Request) {
		files, err := listFiles(r.Context(), svc.db, "", false)
		respond(w, files, err)
	}))
	mux.HandleFunc("POST /api/files", session(func(w http.ResponseWriter, r *http.Request) {
		file, err := svc.Store(r.Context(), r.URL.Query().Get("name"), r.ContentLength, r.Body, "")
		if err == nil {
			username, _ := auth.SessionUser(r, admin)
			aud.Record(r.Context(), "file_uploaded", username, map[string]any{"name": file.Name, "size": file.SizeBytes})
		}
		respondStatus(w, file, err, http.StatusBadRequest)
	}))
	mux.HandleFunc("GET /api/files/item/{id}/download", session(func(w http.ResponseWriter, r *http.Request) {
		serveFile(w, r, svc, func(ctx context.Context) (File, error) { return fileByID(ctx, svc.db, r.PathValue("id")) })
	}))
	mux.HandleFunc("POST /api/files/item/{id}/rotate", session(func(w http.ResponseWriter, r *http.Request) {
		_, err := svc.db.ExecContext(r.Context(), `UPDATE shared_files SET share_token = $2 WHERE id::text = $1`, r.PathValue("id"), newToken())
		respond(w, map[string]string{"id": r.PathValue("id")}, err)
	}))
	mux.HandleFunc("DELETE /api/files/item/{id}", session(func(w http.ResponseWriter, r *http.Request) {
		file, err := fileByID(r.Context(), svc.db, r.PathValue("id"))
		if err == nil {
			err = svc.Delete(r.Context(), file)
		}
		respond(w, map[string]string{"id": r.PathValue("id")}, err)
	}))
	mux.HandleFunc("GET /api/files/boxes", session(func(w http.ResponseWriter, r *http.Request) {
		boxes, err := listBoxes(r.Context(), svc.db)
		respond(w, boxes, err)
	}))
	mux.HandleFunc("POST /api/files/boxes", session(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name  string `json:"name"`
			Hours int    `json:"hours"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&req); err != nil || req.Hours < 1 || req.Hours > 168 {
			http.Error(w, "nome e validade (1 a 168 horas) obrigatorios", http.StatusBadRequest)
			return
		}
		name := strings.TrimSpace(req.Name)
		if name == "" || len(name) > 80 {
			name = "Caixa de rececao"
		}
		box := DropBox{ID: newToken(), Name: name, ExpiresAt: time.Now().Add(time.Duration(req.Hours) * time.Hour)}
		_, err := svc.db.ExecContext(r.Context(), `INSERT INTO file_drop_boxes (id, name, expires_at) VALUES ($1, $2, $3)`, box.ID, box.Name, box.ExpiresAt)
		respond(w, box, err)
	}))
	mux.HandleFunc("DELETE /api/files/boxes/{id}", session(func(w http.ResponseWriter, r *http.Request) {
		// Fechar a caixa nao apaga o que ja chegou: os ficheiros ficam na lista.
		_, err := svc.db.ExecContext(r.Context(), `DELETE FROM file_drop_boxes WHERE id = $1`, r.PathValue("id"))
		respond(w, map[string]string{"id": r.PathValue("id")}, err)
	}))
	registerPublicRoutes(mux, svc)
}

func registerPublicRoutes(mux *http.ServeMux, svc *Service) {
	mux.HandleFunc("GET /api/files/s/{token}", func(w http.ResponseWriter, r *http.Request) {
		token := r.PathValue("token")
		if !tokenPattern.MatchString(token) {
			http.NotFound(w, r)
			return
		}
		serveFile(w, r, svc, func(ctx context.Context) (File, error) { return fileByToken(ctx, svc.db, token) })
	})
	mux.HandleFunc("GET /api/files/box/{id}", func(w http.ResponseWriter, r *http.Request) {
		box, ok := publicBox(w, r, svc)
		if ok {
			respond(w, map[string]any{"name": box.Name, "expiresAt": box.ExpiresAt, "files": box.Files}, nil)
		}
	})
	mux.HandleFunc("POST /api/files/box/{id}", func(w http.ResponseWriter, r *http.Request) {
		box, ok := publicBox(w, r, svc)
		if !ok {
			return
		}
		if box.Files >= maxBoxFiles {
			http.Error(w, "caixa cheia", http.StatusForbidden)
			return
		}
		file, err := svc.Store(r.Context(), r.URL.Query().Get("name"), r.ContentLength, r.Body, box.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		log.Printf("[backend] ficheiro %q (%d bytes) recebido na caixa %q", file.Name, file.SizeBytes, box.Name)
		respond(w, map[string]any{"name": file.Name, "sizeBytes": file.SizeBytes}, nil)
	})
}

func publicBox(w http.ResponseWriter, r *http.Request, svc *Service) (DropBox, bool) {
	id := r.PathValue("id")
	if !tokenPattern.MatchString(id) {
		http.NotFound(w, r)
		return DropBox{}, false
	}
	box, err := activeBox(r.Context(), svc.db, id)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "caixa inexistente ou expirada", http.StatusNotFound)
		return box, false
	}
	if err != nil {
		http.Error(w, "falha ao ler a caixa", http.StatusInternalServerError)
		return box, false
	}
	return box, true
}

func serveFile(w http.ResponseWriter, r *http.Request, svc *Service, load func(context.Context) (File, error)) {
	file, err := load(r.Context())
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err == nil {
		err = svc.Serve(r.Context(), w, file)
	}
	if err != nil {
		log.Printf("[backend] ficheiros: falha ao servir: %v", err)
		http.Error(w, "falha ao ler o ficheiro", http.StatusBadGateway)
	}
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

package library

import (
	"context"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/files/naming"
	"bindnet/backend/internal/files/reply"
	"bindnet/backend/internal/files/storage"
)

// RegisterRoutes regista as rotas dos ficheiros guardados: as do painel
// (sessao) e o link publico de cada um.
func RegisterRoutes(mux *http.ServeMux, session func(http.HandlerFunc) http.HandlerFunc, admin *auth.Administrator, svc *storage.Service, aud *audit.Client) {
	mux.HandleFunc("GET /api/files", session(func(w http.ResponseWriter, r *http.Request) {
		files, err := storage.ListFiles(r.Context(), svc.DB, "", false)
		for i := range files {
			files[i].PublicURL = svc.PublicURL(r.Context(), "s/"+files[i].ShareToken, files[i].PublicLink)
		}
		reply.JSON(w, files, err)
	}))
	mux.HandleFunc("POST /api/files", session(func(w http.ResponseWriter, r *http.Request) {
		file, err := svc.Store(r.Context(), r.URL.Query().Get("name"), r.ContentLength, r.Body, "")
		if err == nil {
			username, _ := auth.SessionUser(r, admin)
			aud.Record(r.Context(), "file_uploaded", username, map[string]any{"name": file.Name, "size": file.SizeBytes})
		}
		reply.JSONStatus(w, file, err, http.StatusBadRequest)
	}))
	mux.HandleFunc("GET /api/files/item/{id}/download", session(func(w http.ResponseWriter, r *http.Request) {
		serveFile(w, r, svc, func(ctx context.Context) (storage.File, error) {
			return storage.FileByID(ctx, svc.DB, r.PathValue("id"))
		})
	}))
	mux.HandleFunc("POST /api/files/item/{id}/rotate", session(func(w http.ResponseWriter, r *http.Request) {
		_, err := svc.DB.ExecContext(r.Context(), `UPDATE shared_files SET share_token = $2 WHERE id::text = $1`, r.PathValue("id"), naming.NewToken())
		reply.JSON(w, map[string]string{"id": r.PathValue("id")}, err)
	}))
	mux.HandleFunc("DELETE /api/files/item/{id}", session(func(w http.ResponseWriter, r *http.Request) {
		file, err := storage.FileByID(r.Context(), svc.DB, r.PathValue("id"))
		if err == nil {
			err = svc.Delete(r.Context(), file)
		}
		reply.JSON(w, map[string]string{"id": r.PathValue("id")}, err)
	}))
	registerFileLinks(mux, svc)
	RegisterPublicToggleRoutes(mux, admin, svc, aud)
}

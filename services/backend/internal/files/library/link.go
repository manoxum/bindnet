package library

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"

	"bindnet/backend/internal/files/naming"
	"bindnet/backend/internal/files/pages"
	"bindnet/backend/internal/files/storage"
)

func registerFileLinks(mux *http.ServeMux, svc *storage.Service) {
	// Rede local (qualquer ficheiro com token) e link do gateway/Pangolin
	// (so o que foi marcado como publico, ver public_toggle.go).
	mux.HandleFunc("GET /api/files/s/{token}", fileLink(svc, false))
	mux.HandleFunc("GET /api/files/pub/s/{token}", fileLink(svc, true))
}

// fileLink serve o link de um ficheiro: pagina para o browser, ficheiro para o resto.
func fileLink(svc *storage.Service, public bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.PathValue("token")
		if !naming.TokenPattern.MatchString(token) {
			http.NotFound(w, r)
			return
		}
		load := func(ctx context.Context) (storage.File, error) {
			f, err := storage.FileByToken(ctx, svc.DB, token)
			if err == nil && public && !f.PublicLink {
				err = sql.ErrNoRows
			}
			return f, err
		}
		if pages.WantsHTML(r) {
			f, err := load(r.Context())
			if err != nil {
				serveFilePage(w, nil)
				return
			}
			serveFilePage(w, &f)
			return
		}
		serveFile(w, r, svc, load)
	}
}

func serveFile(w http.ResponseWriter, r *http.Request, svc *storage.Service, load func(context.Context) (storage.File, error)) {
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

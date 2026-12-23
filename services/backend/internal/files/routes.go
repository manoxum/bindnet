package files

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/platform/requestip"
)

var tokenPattern = regexp.MustCompile(`^[0-9a-f]{48}$`)

// RegisterRoutes regista as rotas do painel (sessao) e as publicas (token
// de 48 hex, sem login: link de download e caixa de rececao).
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, svc *Service, aud *audit.Client) {
	session := func(h http.HandlerFunc) http.HandlerFunc { return auth.RequireSession(admin, h) }
	mux.HandleFunc("GET /api/files", session(func(w http.ResponseWriter, r *http.Request) {
		files, err := listFiles(r.Context(), svc.db, "", false)
		for i := range files {
			files[i].PublicURL = svc.publicURL(r.Context(), "s/"+files[i].ShareToken, files[i].PublicLink)
		}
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
	registerBoxRoutes(mux, session, svc)
	registerRelayRoutes(mux, session, svc, aud, admin)
	registerPublicRoutes(mux, svc)
	RegisterPublicToggleRoutes(mux, admin, svc, aud)
}

func registerPublicRoutes(mux *http.ServeMux, svc *Service) {
	// Rede local (qualquer ficheiro/caixa com token) e link do gateway/Pangolin
	// (so o que foi marcado como publico, ver public_routes.go).
	mux.HandleFunc("GET /api/files/s/{token}", fileLink(svc, false))
	mux.HandleFunc("GET /api/files/box/{id}", boxInfo(svc, false))
	mux.HandleFunc("POST /api/files/box/{id}", boxUpload(svc, false))
	mux.HandleFunc("GET /api/files/pub/s/{token}", fileLink(svc, true))
	mux.HandleFunc("GET /api/files/pub/box/{id}", boxInfo(svc, true))
	mux.HandleFunc("POST /api/files/pub/box/{id}", boxUpload(svc, true))
}

// fileLink serve o link de um ficheiro: pagina para o browser, ficheiro para o resto.
func fileLink(svc *Service, public bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.PathValue("token")
		if !tokenPattern.MatchString(token) {
			http.NotFound(w, r)
			return
		}
		load := func(ctx context.Context) (File, error) {
			f, err := fileByToken(ctx, svc.db, token)
			if err == nil && public && !f.PublicLink {
				err = sql.ErrNoRows
			}
			return f, err
		}
		if wantsHTML(r) {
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

func boxInfo(svc *Service, public bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if wantsHTML(r) {
			box, err := activeBox(r.Context(), svc.db, r.PathValue("id"))
			if err != nil || (public && !box.PublicLink) {
				serveBoxPage(w, nil)
				return
			}
			serveBoxPage(w, &box)
			return
		}
		box, ok := publicBox(w, r, svc, public)
		if ok {
			respond(w, map[string]any{"name": box.Name, "expiresAt": box.ExpiresAt, "files": box.Files}, nil)
		}
	}
}

func boxUpload(svc *Service, public bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		box, ok := publicBox(w, r, svc, public)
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
		svc.copyToHost(r.Context(), box, file)
		svc.emit("📥 Ficheiro recebido", file.Name+" ("+humanSize(file.SizeBytes)+") chegou à caixa «"+box.Name+"».", "/files#receive")
		svc.logHistory(historyRow{Direction: "received", Name: file.Name, Size: file.SizeBytes, Remote: requestip.ClientIP(r), Bytes: file.SizeBytes, Status: "completed", Origin: box.Name})
		respond(w, map[string]any{"name": file.Name, "sizeBytes": file.SizeBytes}, nil)
	}
}

func publicBox(w http.ResponseWriter, r *http.Request, svc *Service, public bool) (DropBox, bool) {
	id := r.PathValue("id")
	if !tokenPattern.MatchString(id) {
		http.NotFound(w, r)
		return DropBox{}, false
	}
	box, err := activeBox(r.Context(), svc.db, id)
	if err == nil && public && !box.PublicLink {
		err = sql.ErrNoRows
	}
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

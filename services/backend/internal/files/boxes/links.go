package boxes

import (
	"database/sql"
	"errors"
	"log"
	"net/http"

	"bindnet/backend/internal/files/naming"
	"bindnet/backend/internal/files/pages"
	"bindnet/backend/internal/files/reply"
	"bindnet/backend/internal/files/storage"
	"bindnet/backend/internal/platform/requestip"
)

func registerBoxLinks(mux *http.ServeMux, svc *Service) {
	// Rede local (qualquer caixa com token) e link do gateway/Pangolin
	// (so o que foi marcado como publico).
	mux.HandleFunc("GET /api/files/box/{id}", boxInfo(svc, false))
	mux.HandleFunc("POST /api/files/box/{id}", boxUpload(svc, false))
	mux.HandleFunc("GET /api/files/pub/box/{id}", boxInfo(svc, true))
	mux.HandleFunc("POST /api/files/pub/box/{id}", boxUpload(svc, true))
}

func boxInfo(svc *Service, public bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if pages.WantsHTML(r) {
			box, err := activeBox(r.Context(), svc.DB, r.PathValue("id"))
			if err != nil || (public && !box.PublicLink) {
				serveBoxPage(w, nil)
				return
			}
			serveBoxPage(w, &box)
			return
		}
		box, ok := publicBox(w, r, svc, public)
		if ok {
			reply.JSON(w, map[string]any{"name": box.Name, "expiresAt": box.ExpiresAt, "files": box.Files}, nil)
		}
	}
}

func boxUpload(svc *Service, public bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		box, ok := publicBox(w, r, svc, public)
		if !ok {
			return
		}
		if box.Files >= storage.MaxBoxFiles {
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
		svc.Emit("📥 Ficheiro recebido", file.Name+" ("+naming.HumanSize(file.SizeBytes)+") chegou à caixa «"+box.Name+"».", "/files#receive")
		svc.LogHistory(storage.HistoryRow{Direction: "received", Name: file.Name, Size: file.SizeBytes, Remote: requestip.ClientIP(r), Bytes: file.SizeBytes, Status: "completed", Origin: box.Name})
		reply.JSON(w, map[string]any{"name": file.Name, "sizeBytes": file.SizeBytes}, nil)
	}
}

func publicBox(w http.ResponseWriter, r *http.Request, svc *Service, public bool) (DropBox, bool) {
	id := r.PathValue("id")
	if !naming.TokenPattern.MatchString(id) {
		http.NotFound(w, r)
		return DropBox{}, false
	}
	box, err := activeBox(r.Context(), svc.DB, id)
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

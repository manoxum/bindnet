package backup

import (
	"io"
	"net/http"
	"net/url"

	"bindnet/backend/internal/backup/archive"
	"bindnet/backend/internal/backup/targets"
)

func registerLocalRoutes(mux *http.ServeMux, session guard, svc *Service, record recorder) {
	mux.HandleFunc("GET /api/backup/local", session(func(w http.ResponseWriter, r *http.Request) {
		list, err := svc.localBackups(r.Context())
		respond(w, list, err)
	}))
	mux.HandleFunc("GET /api/backup/local/{id}/download", session(func(w http.ResponseWriter, r *http.Request) {
		name, data, err := svc.readLocal(r.Context(), r.PathValue("id"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		sendFile(w, name, data)
	}))
	mux.HandleFunc("POST /api/backup/local/{id}/restore", session(func(w http.ResponseWriter, r *http.Request) {
		_, data, err := svc.readLocal(r.Context(), r.PathValue("id"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		restoreHandler(w, r, svc, data, record)
	}))
	mux.HandleFunc("POST /api/backup/restore", session(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, targets.MaxBytes))
		if err != nil {
			http.Error(w, "ficheiro demasiado grande ou incompleto", http.StatusBadRequest)
			return
		}
		restoreHandler(w, r, svc, data, record)
	}))
}

// confirmWord tem de vir no cabecalho X-Backup-Confirm para restaurar:
// evita um restauro acidental por um pedido mal formado.
const confirmWord = "RESTAURAR"

func restoreHandler(w http.ResponseWriter, r *http.Request, svc *Service, data []byte, record recorder) {
	if r.Header.Get("X-Backup-Confirm") != confirmWord {
		http.Error(w, "confirmacao em falta", http.StatusBadRequest)
		return
	}
	// O browser so envia cabecalhos em Latin-1: a frase-passe vem
	// percent-encoded (encodeURIComponent) para aceitar acentos.
	passphrase, err := url.PathUnescape(r.Header.Get("X-Backup-Passphrase"))
	if err != nil {
		http.Error(w, "frase-passe mal codificada", http.StatusBadRequest)
		return
	}
	snap, err := archive.Open(passphrase, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	safety, err := svc.RestoreWithSafetyCopy(r.Context(), snap, passphrase)
	record(r, "backup_restored", map[string]any{"from": snap.CreatedAt, "schema": snap.Schema, "safetyCopy": safety, "ok": err == nil})
	respondStatus(w, map[string]string{"safetyCopy": safety}, err, http.StatusBadRequest)
}

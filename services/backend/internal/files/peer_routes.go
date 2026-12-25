package files

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

func decodeJSON(r io.Reader, out any) error { return json.NewDecoder(r).Decode(out) }

// RegisterPanelRoutes expoe, ao painel, a troca de ficheiros com os pares.
func (p *Peers) RegisterPanelRoutes(mux *http.ServeMux, admin *auth.Administrator, aud *audit.Client) {
	session := func(h http.HandlerFunc) http.HandlerFunc { return auth.RequireSession(admin, h) }
	record := func(r *http.Request, action string, data map[string]any) {
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), action, username, data)
	}
	mux.HandleFunc("GET /api/files/peers", session(func(w http.ResponseWriter, r *http.Request) {
		nodes, err := p.nodes(r.Context(), "")
		respond(w, nodes, err)
	}))
	mux.HandleFunc("POST /api/files/item/{id}/send/{pid}", session(func(w http.ResponseWriter, r *http.Request) {
		file, err := fileByID(r.Context(), p.svc.db, r.PathValue("id"))
		if err == nil {
			err = p.Send(r.Context(), r.PathValue("pid"), file)
		}
		if err == nil {
			record(r, "file_sent_to_peer", map[string]any{"name": file.Name, "pairing": r.PathValue("pid")})
		}
		respondStatus(w, map[string]string{"id": r.PathValue("id")}, err, http.StatusBadGateway)
	}))
	mux.HandleFunc("POST /api/files/peers/{pid}/upload", session(func(w http.ResponseWriter, r *http.Request) {
		file, err := p.upload(r)
		if err == nil {
			record(r, "file_sent_to_peer", map[string]any{"name": file.Name, "pairing": r.PathValue("pid")})
		}
		respondStatus(w, file, err, http.StatusBadRequest)
	}))
	mux.HandleFunc("POST /api/files/item/{id}/peer-visible", session(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Visible bool `json:"visible"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 512)).Decode(&req) != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		err := setPeerVisible(r.Context(), p.svc.db, r.PathValue("id"), req.Visible)
		respond(w, map[string]bool{"visible": req.Visible}, err)
	}))
	mux.HandleFunc("GET /api/files/inbox", session(func(w http.ResponseWriter, r *http.Request) {
		list, err := listReceived(r.Context(), p.svc.db)
		respond(w, list, err)
	}))
	mux.HandleFunc("POST /api/files/inbox/{id}/accept", session(func(w http.ResponseWriter, r *http.Request) {
		rec, err := receivedByID(r.Context(), p.svc.db, r.PathValue("id"))
		if err == nil && rec.State != inboxPending {
			err = errors.New("este ficheiro já foi aceite")
		}
		var file File
		if err == nil {
			file, err = insertFile(r.Context(), p.svc.db, File{Name: rec.Name, SizeBytes: rec.SizeBytes, ContentType: rec.ContentType, objectKey: rec.objectKey})
		}
		if err == nil {
			_, err = p.svc.db.ExecContext(r.Context(), `UPDATE peer_files_in SET state = $2 WHERE id::text = $1`, rec.ID, inboxAccepted)
		}
		if err == nil {
			record(r, "peer_file_accepted", map[string]any{"name": rec.Name, "from": rec.PeerName})
		}
		respondStatus(w, file, err, http.StatusBadRequest)
	}))
	mux.HandleFunc("DELETE /api/files/inbox/{id}", session(func(w http.ResponseWriter, r *http.Request) {
		rec, err := receivedByID(r.Context(), p.svc.db, r.PathValue("id"))
		if errors.Is(err, sql.ErrNoRows) {
			respond(w, map[string]string{"id": r.PathValue("id")}, nil)
			return
		}
		if err == nil && rec.State == inboxPending { // o aceite pertence agora a shared_files
			err = p.svc.blobs.Delete(bucket, rec.objectKey)
		}
		if err == nil {
			_, err = p.svc.db.ExecContext(r.Context(), `DELETE FROM peer_files_in WHERE id::text = $1`, rec.ID)
		}
		respond(w, map[string]string{"id": rec.ID}, err)
	}))
	mux.HandleFunc("GET /api/files/peers/{pid}/shared", session(func(w http.ResponseWriter, r *http.Request) {
		list, err := p.ListShared(r.Context(), r.PathValue("pid"))
		respondStatus(w, list, err, http.StatusBadGateway)
	}))
	mux.HandleFunc("POST /api/files/peers/{pid}/shared/{fid}/fetch", session(func(w http.ResponseWriter, r *http.Request) {
		file, err := p.Fetch(r.Context(), r.PathValue("pid"), r.PathValue("fid"))
		if err == nil {
			record(r, "peer_file_fetched", map[string]any{"name": file.Name, "pairing": r.PathValue("pid")})
		}
		respondStatus(w, file, err, http.StatusBadGateway)
	}))
}

package peers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/files/peers/mailbox"
	"bindnet/backend/internal/files/reply"
	"bindnet/backend/internal/files/storage"
)

// RegisterPanelRoutes expoe, ao painel, a troca de ficheiros com os pares.
func (p *Peers) RegisterPanelRoutes(mux *http.ServeMux, admin *auth.Administrator, aud *audit.Client) {
	session := func(h http.HandlerFunc) http.HandlerFunc { return auth.RequireSession(admin, h) }
	record := func(r *http.Request, action string, data map[string]any) {
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), action, username, data)
	}
	mux.HandleFunc("GET /api/files/peers", session(func(w http.ResponseWriter, r *http.Request) {
		nodes, err := p.Nodes(r.Context(), "")
		reply.JSON(w, nodes, err)
	}))
	mux.HandleFunc("POST /api/files/item/{id}/send/{pid}", session(func(w http.ResponseWriter, r *http.Request) {
		file, err := storage.FileByID(r.Context(), p.Store.DB, r.PathValue("id"))
		if err == nil {
			err = p.Send(r.Context(), r.PathValue("pid"), file)
		}
		if err == nil {
			record(r, "file_sent_to_peer", map[string]any{"name": file.Name, "pairing": r.PathValue("pid")})
		}
		reply.JSONStatus(w, map[string]string{"id": r.PathValue("id")}, err, http.StatusBadGateway)
	}))
	mux.HandleFunc("POST /api/files/peers/{pid}/upload", session(func(w http.ResponseWriter, r *http.Request) {
		file, err := p.upload(r)
		if err == nil {
			record(r, "file_sent_to_peer", map[string]any{"name": file.Name, "pairing": r.PathValue("pid")})
		}
		reply.JSONStatus(w, file, err, http.StatusBadRequest)
	}))
	mux.HandleFunc("POST /api/files/item/{id}/peer-visible", session(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Visible bool `json:"visible"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 512)).Decode(&req) != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		err := storage.SetPeerVisible(r.Context(), p.Store.DB, r.PathValue("id"), req.Visible)
		reply.JSON(w, map[string]bool{"visible": req.Visible}, err)
	}))
	mux.HandleFunc("GET /api/files/inbox", session(func(w http.ResponseWriter, r *http.Request) {
		list, err := mailbox.ListReceived(r.Context(), p.Store.DB)
		reply.JSON(w, list, err)
	}))
	mux.HandleFunc("POST /api/files/inbox/{id}/accept", session(func(w http.ResponseWriter, r *http.Request) {
		rec, err := mailbox.ReceivedByID(r.Context(), p.Store.DB, r.PathValue("id"))
		if err == nil && rec.State != mailbox.InboxPending {
			err = errors.New("este ficheiro já foi aceite")
		}
		var file storage.File
		if err == nil {
			file, err = storage.InsertFile(r.Context(), p.Store.DB, storage.File{Name: rec.Name, SizeBytes: rec.SizeBytes, ContentType: rec.ContentType, ObjectKey: rec.ObjectKey})
		}
		if err == nil {
			_, err = p.Store.DB.ExecContext(r.Context(), `UPDATE peer_files_in SET state = $2 WHERE id::text = $1`, rec.ID, mailbox.InboxAccepted)
		}
		if err == nil {
			record(r, "peer_file_accepted", map[string]any{"name": rec.Name, "from": rec.PeerName})
		}
		reply.JSONStatus(w, file, err, http.StatusBadRequest)
	}))
	mux.HandleFunc("DELETE /api/files/inbox/{id}", session(func(w http.ResponseWriter, r *http.Request) {
		rec, err := mailbox.ReceivedByID(r.Context(), p.Store.DB, r.PathValue("id"))
		if errors.Is(err, sql.ErrNoRows) {
			reply.JSON(w, map[string]string{"id": r.PathValue("id")}, nil)
			return
		}
		if err == nil && rec.State == mailbox.InboxPending { // o aceite pertence agora a shared_files
			err = p.Store.Blobs.Delete(storage.Bucket, rec.ObjectKey)
		}
		if err == nil {
			_, err = p.Store.DB.ExecContext(r.Context(), `DELETE FROM peer_files_in WHERE id::text = $1`, rec.ID)
		}
		reply.JSON(w, map[string]string{"id": rec.ID}, err)
	}))
	mux.HandleFunc("GET /api/files/peers/{pid}/shared", session(func(w http.ResponseWriter, r *http.Request) {
		list, err := p.ListShared(r.Context(), r.PathValue("pid"))
		reply.JSONStatus(w, list, err, http.StatusBadGateway)
	}))
	mux.HandleFunc("POST /api/files/peers/{pid}/shared/{fid}/fetch", session(func(w http.ResponseWriter, r *http.Request) {
		file, err := p.Fetch(r.Context(), r.PathValue("pid"), r.PathValue("fid"))
		if err == nil {
			record(r, "peer_file_fetched", map[string]any{"name": file.Name, "pairing": r.PathValue("pid")})
		}
		reply.JSONStatus(w, file, err, http.StatusBadGateway)
	}))
}

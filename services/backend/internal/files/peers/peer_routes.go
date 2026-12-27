package peers

import (
	"log"
	"net/http"

	"bindnet/backend/internal/files/peers/mailbox"
	"bindnet/backend/internal/files/reply"
	"bindnet/backend/internal/files/storage"
)

// RegisterPeerRoutes regista os pedidos que o outro Bindnet faz a este.
func (p *Peers) RegisterPeerRoutes(mux *http.ServeMux) {
	base := "/api/mesh/pairing/{id}/files/"
	mux.HandleFunc("PUT "+base+"inbox", p.receive)
	p.registerMeshRoutes(mux, base)
	mux.HandleFunc("GET "+base+"shared", func(w http.ResponseWriter, r *http.Request) {
		pr, ok := p.PeerAuth(w, r)
		if !ok || !p.VerifyEmpty(w, r, pr) {
			return
		}
		if pr.Mobile {
			list, err := mailbox.ListForPhone(r.Context(), p.Store.DB, pr.ID)
			reply.JSON(w, map[string]any{"files": list}, err)
			return
		}
		list, err := storage.ListPeerVisible(r.Context(), p.Store.DB)
		reply.JSON(w, map[string]any{"files": list}, err)
	})
	mux.HandleFunc("GET "+base+"shared/{fileId}", func(w http.ResponseWriter, r *http.Request) {
		pr, ok := p.PeerAuth(w, r)
		if !ok || !p.VerifyEmpty(w, r, pr) {
			return
		}
		file, err := storage.FileByID(r.Context(), p.Store.DB, r.PathValue("fileId"))
		sent := err == nil && pr.Mobile && mailbox.SentToPhone(r.Context(), p.Store.DB, pr.ID, file.ID)
		if err != nil || (!file.PeerVisible && !sent) {
			http.Error(w, "ficheiro não disponível para os pares", http.StatusNotFound)
			return
		}
		if err := p.Store.Serve(r.Context(), w, file); err != nil {
			log.Printf("[backend] ficheiros: falha a servir %s a um par: %v", file.ID, err)
			return
		}
		if sent {
			mailbox.MarkFetched(r.Context(), p.Store.DB, pr.ID, file.ID)
		}
	})
}

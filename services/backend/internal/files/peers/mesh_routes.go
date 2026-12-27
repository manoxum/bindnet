package peers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"bindnet/backend/internal/files/peers/mailbox"
	"bindnet/backend/internal/files/peers/mesh"
	"bindnet/backend/internal/files/reply"
	"bindnet/backend/internal/pairing"
)

// registerMeshRoutes regista a ponte da malha: um celular ve, atraves do seu
// computador, os outros nos e o que eles partilham; e um computador pergunta
// que celulares daqui aceitam ficheiros. Enviar e o PUT inbox com ?to=.
func (p *Peers) registerMeshRoutes(mux *http.ServeMux, base string) {
	// phone serve so um celular com acesso a malha, com o pedido assinado.
	phone := func(h func(http.ResponseWriter, *http.Request, pairing.Pairing)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			pr, ok := p.PeerAuth(w, r)
			if !ok || !p.VerifyEmpty(w, r, pr) {
				return
			}
			if !mesh.UsesMesh(pr) {
				http.Error(w, errMeshNotAllowed.Error(), http.StatusForbidden)
				return
			}
			h(w, r, pr)
		}
	}
	mux.HandleFunc("GET "+base+"nodes", phone(func(w http.ResponseWriter, r *http.Request, pr pairing.Pairing) {
		nodes, err := p.Nodes(r.Context(), pr.ID)
		reply.JSON(w, map[string]any{"nodes": nodes, "visible": mailbox.MeshVisible(r.Context(), p.Store.DB, pr.ID)}, err)
	}))
	mux.HandleFunc("GET "+base+"nodes/{node}/shared", phone(func(w http.ResponseWriter, r *http.Request, _ pairing.Pairing) {
		list, err := p.ListShared(r.Context(), r.PathValue("node"))
		reply.JSONStatus(w, map[string]any{"files": list}, err, http.StatusFailedDependency)
	}))
	mux.HandleFunc("GET "+base+"nodes/{node}/shared/{fileId}", phone(func(w http.ResponseWriter, r *http.Request, _ pairing.Pairing) {
		if err := p.passThrough(w, r, r.PathValue("node"), r.PathValue("fileId")); err != nil {
			log.Printf("[backend] ficheiros: falha a trazer um ficheiro da malha para um celular: %v", err)
		}
	}))
	mux.HandleFunc("POST "+base+"visibility", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 512))
		pr, err := p.Pairing.SignedMobile(r, r.PathValue("id"), body)
		var req struct {
			Visible bool `json:"visible"`
		}
		switch {
		case err != nil:
			http.Error(w, "assinatura inválida", http.StatusUnauthorized)
		case json.Unmarshal(body, &req) != nil:
			http.Error(w, "corpo inválido", http.StatusBadRequest)
		case !mesh.UsesMesh(pr):
			http.Error(w, errMeshNotAllowed.Error(), http.StatusForbidden)
		default:
			reply.JSON(w, req, mailbox.SetMeshVisible(r.Context(), p.Store.DB, pr.ID, req.Visible))
		}
	})
	mux.HandleFunc("GET "+base+"phones", func(w http.ResponseWriter, r *http.Request) {
		pr, ok := p.PeerAuth(w, r)
		if !ok || !p.VerifyEmpty(w, r, pr) {
			return
		}
		if pr.Mobile {
			http.Error(w, "só para outros computadores", http.StatusForbidden)
			return
		}
		phones, err := p.OwnPhones(r.Context())
		reply.JSON(w, map[string]any{"phones": phones}, err)
	})
}

// passThrough traz um ficheiro partilhado por outro no direto para o celular,
// sem o guardar aqui.
func (p *Peers) passThrough(w http.ResponseWriter, r *http.Request, node, fileID string) error {
	resp, err := p.OpenShared(r.Context(), node, fileID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusFailedDependency)
		return err
	}
	defer resp.Body.Close()
	for _, header := range []string{"Content-Type", "Content-Length", "Content-Disposition"} {
		if value := resp.Header.Get(header); value != "" {
			w.Header().Set(header, value)
		}
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, err = io.Copy(w, resp.Body)
	return err
}

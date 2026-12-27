package vpn

import (
	"encoding/json"
	"fmt"
	"net/http"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/vpn/policies"
	"bindnet/backend/internal/vpn/store"
)

// registerDynamic expoe o CRUD dos perfis dinamicos (Postgres, nao o egress).
func (r *routes) registerDynamic(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/vpn/dynamic-profiles", auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
		_, list, err := store.ListDynamic(req.Context(), r.db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, list)
	}))
	save := func(create bool) http.HandlerFunc {
		return auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
			var d policies.DynamicProfile
			if json.NewDecoder(http.MaxBytesReader(w, req.Body, 16<<10)).Decode(&d) != nil {
				http.Error(w, "corpo invalido", http.StatusBadRequest)
				return
			}
			if create {
				d.ID = policies.NewDynamicID()
			} else {
				d.ID = req.PathValue("id")
				if !policies.DynamicIDPattern.MatchString(d.ID) {
					http.Error(w, "identificador invalido", http.StatusBadRequest)
					return
				}
				if ok, err := store.DynamicExists(req.Context(), r.db, d.ID); err != nil || !ok {
					http.Error(w, "perfil dinamico inexistente", http.StatusNotFound)
					return
				}
			}
			d, err := d.Validate()
			if err == nil {
				err = store.SaveDynamic(req.Context(), r.db, d)
			}
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			user, _ := auth.SessionUser(req, r.admin)
			r.aud.Record(req.Context(), "vpn_dynamic_profile_saved", user, map[string]any{"id": d.ID, "name": d.Name, "sources": len(d.Sources)})
			writeJSON(w, d)
		})
	}
	mux.HandleFunc("POST /api/vpn/dynamic-profiles", save(true))
	mux.HandleFunc("PUT /api/vpn/dynamic-profiles/{id}", save(false))
	mux.HandleFunc("DELETE /api/vpn/dynamic-profiles/{id}", auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
		id := req.PathValue("id")
		if !policies.DynamicIDPattern.MatchString(id) {
			http.Error(w, "identificador invalido", http.StatusBadRequest)
			return
		}
		use, err := store.DynamicInUse(req.Context(), r.db, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if use > 0 {
			http.Error(w, fmt.Sprintf("o perfil esta em uso em %d local(is): troque-o primeiro", use), http.StatusConflict)
			return
		}
		if err := store.DeleteDynamic(req.Context(), r.db, id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		user, _ := auth.SessionUser(req, r.admin)
		r.aud.Record(req.Context(), "vpn_dynamic_profile_removed", user, map[string]any{"id": id})
		w.WriteHeader(http.StatusNoContent)
	}))
}

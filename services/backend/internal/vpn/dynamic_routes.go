package vpn

import (
	"bindnet/backend/internal/auth"
	"encoding/json"
	"fmt"
	"net/http"
)

// registerDynamic expoe o CRUD dos perfis dinamicos (Postgres, nao o egress).
func (r *routes) registerDynamic(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/vpn/dynamic-profiles", auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
		_, list, err := ListDynamic(req.Context(), r.db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, list)
	}))
	save := func(create bool) http.HandlerFunc {
		return auth.RequireSession(r.admin, func(w http.ResponseWriter, req *http.Request) {
			var d DynamicProfile
			if json.NewDecoder(http.MaxBytesReader(w, req.Body, 16<<10)).Decode(&d) != nil {
				http.Error(w, "corpo invalido", http.StatusBadRequest)
				return
			}
			if create {
				d.ID = newDynamicID()
			} else {
				d.ID = req.PathValue("id")
				if !dynamicIDPattern.MatchString(d.ID) {
					http.Error(w, "identificador invalido", http.StatusBadRequest)
					return
				}
				if ok, err := dynamicExists(req.Context(), r.db, d.ID); err != nil || !ok {
					http.Error(w, "perfil dinamico inexistente", http.StatusNotFound)
					return
				}
			}
			d, err := d.validate()
			if err == nil {
				err = saveDynamic(req.Context(), r.db, d)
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
		if !dynamicIDPattern.MatchString(id) {
			http.Error(w, "identificador invalido", http.StatusBadRequest)
			return
		}
		use, err := dynamicInUse(req.Context(), r.db, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if use > 0 {
			http.Error(w, fmt.Sprintf("o perfil esta em uso em %d local(is): troque-o primeiro", use), http.StatusConflict)
			return
		}
		if err := deleteDynamic(req.Context(), r.db, id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		user, _ := auth.SessionUser(req, r.admin)
		r.aud.Record(req.Context(), "vpn_dynamic_profile_removed", user, map[string]any{"id": id})
		w.WriteHeader(http.StatusNoContent)
	}))
}

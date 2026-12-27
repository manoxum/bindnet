// routes.go expoe a tabela local_dns_records para o painel: cada
// hostname e tambem uma zona por sufixo. Por exemplo, empresa.local cobre
// empresa.local e todo *.empresa.local; o endereco opcional fixa um A
// record para a zona, enquanto a ausencia dele preserva o loopback da view
// host do split-horizon.
package records

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, audit *audit.Client) {
	registerList(mux, admin, db)
	registerSave(mux, admin, db, audit)
	registerRemoval(mux, admin, db, audit)
}

func registerList(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB) {
	mux.HandleFunc("GET /api/dns/records", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.QueryContext(r.Context(), `
			SELECT hostname, loopback_offset, address::text, source, origin_tld, created_at
			FROM local_dns_records
			ORDER BY source, origin_tld NULLS FIRST, hostname
		`)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		records := []record{}
		for rows.Next() {
			var record record
			if err := rows.Scan(&record.Hostname, &record.LoopbackOffset, &record.ConfiguredAddress, &record.Source, &record.OriginTLD, &record.CreatedAt); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			record.Address = offsetToLoopback(record.LoopbackOffset)
			if record.ConfiguredAddress != nil {
				record.Address = *record.ConfiguredAddress
			}
			records = append(records, record)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(records)
	}))
}

func registerRemoval(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, audit *audit.Client) {
	mux.HandleFunc("DELETE /api/dns/records", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		if _, err := db.ExecContext(r.Context(), `DELETE FROM local_dns_records`); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "dns_records_cleared", username, nil)
		w.WriteHeader(http.StatusNoContent)
	}))

	mux.HandleFunc("DELETE /api/dns/records/dynamic", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		if _, err := db.ExecContext(r.Context(), `DELETE FROM local_dns_records WHERE source = 'dynamic'`); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "dns_dynamic_records_cleared", username, nil)
		w.WriteHeader(http.StatusNoContent)
	}))

	mux.HandleFunc("DELETE /api/dns/records/{hostname}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		hostname := r.PathValue("hostname")
		if hostname == "" {
			http.Error(w, "hostname obrigatorio", http.StatusBadRequest)
			return
		}
		if _, err := db.ExecContext(r.Context(), `DELETE FROM local_dns_records WHERE hostname = $1`, hostname); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "dns_record_removed", username, map[string]any{"hostname": hostname})
		w.WriteHeader(http.StatusNoContent)
	}))
}

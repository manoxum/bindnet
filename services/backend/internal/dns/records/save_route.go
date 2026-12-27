package records

import (
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/dns/names"
)

func registerSave(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, audit *audit.Client) {
	mux.HandleFunc("POST /api/dns/records", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Hostname string `json:"hostname"`
			Address  string `json:"address"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		// O operador pode colar um FQDN canonico (empresa.local.). Armazena
		// sem o ponto final, como o dns-provider faz antes de comparar zonas.
		hostname := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(req.Hostname)), ".")
		if hostname == "" || !names.ValidDomain(hostname) {
			http.Error(w, "hostname invalido", http.StatusBadRequest)
			return
		}
		var address any
		if rawAddress := strings.TrimSpace(req.Address); rawAddress != "" {
			ip := net.ParseIP(rawAddress)
			if ip == nil || ip.To4() == nil {
				http.Error(w, "IP IPv4 invalido", http.StatusBadRequest)
				return
			}
			address = ip.To4().String()
		}

		if _, err := db.ExecContext(r.Context(), `
			INSERT INTO local_dns_records (hostname, loopback_offset, address, source, origin_tld)
			VALUES ($1, nextval('local_dns_records_offset_seq'), $2, 'manual', NULL)
			ON CONFLICT (hostname) DO UPDATE
			SET address = EXCLUDED.address, source = 'manual', origin_tld = NULL
		`, hostname, address); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var record record
		record.Hostname = hostname
		err := db.QueryRowContext(r.Context(), `
			SELECT loopback_offset, address::text, source, origin_tld, created_at FROM local_dns_records WHERE hostname = $1
		`, hostname).Scan(&record.LoopbackOffset, &record.ConfiguredAddress, &record.Source, &record.OriginTLD, &record.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		record.Address = offsetToLoopback(record.LoopbackOffset)
		if record.ConfiguredAddress != nil {
			record.Address = *record.ConfiguredAddress
		}

		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "dns_record_added", username, map[string]any{"hostname": hostname, "address": record.ConfiguredAddress})

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(record)
	}))
}

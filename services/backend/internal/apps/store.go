package apps

import (
	"context"
	"strings"
)

// joinNames e splitNames guardam a lista de sites substituidos numa coluna
// de texto; nomes de site nao podem ter virgulas (ver nginxsites).
func joinNames(names []string) string { return strings.Join(names, ",") }

func splitNames(raw string) []string {
	var names []string
	for _, name := range strings.Split(raw, ",") {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// mergeNames junta duas listas sem repetir nomes, mantendo a ordem.
func mergeNames(a, b []string) []string {
	seen := map[string]bool{}
	var merged []string
	for _, name := range append(append([]string{}, a...), b...) {
		if !seen[name] {
			seen[name] = true
			merged = append(merged, name)
		}
	}
	return merged
}

func (s *Service) records(ctx context.Context) (map[string]record, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT app_id,container,domain,token_id,status,last_error,replaced_sites,updated_at FROM app_integrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]record{}
	for rows.Next() {
		var r record
		var replaced string
		if err := rows.Scan(&r.AppID, &r.Container, &r.Domain, &r.TokenID, &r.Status, &r.LastError, &replaced, &r.UpdatedAt); err != nil {
			return nil, err
		}
		r.ReplacedSites = splitNames(replaced)
		result[r.AppID] = r
	}
	return result, rows.Err()
}

func (s *Service) save(ctx context.Context, r record) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO app_integrations (app_id,container,domain,token_id,status,last_error,replaced_sites,updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,CURRENT_TIMESTAMP)
ON CONFLICT (app_id) DO UPDATE SET container=EXCLUDED.container, domain=EXCLUDED.domain, token_id=EXCLUDED.token_id,
 status=EXCLUDED.status, last_error=EXCLUDED.last_error, replaced_sites=EXCLUDED.replaced_sites, updated_at=CURRENT_TIMESTAMP`,
		r.AppID, r.Container, r.Domain, r.TokenID, r.Status, r.LastError, joinNames(r.ReplacedSites))
	return err
}

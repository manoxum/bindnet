package store

import (
	"context"
	"database/sql"
	"encoding/json"

	"bindnet/backend/internal/vpn/policies"
)

// ListDynamic devolve os perfis dinamicos por nome.
func ListDynamic(ctx context.Context, db *sql.DB) (map[string]policies.DynamicProfile, []policies.DynamicProfile, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, name, sources, providers FROM vpn_dynamic_profiles ORDER BY lower(name), id`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	byID, list := map[string]policies.DynamicProfile{}, []policies.DynamicProfile{}
	for rows.Next() {
		var d policies.DynamicProfile
		var sources, providers string
		if err := rows.Scan(&d.ID, &d.Name, &sources, &providers); err != nil {
			return nil, nil, err
		}
		if json.Unmarshal([]byte(sources), &d.Sources) != nil {
			d.Sources = []policies.Source{}
		}
		if json.Unmarshal([]byte(providers), &d.Providers) != nil || d.Providers == nil {
			d.Providers = []string{}
		}
		byID[d.ID] = d
		list = append(list, d)
	}
	return byID, list, rows.Err()
}

func SaveDynamic(ctx context.Context, db *sql.DB, d policies.DynamicProfile) error {
	sources, _ := json.Marshal(d.Sources)
	providers, _ := json.Marshal(d.Providers)
	_, err := db.ExecContext(ctx, `
		INSERT INTO vpn_dynamic_profiles (id, name, sources, providers, updated_at) VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP)
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, sources = EXCLUDED.sources,
			providers = EXCLUDED.providers, updated_at = CURRENT_TIMESTAMP`, d.ID, d.Name, string(sources), string(providers))
	return err
}

func DynamicExists(ctx context.Context, db *sql.DB, id string) (bool, error) {
	var n int
	err := db.QueryRowContext(ctx, `SELECT count(*) FROM vpn_dynamic_profiles WHERE id = $1`, id).Scan(&n)
	return n > 0, err
}

// DynamicInUse conta onde o perfil esta em uso (padrao do hotspot + dispositivos),
// para recusar apagar um perfil de que alguem depende.
func DynamicInUse(ctx context.Context, db *sql.DB, id string) (int, error) {
	n := 0
	settings, err := LoadSettings(ctx, db)
	if err != nil {
		return 0, err
	}
	if settings.DefaultPolicy.Mode == "dynamic" && settings.DefaultPolicy.DynamicID == id {
		n++
	}
	overrides, err := DeviceOverrides(ctx, db)
	if err != nil {
		return 0, err
	}
	for _, p := range overrides {
		if p.Mode == "dynamic" && p.DynamicID == id {
			n++
		}
	}
	return n, nil
}

func DeleteDynamic(ctx context.Context, db *sql.DB, id string) error {
	_, err := db.ExecContext(ctx, `DELETE FROM vpn_dynamic_profiles WHERE id = $1`, id)
	return err
}

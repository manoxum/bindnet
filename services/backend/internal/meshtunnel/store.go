package meshtunnel

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
)

func splitList(value string) []string {
	if value == "" {
		return nil
	}
	return strings.Split(value, ",")
}

// loadRemoteRoutes le as rotas da malha publicadas pelo dns-provider.
func loadRemoteRoutes(ctx context.Context, db *sql.DB) ([]remoteRoute, error) {
	rows, err := db.QueryContext(ctx, `SELECT domain, owner, next_hop, COALESCE(array_to_string(next_hops, ','), ''), source, state FROM discover_routes`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var routes []remoteRoute
	for rows.Next() {
		var route remoteRoute
		var hops string
		if err := rows.Scan(&route.Domain, &route.Owner, &route.NextHop, &hops, &route.Source, &route.State); err != nil {
			return nil, err
		}
		route.NextHops = splitList(hops)
		routes = append(routes, route)
	}
	return routes, rows.Err()
}

func listTunnels(ctx context.Context, db *sql.DB) ([]Tunnel, error) {
	rows, err := db.QueryContext(ctx, `SELECT domain, owner, COALESCE(array_to_string(hops, ','), '') FROM mesh_tunnels ORDER BY domain`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tunnels := []Tunnel{}
	for rows.Next() {
		var tunnel Tunnel
		var hops string
		if err := rows.Scan(&tunnel.Domain, &tunnel.Owner, &hops); err != nil {
			return nil, err
		}
		tunnel.Hops = splitList(hops)
		tunnels = append(tunnels, tunnel)
	}
	return tunnels, rows.Err()
}

func upsertTunnel(ctx context.Context, db *sql.DB, tunnel Tunnel) error {
	_, err := db.ExecContext(ctx, `INSERT INTO mesh_tunnels (domain, owner, hops, updated_at)
VALUES ($1, $2, string_to_array($3, ','), CURRENT_TIMESTAMP)
ON CONFLICT (domain) DO UPDATE SET owner = EXCLUDED.owner, hops = EXCLUDED.hops, updated_at = CURRENT_TIMESTAMP`,
		tunnel.Domain, tunnel.Owner, strings.Join(tunnel.Hops, ","))
	return err
}

func deleteTunnel(ctx context.Context, db *sql.DB, domain string) error {
	_, err := db.ExecContext(ctx, `DELETE FROM mesh_tunnels WHERE domain = $1`, domain)
	return err
}

func siteFileName(domain string) string { return siteFilePrefix + domain }

// siteContent devolve o site gravado (vazio se nao existir).
func siteContent(root, domain string) string {
	data, err := os.ReadFile(filepath.Join(root, "sites-available", siteFileName(domain)))
	if err != nil {
		return ""
	}
	return string(data)
}

// writeSite grava o site em sites-available e ativa-o em sites-enabled
// (link relativo, valido no backend e no container do nginx).
func writeSite(root, domain, content string) error {
	for _, dir := range []string{"sites-available", "sites-enabled"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
			return err
		}
	}
	name := siteFileName(domain)
	if err := os.WriteFile(filepath.Join(root, "sites-available", name), []byte(content), 0644); err != nil {
		return err
	}
	link := filepath.Join(root, "sites-enabled", name)
	if _, err := os.Lstat(link); err == nil {
		return nil
	}
	return os.Symlink("../sites-available/"+name, link)
}

func removeSite(root, domain string) error {
	name := siteFileName(domain)
	for _, path := range []string{filepath.Join(root, "sites-enabled", name), filepath.Join(root, "sites-available", name)} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

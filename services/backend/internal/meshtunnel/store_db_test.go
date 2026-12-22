package meshtunnel

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Corre contra um Postgres descartavel com as migracoes aplicadas:
// BINDNET_TEST_DATABASE_URL=postgres://... go test ./internal/meshtunnel/
func TestTunnelStoreRoundTrip(t *testing.T) {
	dsn := os.Getenv("BINDNET_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("BINDNET_TEST_DATABASE_URL nao definido")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `INSERT INTO discover_routes (domain, owner, next_hop, next_hops, distance, source, state)
VALUES ('ahmed.bnet.com', 'Ahmed', '10.234.2.140', '{10.234.2.140,192.168.15.1}', 1, '10.234.2.140:8531', 'ok')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE discover_routes SET owner_gateway = 'https://ahmed.example.org'`); err != nil {
		t.Fatal(err)
	}
	routes, err := loadRemoteRoutes(ctx, db)
	if err != nil || len(routes) != 1 || strings.Join(routes[0].NextHops, ",") != "10.234.2.140,192.168.15.1" || routes[0].Gateway != "https://ahmed.example.org" {
		t.Fatalf("loadRemoteRoutes = %+v, %v", routes, err)
	}
	tunnel := Tunnel{Domain: "ahmed.bnet.com", Owner: "Ahmed", Hops: []string{"10.234.2.140", "192.168.15.1"}}
	if err := upsertTunnel(ctx, db, tunnel); err != nil {
		t.Fatal(err)
	}
	// So pelo gateway: sem canais IP (hops vazio nao pode violar NOT NULL).
	tunnel.Hops = nil
	tunnel.Gateway = "https://ahmed.example.org"
	if err := upsertTunnel(ctx, db, tunnel); err != nil {
		t.Fatal(err)
	}
	got, err := listTunnels(ctx, db)
	if err != nil || len(got) != 1 || len(got[0].Hops) != 0 || got[0].Gateway != "https://ahmed.example.org" {
		t.Fatalf("listTunnels = %+v, %v", got, err)
	}
	if err := deleteTunnel(ctx, db, "ahmed.bnet.com"); err != nil {
		t.Fatal(err)
	}

	if gateway, err := loadGateway(ctx, db); err != nil || gateway.PublicURL != "" || gateway.LocalDomain != GatewayDomain {
		t.Fatalf("loadGateway sem linha = %+v, %v", gateway, err)
	}
	for _, url := range []string{"https://a.example.org", "https://b.example.org"} {
		if err := saveGateway(ctx, db, "conta", 7, url); err != nil {
			t.Fatal(err)
		}
	}
	if gateway, err := loadGateway(ctx, db); err != nil || gateway.PublicURL != "https://b.example.org" || gateway.ResourceID != 7 {
		t.Fatalf("loadGateway = %+v, %v", gateway, err)
	}
	if err := clearGateway(ctx, db); err != nil {
		t.Fatal(err)
	}
}

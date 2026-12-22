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
	routes, err := loadRemoteRoutes(ctx, db)
	if err != nil || len(routes) != 1 || strings.Join(routes[0].NextHops, ",") != "10.234.2.140,192.168.15.1" {
		t.Fatalf("loadRemoteRoutes = %+v, %v", routes, err)
	}
	tunnel := Tunnel{Domain: "ahmed.bnet.com", Owner: "Ahmed", Hops: []string{"10.234.2.140", "192.168.15.1"}}
	if err := upsertTunnel(ctx, db, tunnel); err != nil {
		t.Fatal(err)
	}
	tunnel.Hops = []string{"10.234.2.140"}
	if err := upsertTunnel(ctx, db, tunnel); err != nil {
		t.Fatal(err)
	}
	got, err := listTunnels(ctx, db)
	if err != nil || len(got) != 1 || strings.Join(got[0].Hops, ",") != "10.234.2.140" {
		t.Fatalf("listTunnels = %+v, %v", got, err)
	}
	if err := deleteTunnel(ctx, db, "ahmed.bnet.com"); err != nil {
		t.Fatal(err)
	}
}

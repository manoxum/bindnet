package store

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"

	"bindnet/dns-provider/internal/core"
)

// Corre contra um Postgres descartavel com as migracoes aplicadas
// (BINDNET_TEST_DATABASE_URL); sem a variavel e saltado.
func TestRoutesKeepAllNextHops(t *testing.T) {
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
	routes := []core.Route{
		{Domain: "ahmed.bnet.com", Owner: "Ahmed", NextHop: "10.234.2.140", NextHops: []string{"10.234.2.140", "192.168.15.1"}, OwnerGateway: "https://ahmed.example.org", Distance: 1, Source: "a", State: core.StateOK, LastSeen: time.Now()},
		{Domain: "xcosta.bnet.com", Owner: "Daniel", Source: "self", State: core.StateOK, LastSeen: time.Now()},
	}
	if err := PersistRoutes(ctx, db, routes); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadAllRoutes(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(loaded["ahmed.bnet.com"].NextHops, ","); got != "10.234.2.140,192.168.15.1" {
		t.Fatalf("NextHops = %q", got)
	}
	if got := loaded["ahmed.bnet.com"].OwnerGateway; got != "https://ahmed.example.org" {
		t.Fatalf("OwnerGateway = %q", got)
	}
	if gateway, err := LoadGateway(ctx, db); err != nil || gateway != "" {
		t.Fatalf("LoadGateway sem linha = %q, %v", gateway, err)
	}
	if len(loaded["xcosta.bnet.com"].NextHops) != 0 {
		t.Fatalf("rota propria nao tem canais: %+v", loaded["xcosta.bnet.com"])
	}
	if tunnels, err := LoadTunnelDomains(ctx, db); err != nil || len(tunnels) != 0 {
		t.Fatalf("LoadTunnelDomains = %v, %v", tunnels, err)
	}
}

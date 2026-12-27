package mesh

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// BINDNET_TEST_DATABASE_URL com as migracoes aplicadas; sem ela e saltado.
func TestLoadPairingsOnlyLiveActive(t *testing.T) {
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
	if _, err := db.ExecContext(ctx, `DELETE FROM mesh_pairings;
INSERT INTO mesh_pairings (id, state, peer_fingerprint, channels, peer_gateway, shared_key, offer_enabled, offer_services, peer_offer_enabled, peer_offer_services, expires_at, peer_expires_at) VALUES
 ('11111111-1111-4111-8111-111111111111', 'active', 'fp-a', '{10.0.0.2:8531}', 'https://a.example.org', 'k1', true, '{flowcore.x.bnet.com}', true, '{app.a.bnet.com}', now() + interval '2 hours', now() + interval '1 hour'),
 ('22222222-2222-4222-8222-222222222222', 'active', 'fp-b', '{10.0.0.3:8531}', '', 'k2', false, '{}', true, '{}', now() - interval '1 minute', NULL),
 ('33333333-3333-4333-8333-333333333333', 'revoked_local', 'fp-c', '{10.0.0.4:8531}', '', 'k3', true, '{}', true, '{}', NULL, NULL)`); err != nil {
		t.Fatal(err)
	}
	pairings, err := LoadPairings(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if len(pairings) != 1 {
		t.Fatalf("esperava so o emparelhamento ativo e valido, veio %+v", pairings)
	}
	p := pairings[0]
	if strings.Join(p.Channels, ",") != "10.0.0.2:8531,https://a.example.org" || p.ExpiresAt == nil || strings.Join(p.PeerOfferServices, ",") != "app.a.bnet.com" {
		t.Fatalf("emparelhamento lido = %+v", p)
	}
	_, _ = db.ExecContext(ctx, `DELETE FROM mesh_pairings`)
}

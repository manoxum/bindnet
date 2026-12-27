package remotecontrol

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"bindnet/backend/internal/pairing"
)

const pairID = "11111111-2222-4333-8444-555555555555"

// fakePeers liga dois Service um ao outro sem rede; offline simula o outro no
// desligado.
type fakePeers struct {
	db      *sql.DB
	state   string
	other   *Service
	offline atomic.Bool
}

func (f *fakePeers) pairing() pairing.Pairing {
	return pairing.Pairing{ID: pairID, State: f.state, PeerName: "outro", SharedKey: strings.Repeat("ab", 32), Role: pairing.RoleIssuer}
}

func (f *fakePeers) List(context.Context) ([]pairing.Public, error) {
	return []pairing.Public{f.pairing().Public(time.Now())}, nil
}

func (f *fakePeers) CallPeer(ctx context.Context, p pairing.Pairing, _, suffix string, body, out any) error {
	if f.offline.Load() {
		return context.DeadlineExceeded
	}
	raw, _ := json.Marshal(body)
	var m message
	_ = json.Unmarshal(raw, &m)
	target := f.other
	if strings.HasSuffix(suffix, "/display") {
		target = target.Displays()
	}
	given, err := target.receive(ctx, p, m)
	if answer, ok := out.(*accepted); ok && err == nil {
		*answer = given
	}
	return err
}

func (f *fakePeers) Notify(string, string, bool) {}

func open(t *testing.T, variable string) *sql.DB {
	dsn := os.Getenv(variable)
	if dsn == "" {
		t.Skip(variable + " nao definido")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`DELETE FROM mesh_pairings`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO mesh_pairings (id, role, state, peer_fingerprint, peer_name) VALUES ($1::uuid, 'issuer', 'active', 'cccccccccccccccc', 'outro')`, pairID); err != nil {
		t.Fatal(err)
	}
	return db
}

func pair(t *testing.T) (a, b *Service, pa, pb *fakePeers) {
	pa = &fakePeers{db: open(t, "BINDNET_TEST_DATABASE_URL_A"), state: pairing.StateActive}
	pb = &fakePeers{db: open(t, "BINDNET_TEST_DATABASE_URL_B"), state: pairing.StateActive}
	a, b = NewService(pa.db, pa), NewService(pb.db, pb)
	if _, err := pa.db.Exec(`DELETE FROM mesh_access_password`); err != nil {
		t.Fatal(err)
	}
	if _, err := pb.db.Exec(`DELETE FROM mesh_access_password`); err != nil {
		t.Fatal(err)
	}
	pa.other, pb.other = b, a
	return a, b, pa, pb
}

func node(t *testing.T, s *Service) Node {
	t.Helper()
	nodes, err := s.Nodes(context.Background())
	if err != nil || len(nodes) != 1 {
		t.Fatalf("%v %v", nodes, err)
	}
	return nodes[0]
}

func TestAgreementLifecycle(t *testing.T) {
	ctx := context.Background()
	a, b, pa, pb := pair(t)
	if _, err := a.Request(ctx, pairID, Terms{Mode: ModeSend, Minutes: 60, Screen: true}); err != nil {
		t.Fatal(err)
	}
	if got := node(t, b); got.State != StatePendingIn || got.Mode != ModeReceive || !got.Screen {
		t.Fatalf("pedido recebido: %+v", got)
	}
	if _, err := b.Accept(ctx, pairID, Terms{Mode: ModeReceive, Minutes: 600}); err == nil {
		t.Fatal("aceitou mais tempo do que o pedido")
	}
	if _, err := b.Accept(ctx, pairID, Terms{Mode: ModeReceive, Minutes: 30}); err != nil {
		t.Fatal(err)
	}
	mine, theirs := node(t, a), node(t, b)
	if mine.State != StateActive || mine.Mode != ModeSend || mine.Screen || !mine.Enabled || theirs.State != StateActive || theirs.Enabled {
		t.Fatalf("ativo: %+v / %+v", mine, theirs)
	}
	agentA, _ := a.AgentNodes(ctx)
	agentB, _ := b.AgentNodes(ctx)
	if len(agentA) != 1 || len(agentB) != 1 || agentA[0].Key != agentB[0].Key {
		t.Fatal("os dois agentes têm de ter a mesma chave")
	}
	// Quem controla desliga e volta a ligar sem o outro intervir.
	for _, on := range []bool{false, true} {
		if got, err := a.SetLayout(ctx, pairID, Layout{Enabled: on, Side: "top"}); err != nil || got.Enabled != on {
			t.Fatal(got, err)
		}
	}
	if _, err := b.SetLayout(ctx, pairID, Layout{Enabled: true}); err == nil {
		t.Fatal("quem só recebe não pode ligar")
	}
	// Encerrar com o outro desligado: vale aqui já, e o aviso repete-se.
	pb.offline.Store(true)
	if got, err := b.End(ctx, pairID); err != nil || got.State != StateEnded {
		t.Fatal(got, err)
	}
	time.Sleep(200 * time.Millisecond)
	if node(t, a).State != StateActive {
		t.Fatal("o aviso não devia ter chegado")
	}
	pb.offline.Store(false)
	b.settle(ctx)
	if node(t, a).State != StateEnded {
		t.Fatal("o aviso de fim não foi repetido")
	}
	if nodes, _ := a.AgentNodes(ctx); len(nodes) != 0 {
		t.Fatal("o agente não pode manter um acordo terminado")
	}
	// Planeado enquanto o emparelhamento espera; segue quando é aceite.
	pa.state = pairing.StatePendingOut
	if got, err := a.Request(ctx, pairID, Terms{Mode: ModeBoth}); err != nil || got.State != StatePlanned {
		t.Fatal(got, err)
	}
	pa.state = pairing.StateActive
	a.settle(ctx)
	if node(t, a).State != StatePendingOut || node(t, b).State != StatePendingIn {
		t.Fatal("o pedido planeado não seguiu")
	}
	if _, err := b.End(ctx, pairID); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if node(t, a).State != StateDeclined || node(t, b).State != StateDeclined {
		t.Fatal(node(t, a).State, node(t, b).State)
	}
}

// Ligar no painel tem de acordar o agente sem esperar pelo próximo ciclo.
func TestAgentWakes(t *testing.T) {
	ctx := context.Background()
	a, b, _, _ := pair(t)
	_, _ = a.Request(ctx, pairID, Terms{Mode: ModeSend})
	_, _ = b.Accept(ctx, pairID, Terms{Mode: ModeReceive})
	nodes, _ := a.AgentNodes(ctx)
	go func() {
		time.Sleep(100 * time.Millisecond)
		_, _ = a.SetLayout(ctx, pairID, Layout{Enabled: false, Side: "left"})
	}()
	start := time.Now()
	if _, err := a.WaitAgentNodes(ctx, tagOf(nodes, nil)); err != nil || time.Since(start) > time.Second {
		t.Fatal(err, time.Since(start))
	}
}

func TestPasswordGivesControlWithoutAsking(t *testing.T) {
	a, b, _, _ := pair(t)
	ctx := context.Background()
	terms := Terms{Mode: ModeSend, Minutes: 60, Screen: true}
	if _, err := a.Request(ctx, pairID, terms, "senha-certa-1"); err == nil {
		t.Fatal("sem senha definida do outro lado nao devia entrar")
	}
	if _, err := b.SetPassword(ctx, pairID, "curta", false); err == nil {
		t.Fatal("senha curta aceite")
	}
	if _, err := b.SetPassword(ctx, pairID, "senha-certa-1", false); err != nil {
		t.Fatal(err)
	}
	if !node(t, b).Password {
		t.Fatal("o painel devia saber que ha senha")
	}
	if _, err := a.Request(ctx, pairID, terms, "senha-errada"); err == nil || node(t, b).State != StateNone {
		t.Fatalf("senha errada: %v %s", err, node(t, b).State)
	}
	if _, err := a.Request(ctx, pairID, terms, "senha-certa-1"); err != nil {
		t.Fatal(err)
	}
	mine, theirs := node(t, a), node(t, b)
	if mine.State != StateActive || theirs.State != StateActive || theirs.Mode != ModeReceive {
		t.Fatalf("%+v %+v", mine, theirs)
	}
	if mine.Screen || theirs.Screen || !mine.Enabled {
		t.Fatalf("o ecra nao foi dado com esta senha: %+v", mine)
	}

	// Um pedido com senha ja usado nao reabre o que foi encerrado.
	used := message{Action: "request", GrantID: theirs.Grant.ID, Terms: terms,
		Proof: proofOf(accessKey("senha-certa-1", pairID), theirs.Grant.ID)}
	if _, err := b.End(ctx, pairID); err != nil {
		t.Fatal(err)
	}
	p := pairing.Pairing{ID: pairID, State: pairing.StateActive, PeerName: "outro"}
	if _, err := b.receive(ctx, p, used); err == nil || node(t, b).State == StateActive {
		t.Fatal("o pedido repetido reabriu o controle")
	}

	// Depois de muitos erros nem a senha certa passa, por um tempo.
	for range maxFailures {
		_, _ = a.Request(ctx, pairID, terms, "senha-errada")
	}
	if _, err := a.Request(ctx, pairID, terms, "senha-certa-1"); err == nil {
		t.Fatal("devia estar bloqueada")
	}
}

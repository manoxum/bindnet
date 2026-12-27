package remotecontrol

import (
	"context"
	"testing"
)

// O ecra externo vale sozinho: o agente recebe o no sem direito a controlar.
func TestExternalDisplayAlone(t *testing.T) {
	ctx := context.Background()
	a, b, _, _ := pair(t)
	if _, err := a.Displays().Request(ctx, pairID, Terms{Mode: ModeSend, Minutes: 60}); err != nil {
		t.Fatal(err)
	}
	if got := node(t, b.Displays()); got.State != StatePendingIn || got.Mode != ModeReceive {
		t.Fatalf("pedido recebido: %+v", got)
	}
	if _, err := b.Displays().Accept(ctx, pairID, Terms{Mode: ModeReceive, Minutes: 30}); err != nil {
		t.Fatal(err)
	}
	mine, _ := a.AgentNodes(ctx)
	theirs, _ := b.AgentNodes(ctx)
	if len(mine) != 1 || len(theirs) != 1 || mine[0].Display != ModeSend || theirs[0].Display != ModeReceive {
		t.Fatalf("%+v %+v", mine, theirs)
	}
	if mine[0].Mode != "" || theirs[0].Mode != "" || mine[0].Enabled || mine[0].Key != theirs[0].Key {
		t.Fatalf("ecrã externo não dá controle: %+v %+v", mine[0], theirs[0])
	}
	if node(t, a).State != StateNone {
		t.Fatal("o controle não devia ter mudado")
	}
	// Cada sessao acaba sozinha.
	if _, err := a.Request(ctx, pairID, Terms{Mode: ModeSend}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Accept(ctx, pairID, Terms{Mode: ModeReceive}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Displays().End(ctx, pairID); err != nil {
		t.Fatal(err)
	}
	left, _ := a.AgentNodes(ctx)
	if len(left) != 1 || left[0].Mode != ModeSend || left[0].Display != "" {
		t.Fatalf("o controle tinha de ficar: %+v", left)
	}
}

func TestCentralPassword(t *testing.T) {
	ctx := context.Background()
	a, b, _, _ := pair(t)
	saved, err := b.SavePassword(ctx, "", PasswordInput{Name: "equipa", Password: "senha-central-1", Nodes: []string{pairID}})
	if err != nil || len(saved.Nodes) != 1 {
		t.Fatal(saved, err)
	}
	if got := node(t, b); !got.Password || got.PasswordID != saved.ID {
		t.Fatalf("%+v", got)
	}
	// Alterar sem escrever a senha mantem-na.
	if _, err := b.SavePassword(ctx, saved.ID, PasswordInput{Name: "equipa 2", Screen: true, Nodes: []string{pairID}}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Request(ctx, pairID, Terms{Mode: ModeSend, Screen: true}, "senha-central-1"); err != nil {
		t.Fatal(err)
	}
	if got := node(t, a); got.State != StateActive || !got.Screen {
		t.Fatalf("%+v", got)
	}
	all, err := b.ListPasswords(ctx)
	if err != nil || len(all) != 1 || all[0].Name != "equipa 2" {
		t.Fatal(all, err)
	}
	if err := b.DeletePassword(ctx, saved.ID); err != nil {
		t.Fatal(err)
	}
	if node(t, b).Password {
		t.Fatal("apagar a senha tem de a tirar dos nós")
	}
}

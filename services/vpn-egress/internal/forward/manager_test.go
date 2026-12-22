package forward

import (
	"bindnet/vpn-egress/internal/selection"
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeLease struct {
	slot     int
	alive    bool
	released bool
}

func (l *fakeLease) Slot() int   { return l.slot }
func (l *fakeLease) Alive() bool { return l.alive }
func (l *fakeLease) Release()    { l.released = true }
func (l *fakeLease) Status() map[string]any {
	return map[string]any{"ready": true, "exitIP": "203.0.113.9", "currentCountry": "JP", "generation": uint64(3)}
}

func newTest(slots map[string]*fakeLease) (*Manager, *[]string) {
	var commands []string
	run := func(_ context.Context, name string, args ...string) error {
		commands = append(commands, name+" "+strings.Join(args, " "))
		return nil
	}
	source := SourceFunc(func(_ context.Context, p selection.Policy) (Lease, error) {
		if l := slots[p.Key()]; l != nil {
			return l, nil
		}
		return nil, errors.New("cheio")
	})
	return newManager(source, run), &commands
}

func TestApplyInstallsProhibitBeforeLookup(t *testing.T) {
	m, cmds := newTest(map[string]*fakeLease{"automatic:::": {slot: 2, alive: true}})
	res, err := m.Apply(context.Background(), []Client{{IP: "10.91.2.5", Policy: selection.Policy{Mode: "automatic"}}})
	if err != nil || len(res) != 1 || res[0].Slot != 2 || !res[0].Ready || res[0].Country != "JP" {
		t.Fatalf("resultado inesperado: %+v %v", res, err)
	}
	if len(*cmds) != 2 || !strings.Contains((*cmds)[0], "prohibit") || !strings.Contains((*cmds)[1], "lookup 22343") {
		t.Fatalf("ordem das regras: %v", *cmds)
	}
}

func TestApplyWithoutCapacityKeepsOnlyProhibit(t *testing.T) {
	m, cmds := newTest(nil)
	res, _ := m.Apply(context.Background(), []Client{{IP: "10.91.2.5", Policy: selection.Policy{Mode: "automatic"}}})
	if res[0].Slot != -1 || res[0].Error == "" || len(*cmds) != 1 || !strings.Contains((*cmds)[0], "prohibit") {
		t.Fatalf("sem lugar devia bloquear: %+v %v", res, *cmds)
	}
}

func TestApplyRemovesStaleClientsAndReleasesLeases(t *testing.T) {
	lease := &fakeLease{slot: 0, alive: true}
	m, cmds := newTest(map[string]*fakeLease{"automatic:::": lease})
	policy := selection.Policy{Mode: "automatic"}
	_, _ = m.Apply(context.Background(), []Client{{IP: "10.91.2.5", Policy: policy}})
	*cmds = nil
	if _, err := m.Apply(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if !lease.released || len(*cmds) != 2 || !strings.Contains((*cmds)[0], "rule del") {
		t.Fatalf("limpeza: released=%v %v", lease.released, *cmds)
	}
}

func TestApplyMovesClientBetweenSlotsWithoutDroppingProhibit(t *testing.T) {
	m, cmds := newTest(map[string]*fakeLease{"automatic:::": {slot: 0, alive: true}, "countries::: JP": {slot: 1, alive: true}})
	_ = cmds
	m.source = SourceFunc(func(_ context.Context, p selection.Policy) (Lease, error) {
		return &fakeLease{slot: map[string]int{"automatic": 0, "countries": 1}[p.Mode], alive: true}, nil
	})
	_, _ = m.Apply(context.Background(), []Client{{IP: "10.91.2.5", Policy: selection.Policy{Mode: "automatic"}}})
	*cmds = nil
	_, _ = m.Apply(context.Background(), []Client{{IP: "10.91.2.5", Policy: selection.Policy{Mode: "countries", Countries: []string{"jp"}}}})
	if len(*cmds) != 2 || !strings.Contains((*cmds)[0], "lookup 22342") || !strings.Contains((*cmds)[1], "rule del") {
		t.Fatalf("troca de slot: %v", *cmds)
	}
	for _, c := range *cmds {
		if strings.Contains(c, "prohibit") {
			t.Fatalf("o prohibit nao pode ser mexido: %v", *cmds)
		}
	}
}

func TestApplyRejectsBadInput(t *testing.T) {
	m, _ := newTest(nil)
	for _, ip := range []string{"8.8.8.8", "127.0.0.1", "::1", "abc", "10.0.0.1; reboot"} {
		if _, err := m.Apply(context.Background(), []Client{{IP: ip}}); err == nil {
			t.Fatalf("IP %q devia ser recusado", ip)
		}
	}
	dup := []Client{{IP: "10.91.2.5"}, {IP: "10.91.2.5"}}
	if _, err := m.Apply(context.Background(), dup); err == nil {
		t.Fatal("IP repetido devia falhar")
	}
}

func TestApplyInvalidPolicyOnlyAffectsThatClient(t *testing.T) {
	m, _ := newTest(map[string]*fakeLease{"automatic:::": {slot: 3, alive: true}})
	res, err := m.Apply(context.Background(), []Client{
		{IP: "10.91.2.5", Policy: selection.Policy{Mode: "profile", ProfileID: "../x"}},
		{IP: "10.91.2.6", Policy: selection.Policy{Mode: "automatic"}},
	})
	if err != nil || len(res) != 2 {
		t.Fatalf("um cliente invalido nao pode falhar o lote: %v %+v", err, res)
	}
	if res[0].Slot != -1 || res[0].Error == "" || res[1].Slot != 3 {
		t.Fatalf("resultados: %+v", res)
	}
}

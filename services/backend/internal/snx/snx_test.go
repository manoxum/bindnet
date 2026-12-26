package snx

import (
	"context"
	"errors"
	"io"
	"reflect"
	"testing"
	"time"
)

type fake struct {
	status string
	calls  []map[string]any
	fail   error
}

func (f *fake) Raw(context.Context, string, string, io.Reader) (int, string, []byte, error) {
	return 200, "application/json", []byte(f.status), nil
}

func (f *fake) Call(_ context.Context, _, _ string, body, _ any) error {
	f.calls = append(f.calls, body.(map[string]any))
	return f.fail
}

func TestOnlyChosenDevicesAndOnlyWhileConnected(t *testing.T) {
	f := &fake{status: `{"state":"connected","networks":["10.20.0.0/16"]}`}
	access := Access{MACs: []string{"aa:aa:aa:aa:aa:aa"}}
	s := NewSteerer(func(context.Context) (Access, error) { return access, nil }, f, f, "10.91.0.31")
	ctx := context.Background()
	s.Live("ap0", []Client{{"aa:aa:aa:aa:aa:aa", "10.91.2.5"}, {"bb:bb:bb:bb:bb:bb", "10.91.2.6"}})
	s.Reconcile(ctx)
	if got := f.calls[0]["clients"]; !reflect.DeepEqual(got, []string{"10.91.2.5"}) {
		t.Fatalf("clientes: %v", got)
	}

	// Caiu a ligacao: tira o encaminhamento uma vez e nao insiste.
	f.status = `{"state":"waiting","networks":["10.20.0.0/16"]}`
	s.Reconcile(ctx)
	s.Reconcile(ctx)
	if len(f.calls) != 2 || len(f.calls[1]["networks"].([]string)) != 0 {
		t.Fatalf("chamadas: %v", f.calls)
	}

	// Este computador nao depende do hotspot, e quem se calou deixa de contar.
	f.status, access.Host = `{"state":"connected","networks":["10.20.0.0/16"]}`, true
	s.seen = time.Now().Add(-time.Minute)
	s.Reconcile(ctx)
	if got := f.calls[2]; got["host"] != true || len(got["clients"].([]string)) != 0 {
		t.Fatalf("pedido: %v", got)
	}

	// Se o worker falhar ao desfazer, volta a tentar.
	f.status, f.fail = `{"state":"off"}`, errors.New("parado")
	s.Reconcile(ctx)
	s.Reconcile(ctx)
	if len(f.calls) != 5 {
		t.Fatalf("devia insistir: %d", len(f.calls))
	}
	if _, problem := s.Result(); problem == "" {
		t.Fatal("o problema devia ser mostrado")
	}
}

func TestNormalizeAccess(t *testing.T) {
	got, ok := normalize(Access{MACs: []string{"AA-BB-CC-DD-EE-FF", "aa:bb:cc:dd:ee:ff"}})
	if !ok || !reflect.DeepEqual(got.MACs, []string{"aa:bb:cc:dd:ee:ff"}) {
		t.Fatalf("%v %v", got, ok)
	}
	if _, ok := normalize(Access{MACs: []string{"x; DROP"}}); ok {
		t.Fatal("devia recusar")
	}
}

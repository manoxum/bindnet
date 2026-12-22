package store

import (
	"context"
	"testing"
	"time"

	"github.com/ostafen/clover"
)

func TestCreditTraceRoundTrip(t *testing.T) {
	db, err := clover.Open("", clover.InMemoryMode(true))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	trace, err := OpenCreditTrace(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for i, mac := range []string{"aa", "aa", "bb"} {
		if err := trace.RecordDebit(ctx, mac, -int64(i+1), int64(100-i)); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Millisecond)
	}
	list, err := trace.ListDebits(ctx, "aa", nil, nil, 0)
	if err != nil || len(list) != 2 {
		t.Fatalf("lista = %v, %v", list, err)
	}
	if list[0].AmountBytes != -2 || list[0].BalanceAfterBytes != 99 {
		t.Fatalf("mais recente primeiro: %+v", list[0])
	}
	if limited, _ := trace.ListDebits(ctx, "aa", nil, nil, 1); len(limited) != 1 {
		t.Fatalf("limit nao aplicado: %v", limited)
	}
	future := time.Now().Add(time.Hour)
	if none, _ := trace.ListDebits(ctx, "aa", &future, nil, 0); len(none) != 0 {
		t.Fatalf("since no futuro devia vir vazio: %v", none)
	}
}

package reconcile

import (
	"testing"
)

func TestDiffServices(t *testing.T) {
	added, removed := diffServices([]string{"a.x", "b.x"}, []string{"b.x", "c.x"})
	if len(added) != 1 || added[0] != "c.x" || len(removed) != 1 || removed[0] != "a.x" {
		t.Fatalf("diff = %v / %v", added, removed)
	}
}

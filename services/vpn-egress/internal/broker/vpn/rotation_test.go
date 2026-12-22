package vpn

import (
	"bindnet/vpn-egress/internal/selection"
	"net/http"
	"strings"
	"testing"
)

type rotatingGate struct {
	gate
	policy     selection.Policy
	generation uint64
}

func (g *rotatingGate) RotateGeneration(p selection.Policy, generation uint64, reason string) bool {
	g.policy = p
	if generation != g.generation {
		return false
	}
	g.rotations++
	return true
}

func TestRotationIsBoundToSelectedPolicyAndObservedGeneration(t *testing.T) {
	g := &rotatingGate{generation: 7}
	h := New(g, nil)
	for _, row := range []struct {
		generation uint64
		want       string
	}{{6, `"rotated":false`}, {7, `"rotated":true`}} {
		w := call(h, "POST", "/vpn/rotate", map[string]any{"policy": selection.Policy{Mode: "countries", Countries: []string{"JP"}}, "extensionKey": "source", "generation": row.generation, "reason": "origin blocked this VPN exit"})
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), row.want) {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	if g.rotations != 1 || g.policy.Countries[0] != "JP" {
		t.Fatal(g.rotations, g.policy)
	}
	w := call(h, "POST", "/vpn/rotate", map[string]any{"policy": selection.Policy{Mode: "automatic"}, "extensionKey": "source", "generation": 7, "reason": "arbitrary command"})
	if w.Code != 422 || g.rotations != 1 {
		t.Fatal("invalid rotation accepted", w.Code)
	}
}

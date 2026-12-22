package blocklist

import "testing"

func TestGlobalFilterAppliesToClientsWithoutPlan(t *testing.T) {
	s := NewStore()
	s.snap.Store(&snapshot{
		categories: map[string]map[string]struct{}{"ads": {"ads.example": {}}},
		plans: map[string]*plan{"p1": {
			allowDomains: map[string]struct{}{"ads.example": {}},
			blockDomains: map[string]struct{}{},
		}},
		planByIP: map[string]string{"10.0.0.2": "p1"},
		global: &plan{
			blockCategories: []string{"ads"},
			blockDomains:    map[string]struct{}{"tracker.test": {}},
			allowDomains:    map[string]struct{}{"ok.tracker.test": {}},
		},
	})
	cases := []struct {
		ip, name string
		want     bool
	}{
		{"192.168.1.5", "x.ads.example", true},    // categoria global
		{"192.168.1.5", "a.tracker.test", true},   // dominio global
		{"192.168.1.5", "ok.tracker.test", false}, // permitido global vence
		{"192.168.1.5", "example.org", false},     // nada bloqueia
		{"10.0.0.2", "x.ads.example", false},      // allow do plano vence global
	}
	for _, c := range cases {
		if got := s.Blocked(c.ip, c.name); got != c.want {
			t.Errorf("Blocked(%s, %s) = %v, quer %v", c.ip, c.name, got, c.want)
		}
	}
}

func TestNoGlobalFilterKeepsOldBehaviour(t *testing.T) {
	s := NewStore()
	s.snap.Store(&snapshot{plans: map[string]*plan{}, planByIP: map[string]string{}})
	if s.Blocked("192.168.1.5", "ads.example") {
		t.Fatal("sem filtro global e sem plano nada deve ser bloqueado")
	}
}

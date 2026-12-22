package capture

import "testing"

func TestStartValidation(t *testing.T) {
	m := NewManager()
	if _, err := m.Start("lo", "nao-ip", "", 10); err == nil {
		t.Error("esperava erro de IP")
	}
	if _, err := m.Start("lo", "", "", maxSeconds+1); err == nil {
		t.Error("esperava erro de duracao")
	}
	if _, err := m.Start("interface-que-nao-existe0", "", "", 10); err == nil {
		t.Error("esperava erro de interface")
	}
}

func TestPruneKeepsLimit(t *testing.T) {
	m := NewManager()
	for i := 0; i < maxKeptFiles; i++ {
		id := newID()
		m.captures[id] = &Capture{ID: id, Status: statusDone}
	}
	m.pruneLocked()
	if len(m.captures) != maxKeptFiles-1 {
		t.Fatalf("esperava %d capturas, ha %d", maxKeptFiles-1, len(m.captures))
	}
}

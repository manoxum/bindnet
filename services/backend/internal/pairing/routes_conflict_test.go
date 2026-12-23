package pairing

import (
	"net/http"
	"testing"
)

// As rotas publicas do par (status, changed, ...) nao podem entrar em conflito
// no ServeMux (um padrao sobreposto faz o backend entrar em panico no arranque).
func TestRegisterRoutesHasNoConflicts(t *testing.T) {
	RegisterRoutes(http.NewServeMux(), nil, &Service{}, nil)
}

func TestDiffServices(t *testing.T) {
	added, removed := diffServices([]string{"a.x", "b.x"}, []string{"b.x", "c.x"})
	if len(added) != 1 || added[0] != "c.x" || len(removed) != 1 || removed[0] != "a.x" {
		t.Fatalf("diff = %v / %v", added, removed)
	}
}

package pairing

import (
	"net/http"
	"testing"
)

// As rotas publicas do par (status, changed, ...) nao podem entrar em conflito
// no ServeMux (um padrao sobreposto faz o backend entrar em panico no arranque).
func TestRegisterRoutesHasNoConflicts(t *testing.T) {
	RegisterRoutes(http.NewServeMux(), nil, NewService(nil, "", nil), nil)
}

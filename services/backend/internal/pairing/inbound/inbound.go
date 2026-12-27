package inbound

import (
	"io"
	"net/http"

	"bindnet/backend/internal/pairing/node"
	"bindnet/backend/internal/pairing/reconcile"
)

// Endpoints publicos chamados pelo outro Bindnet (sem sessao do painel):
// o pedido so cria um registo pendente; o resto exige o id do pedido (que
// so os dois nos conhecem) e, depois de ativo, a assinatura HMAC.

const maxPendingIn = 20

// Inbound recebe o que o outro Bindnet envia.
type Inbound struct {
	*node.Node
	Sync *reconcile.Reconciler
}

func readBody(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	return io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
}

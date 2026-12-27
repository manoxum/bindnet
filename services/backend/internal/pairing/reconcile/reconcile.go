package reconcile

import (
	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/node"
)

// Reconciler confirma o estado dos emparelhamentos do outro lado e
// reencontra os que mudaram de endereco.
type Reconciler struct {
	*node.Node
	locate model.Locator
}

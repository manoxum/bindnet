package mobile

import (
	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/node"
)

// Phones trata o que e proprio dos celulares emparelhados com este computador.
type Phones struct {
	*node.Node
	// locate procura celulares a espera de emparelhar.
	locate   model.Locator
	signLeaf LeafSigner
}

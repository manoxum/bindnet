package access

import (
	"bindnet/backend/internal/pairing/node"
)

// Gate decide os pedidos que o nginx pergunta (auth_request).
type Gate struct{ *node.Node }

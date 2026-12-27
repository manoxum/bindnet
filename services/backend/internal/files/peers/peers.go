package peers

import (
	"sync"

	"bindnet/backend/internal/files/peers/channel"
	"bindnet/backend/internal/files/peers/mesh"
	"bindnet/backend/internal/files/storage"
	"bindnet/backend/internal/pairing"
)

// Peers troca ficheiros com os Bindnets emparelhados. Os pedidos entre nos
// levam o id do emparelhamento e uma assinatura HMAC (chave partilhada) e so
// valem com o emparelhamento ativo e dentro da validade. Caminho canonico:
// /api/mesh/pairing/{id}/files/... (o gateway reescreve /_bindnet/pairing/).
type Peers struct {
	*mesh.Directory
	busy sync.Map // um envio de cada vez por emparelhamento
}

func NewPeers(svc *storage.Service, p *pairing.Service) *Peers {
	return &Peers{Directory: mesh.NewDirectory(channel.New(svc, p))}
}

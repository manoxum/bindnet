package meshssh

import (
	"errors"
	"net"
	"sync"
	"time"

	"bindnet/backend/internal/pairing/node"
)

// Fluxo do SSH pela malha:
//
//	no B (cliente)                         no A (dono do SSH)
//	ssh -p 2201 <user>@127.0.0.1  ──►  porta local de B ──[pedido assinado, Upgrade]──►  A
//	                                        A: pedido pendente -> sino/notificacao -> dono aprova
//	                                           (no de confianca: passa sem aprovar)
//	                                        A: gateway SSH autentica <user>/<senha> dedicados
//	                                           e abre a sessao no sshd do host como o utilizador mapeado
const (
	sshUpgrade      = "bindnet-ssh"
	sshApprovalWait = 60 * time.Second
	sshMaxPending   = 5
)

type sshRuntime struct {
	mu       sync.Mutex
	waiters  map[int64]chan bool
	forwards map[string]net.Listener
}

// SSH trata o SSH pela malha: pedidos, aprovacao e portas locais.
type SSH struct {
	*node.Node
	ssh sshRuntime
}

func (s *SSH) sshWaiter(id int64) chan bool {
	s.ssh.mu.Lock()
	defer s.ssh.mu.Unlock()
	if s.ssh.waiters == nil {
		s.ssh.waiters = map[int64]chan bool{}
	}
	ch := make(chan bool, 1)
	s.ssh.waiters[id] = ch
	return ch
}

func (s *SSH) dropSSHWaiter(id int64) {
	s.ssh.mu.Lock()
	delete(s.ssh.waiters, id)
	s.ssh.mu.Unlock()
}

func (s *SSH) pendingSSH(pairingID string) int {
	var n int
	_ = s.DB.QueryRow(`SELECT count(*) FROM mesh_ssh_requests WHERE pairing_id = $1::uuid AND state = 'pending'`, pairingID).Scan(&n)
	return n
}

// DecideSSH aprova ou nega um pedido pendente (o dono, no painel).
func (s *SSH) DecideSSH(id int64, approve bool) error {
	// Decidir consome o pedido: uma segunda decisao ja nao o encontra.
	s.ssh.mu.Lock()
	ch, ok := s.ssh.waiters[id]
	delete(s.ssh.waiters, id)
	s.ssh.mu.Unlock()
	if !ok {
		return errors.New("este pedido já expirou ou foi decidido")
	}
	ch <- approve // buffer de 1: nunca bloqueia
	return nil
}

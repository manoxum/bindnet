package meshssh

import (
	"context"
	"io"
	"log"
	"net"
	"strconv"

	"bindnet/backend/internal/pairing/meshssh/records"
	"bindnet/backend/internal/pairing/store"
)

// --- porta local (lado cliente)

// StartSSH repoe as portas locais guardadas e fecha pedidos que ficaram pendentes.
func (s *SSH) StartSSH(ctx context.Context) {
	records.ExpireStaleRequests(ctx, s.DB)
	peers, err := records.ListPeers(ctx, s.DB)
	if err != nil {
		return
	}
	for _, peer := range peers {
		if peer.ForwardPort > 0 {
			if err := s.openForward(peer.PairingID, peer.ForwardPort); err != nil {
				log.Printf("[backend] porta SSH local %d do emparelhamento %s: %v", peer.ForwardPort, peer.PairingID, err)
			}
		}
	}
}

func (s *SSH) forwardListening(pairingID string) bool {
	s.ssh.mu.Lock()
	defer s.ssh.mu.Unlock()
	_, ok := s.ssh.forwards[pairingID]
	return ok
}

func (s *SSH) closeForward(pairingID string) {
	s.ssh.mu.Lock()
	listener := s.ssh.forwards[pairingID]
	delete(s.ssh.forwards, pairingID)
	s.ssh.mu.Unlock()
	if listener != nil {
		_ = listener.Close()
	}
}

// openForward abre 127.0.0.1:port; cada ligacao vira um tunel para o gateway
// SSH do outro no. So loopback: quem alcanca esta porta ja esta neste computador.
func (s *SSH) openForward(pairingID string, port int) error {
	s.closeForward(pairingID)
	listener, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return err
	}
	s.ssh.mu.Lock()
	if s.ssh.forwards == nil {
		s.ssh.forwards = map[string]net.Listener{}
	}
	s.ssh.forwards[pairingID] = listener
	s.ssh.mu.Unlock()
	go func() {
		for {
			local, err := listener.Accept()
			if err != nil {
				return
			}
			go s.bridgeSSH(pairingID, local)
		}
	}()
	return nil
}

func (s *SSH) bridgeSSH(pairingID string, local net.Conn) {
	defer local.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p, err := store.Get(ctx, s.DB, pairingID)
	if err != nil {
		return
	}
	stream, err := s.dialSSHPeer(ctx, p)
	if err != nil {
		log.Printf("[backend] ssh para %s recusado: %v", p.PeerName, err)
		s.Emit("🔐 SSH para "+p.PeerName+" não abriu", sshReason(err), false)
		return
	}
	defer stream.Close()
	done := make(chan struct{}, 2)
	go func() { _, _ = io.Copy(stream, local); done <- struct{}{} }()
	go func() { _, _ = io.Copy(local, stream); done <- struct{}{} }()
	<-done
}

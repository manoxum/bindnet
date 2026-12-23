package pairing

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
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

func (s *Service) sshWaiter(id int64) chan bool {
	s.ssh.mu.Lock()
	defer s.ssh.mu.Unlock()
	if s.ssh.waiters == nil {
		s.ssh.waiters = map[int64]chan bool{}
	}
	ch := make(chan bool, 1)
	s.ssh.waiters[id] = ch
	return ch
}

func (s *Service) dropSSHWaiter(id int64) {
	s.ssh.mu.Lock()
	delete(s.ssh.waiters, id)
	s.ssh.mu.Unlock()
}

func (s *Service) pendingSSH(pairingID string) int {
	var n int
	_ = s.db.QueryRow(`SELECT count(*) FROM mesh_ssh_requests WHERE pairing_id = $1::uuid AND state = 'pending'`, pairingID).Scan(&n)
	return n
}

// DecideSSH aprova ou nega um pedido pendente (o dono, no painel).
func (s *Service) DecideSSH(id int64, approve bool) error {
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

// serveSSH atende o pedido assinado do outro no a abrir uma ligacao SSH.
func (s *Service) serveSSH(w http.ResponseWriter, r *http.Request, id string) {
	ctx := r.Context()
	p, err := getPairing(ctx, s.db, id)
	if err != nil {
		http.Error(w, "emparelhamento desconhecido", http.StatusNotFound)
		return
	}
	if !p.Live(time.Now()) || !verified(r, p, nil) {
		http.Error(w, "pedido não autorizado", http.StatusUnauthorized)
		return
	}
	if !strings.EqualFold(r.Header.Get("Upgrade"), sshUpgrade) {
		http.Error(w, "pedido inválido", http.StatusBadRequest)
		return
	}
	if !s.meshMode(ctx).CanSend() {
		http.Error(w, "este Bindnet não está a enviar serviços (modo da malha)", http.StatusForbidden)
		return
	}
	cfg, err := getSSHPeer(ctx, s.db, id)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	if !cfg.Offer || !cfg.HasPassword || cfg.HostUser == "" {
		http.Error(w, "o SSH não está oferecido a este Bindnet", http.StatusForbidden)
		return
	}
	hostKeyPEM, clientKeyPEM, err := sshKeys(ctx, s.db)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	hostSigner, err1 := signerFromPEM(hostKeyPEM)
	clientSigner, err2 := signerFromPEM(clientKeyPEM)
	if err1 != nil || err2 != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	if s.pendingSSH(id) >= sshMaxPending {
		http.Error(w, "demasiados pedidos pendentes", http.StatusTooManyRequests)
		return
	}
	requestID, err := insertSSHRequest(ctx, s.db, id)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	// A espera pela aprovacao pode passar os prazos do servidor.
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Time{})
	_ = rc.SetWriteDeadline(time.Time{})

	by := "trusted"
	if !cfg.Trusted {
		by = "painel"
		decision := s.sshWaiter(requestID)
		defer s.dropSSHWaiter(requestID)
		s.emit("🔐 Pedido de acesso SSH", fmt.Sprintf("%s quer abrir uma sessão SSH neste computador como %s. Aprove ou negue em Bindnets › %s (60 s).", p.PeerName, cfg.HostUser, p.PeerName), true)
		select {
		case approved := <-decision:
			if !approved {
				setSSHRequest(ctx, s.db, requestID, "denied", "painel")
				http.Error(w, "acesso negado pelo dono", http.StatusForbidden)
				return
			}
		case <-time.After(sshApprovalWait):
			setSSHRequest(ctx, s.db, requestID, "expired", "")
			s.emit("⌛ Pedido SSH expirou", fmt.Sprintf("Ninguém respondeu ao pedido de %s a tempo.", p.PeerName), false)
			http.Error(w, "sem resposta do dono a tempo", http.StatusRequestTimeout)
			return
		case <-ctx.Done():
			setSSHRequest(ctx, s.db, requestID, "expired", "")
			return
		}
	}
	setSSHRequest(ctx, s.db, requestID, "approved", by)

	conn, buffered, err := rc.Hijack()
	if err != nil {
		setSSHRequest(ctx, s.db, requestID, "failed", "")
		return
	}
	_, _ = io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: "+sshUpgrade+"\r\nConnection: Upgrade\r\n\r\n")
	_ = conn.SetDeadline(time.Time{})
	var stream net.Conn = conn
	if buffered != nil && buffered.Reader.Buffered() > 0 {
		stream = &bufferedConn{Conn: conn, reader: buffered.Reader}
	}
	label := p.PeerName
	if by == "trusted" {
		s.emit("🔐 SSH de nó de confiança", fmt.Sprintf("%s abriu uma sessão SSH como %s (sem aprovação: nó de confiança).", p.PeerName, cfg.HostUser), false)
	}
	serveSSHGateway(stream, sshGatewayConfig{account: cfg, hostSigner: hostSigner, clientKey: clientSigner, label: label})
	setSSHRequest(context.Background(), s.db, requestID, "closed", "")
}

type bufferedConn struct {
	net.Conn
	reader *bufio.Reader
}

func (c *bufferedConn) Read(p []byte) (int, error) { return c.reader.Read(p) }

// dialSSHPeer abre o tunel ate ao gateway SSH do outro no (canais por ordem).
func (s *Service) dialSSHPeer(ctx context.Context, p Pairing) (io.ReadWriteCloser, error) {
	if !p.Live(time.Now()) {
		return nil, errors.New("emparelhamento inativo")
	}
	if !s.meshMode(ctx).CanReceive() {
		return nil, errors.New("este Bindnet não está a receber serviços (modo da malha)")
	}
	var failures []string
	for _, channel := range orderedChannels(p) {
		stream, err := dialSSHChannel(ctx, channel, s.panelPort, p)
		if err == nil {
			return stream, nil
		}
		failures = append(failures, channel+": "+err.Error())
		var refused *peerError
		if errors.As(err, &refused) && (refused.status == http.StatusForbidden || refused.status == http.StatusRequestTimeout) {
			return nil, err // o dono recusou: nao adianta outro canal
		}
	}
	return nil, errors.New(strings.Join(failures, "; "))
}

func dialSSHChannel(ctx context.Context, channel, panelPort string, p Pairing) (io.ReadWriteCloser, error) {
	base := pairingBase(channel, panelPort)
	if base == "" {
		return nil, fmt.Errorf("canal inválido: %s", channel)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/"+p.ID+"/ssh", nil)
	if err != nil {
		return nil, err
	}
	ApplyHost(request)
	request.Header.Set("Connection", "Upgrade")
	request.Header.Set("Upgrade", sshUpgrade)
	timestamp := time.Now().Unix()
	request.Header.Set(HeaderPairingID, p.ID)
	request.Header.Set(HeaderTimestamp, strconv.FormatInt(timestamp, 10))
	request.Header.Set(HeaderSignature, Sign(p.SharedKey, http.MethodGet, "/api/mesh/pairing/"+p.ID+"/ssh", timestamp, nil))
	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &http.Transport{
			DisableKeepAlives:     true,
			DialContext:           (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
			ResponseHeaderTimeout: sshApprovalWait + 15*time.Second,
		},
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusSwitchingProtocols {
		defer response.Body.Close()
		data, _ := io.ReadAll(io.LimitReader(response.Body, 2<<10))
		return nil, &peerError{status: response.StatusCode, message: strings.TrimSpace(string(data))}
	}
	stream, ok := response.Body.(io.ReadWriteCloser)
	if !ok {
		_ = response.Body.Close()
		return nil, errors.New("o canal não suporta a ligação SSH")
	}
	return stream, nil
}

// --- porta local (lado cliente)

// StartSSH repoe as portas locais guardadas e fecha pedidos que ficaram pendentes.
func (s *Service) StartSSH(ctx context.Context) {
	expireStaleSSHRequests(ctx, s.db)
	peers, err := listSSHPeers(ctx, s.db)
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

func (s *Service) forwardListening(pairingID string) bool {
	s.ssh.mu.Lock()
	defer s.ssh.mu.Unlock()
	_, ok := s.ssh.forwards[pairingID]
	return ok
}

func (s *Service) closeForward(pairingID string) {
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
func (s *Service) openForward(pairingID string, port int) error {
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

func (s *Service) bridgeSSH(pairingID string, local net.Conn) {
	defer local.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p, err := getPairing(ctx, s.db, pairingID)
	if err != nil {
		return
	}
	stream, err := s.dialSSHPeer(ctx, p)
	if err != nil {
		log.Printf("[backend] ssh para %s recusado: %v", p.PeerName, err)
		s.emit("🔐 SSH para "+p.PeerName+" não abriu", sshReason(err), false)
		return
	}
	defer stream.Close()
	done := make(chan struct{}, 2)
	go func() { _, _ = io.Copy(stream, local); done <- struct{}{} }()
	go func() { _, _ = io.Copy(local, stream); done <- struct{}{} }()
	<-done
}

func sshReason(err error) string {
	var refused *peerError
	if errors.As(err, &refused) {
		return refused.message
	}
	return err.Error()
}

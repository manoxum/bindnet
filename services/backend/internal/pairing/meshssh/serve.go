package meshssh

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"bindnet/backend/internal/pairing/meshssh/gateway"
	"bindnet/backend/internal/pairing/meshssh/records"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/store"
)

// serveSSH atende o pedido assinado do outro no a abrir uma ligacao SSH.
func (s *SSH) serveSSH(w http.ResponseWriter, r *http.Request, id string) {
	ctx := r.Context()
	p, err := store.Get(ctx, s.DB, id)
	if err != nil {
		http.Error(w, "emparelhamento desconhecido", http.StatusNotFound)
		return
	}
	if !p.Live(time.Now()) || !protocol.Verified(r, p, nil) {
		http.Error(w, "pedido não autorizado", http.StatusUnauthorized)
		return
	}
	if !strings.EqualFold(r.Header.Get("Upgrade"), sshUpgrade) {
		http.Error(w, "pedido inválido", http.StatusBadRequest)
		return
	}
	if !s.MeshMode(ctx).CanSend() {
		http.Error(w, "este Bindnet não está a enviar serviços (modo da malha)", http.StatusForbidden)
		return
	}
	cfg, err := records.GetPeer(ctx, s.DB, id)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	if !cfg.Offer || !cfg.HasPassword || cfg.HostUser == "" {
		http.Error(w, "o SSH não está oferecido a este Bindnet", http.StatusForbidden)
		return
	}
	hostKeyPEM, clientKeyPEM, err := records.Keys(ctx, s.DB)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	hostSigner, err1 := gateway.SignerFromPEM(hostKeyPEM)
	clientSigner, err2 := gateway.SignerFromPEM(clientKeyPEM)
	if err1 != nil || err2 != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	if s.pendingSSH(id) >= sshMaxPending {
		http.Error(w, "demasiados pedidos pendentes", http.StatusTooManyRequests)
		return
	}
	requestID, err := records.InsertRequest(ctx, s.DB, id)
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
		if !s.awaitApproval(w, r, p, cfg, requestID, decision) {
			return
		}
	}
	records.SetRequest(ctx, s.DB, requestID, "approved", by)

	conn, buffered, err := rc.Hijack()
	if err != nil {
		records.SetRequest(ctx, s.DB, requestID, "failed", "")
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
		s.Emit("🔐 SSH de nó de confiança", fmt.Sprintf("%s abriu uma sessão SSH como %s (sem aprovação: nó de confiança).", p.PeerName, cfg.HostUser), false)
	}
	gateway.Serve(stream, gateway.Config{Account: cfg, HostSigner: hostSigner, ClientKey: clientSigner, Label: label})
	records.SetRequest(context.Background(), s.DB, requestID, "closed", "")
}

type bufferedConn struct {
	net.Conn
	reader *bufio.Reader
}

func (c *bufferedConn) Read(p []byte) (int, error) { return c.reader.Read(p) }

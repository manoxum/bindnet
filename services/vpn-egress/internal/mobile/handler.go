package mobile

import (
	"bindnet/vpn-egress/internal/selection"
	"bufio"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	upgradeName = "bindnet-vpn"
	// O app envia um ping a cada 20 s: sem nada durante este tempo, foi-se.
	idleTimeout  = 70 * time.Second
	writeTimeout = 20 * time.Second
)

// Handler atende o canal de um celular. A autenticacao (Bearer) e feita antes,
// no broker; quem decide se o celular pode usar a VPN e o backend.
func (r *Router) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var policy selection.Policy
		if req.Method != http.MethodGet || !strings.EqualFold(req.Header.Get("Upgrade"), upgradeName) ||
			json.Unmarshal([]byte(req.Header.Get("X-Vpn-Policy")), &policy) != nil {
			http.Error(w, "pedido invalido", http.StatusBadRequest)
			return
		}
		policy, err := policy.Normalize()
		if err != nil {
			http.Error(w, "politica invalida: "+err.Error(), http.StatusBadRequest)
			return
		}
		s, err := r.join(req.Context(), policy)
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		defer r.leave(s)
		conn, buffered, err := http.NewResponseController(w).Hijack()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Time{})
		if _, err := conn.Write([]byte("HTTP/1.1 101 Switching Protocols\r\nUpgrade: " + upgradeName + "\r\nConnection: Upgrade\r\n\r\n")); err != nil {
			return
		}
		done := make(chan struct{})
		defer close(done)
		go writeLoop(conn, s, done)
		r.readLoop(conn, buffered.Reader, s)
	})
}

func (r *Router) readLoop(conn net.Conn, reader *bufio.Reader, s *session) {
	buffer := make([]byte, maxPayload)
	for {
		_ = conn.SetReadDeadline(time.Now().Add(idleTimeout))
		kind, payload, err := readFrame(reader, buffer)
		if err != nil {
			return
		}
		switch kind {
		case framePacket:
			r.forwardOut(s, payload)
		case framePing:
			s.push(encodeFrame(framePing, payload))
		}
	}
}

// writeLoop junta as molduras em espera numa so escrita.
func writeLoop(conn net.Conn, s *session, done <-chan struct{}) {
	defer conn.Close()
	writer := bufio.NewWriterSize(conn, 32<<10)
	for {
		select {
		case <-done:
			return
		case frame := <-s.out:
			_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			_, err := writer.Write(frame)
			if err == nil && len(s.out) == 0 {
				err = writer.Flush()
			}
			if err != nil {
				return
			}
		}
	}
}

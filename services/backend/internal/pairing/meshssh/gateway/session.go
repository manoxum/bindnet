package gateway

import (
	"fmt"
	"io"
	"sync"

	"golang.org/x/crypto/ssh"
)

// proxySession liga um canal "session" do no ao sshd do host, reencaminhando
// pedidos (pty, env, shell, exec, subsistema, mudanca de janela) e dados.
func proxySession(newChannel ssh.NewChannel, upstream *ssh.Client, startDir string) {
	inbound, inRequests, err := newChannel.Accept()
	if err != nil {
		return
	}
	outbound, outRequests, err := upstream.OpenChannel("session", nil)
	if err != nil {
		_, _ = inbound.Stderr().Write([]byte("[bindnet] não foi possível abrir a sessão no host\r\n"))
		_ = inbound.Close()
		return
	}
	var once sync.Once
	closeBoth := func() { once.Do(func() { _ = inbound.Close(); _ = outbound.Close() }) }
	defer closeBoth()

	// Pedidos do no para o host (com o shell a abrir na pasta inicial).
	go func() {
		for request := range inRequests {
			payload := request.Payload
			name := request.Type
			if name == "shell" && startDir != "" {
				name = "exec"
				payload = ssh.Marshal(struct{ Command string }{fmt.Sprintf(`cd '%s' && exec "${SHELL:-/bin/sh}" -l`, startDir)})
			}
			ok, err := outbound.SendRequest(name, request.WantReply, payload)
			if err != nil {
				closeBoth()
				return
			}
			if request.WantReply {
				_ = request.Reply(ok, nil)
			}
		}
		closeBoth()
	}()
	// Do host para o no: dados, stderr e pedidos (exit-status, exit-signal). A
	// sessao acaba quando o host acaba; so entao se fecham os dois lados (o
	// exit-status tem de chegar ao cliente antes do fecho do canal).
	var host sync.WaitGroup
	host.Add(3)
	go func() {
		defer host.Done()
		for request := range outRequests {
			ok, _ := inbound.SendRequest(request.Type, request.WantReply, request.Payload)
			if request.WantReply {
				_ = request.Reply(ok, nil)
			}
		}
	}()
	go func() { defer host.Done(); _, _ = io.Copy(inbound, outbound) }()
	go func() { defer host.Done(); _, _ = io.Copy(inbound.Stderr(), outbound.Stderr()) }()
	// Do no para o host (acaba quando o no fecha ou a sessao e fechada).
	go func() { _, _ = io.Copy(outbound, inbound); _ = outbound.CloseWrite() }()
	host.Wait()
}

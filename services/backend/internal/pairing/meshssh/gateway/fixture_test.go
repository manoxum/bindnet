package gateway

import (
	"bytes"
	"net"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"bindnet/backend/internal/pairing/meshssh/records"
)

// fakeHostSSHD faz de sshd do host: aceita so a chave do gateway e, para cada
// "exec", responde com o utilizador com que entraram e o comando recebido.
func fakeHostSSHD(t *testing.T, allowed ssh.PublicKey) string {
	t.Helper()
	hostKeyPEM, _ := records.NewKeyPEM()
	hostSigner, _ := SignerFromPEM(hostKeyPEM)
	config := &ssh.ServerConfig{PublicKeyCallback: func(meta ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
		if bytes.Equal(key.Marshal(), allowed.Marshal()) {
			return &ssh.Permissions{Extensions: map[string]string{"user": meta.User()}}, nil
		}
		return nil, ssh.ErrNoAuth
	}}
	config.AddHostKey(hostSigner)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	go func() {
		for {
			raw, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				conn, channels, requests, err := ssh.NewServerConn(raw, config)
				if err != nil {
					return
				}
				defer conn.Close()
				go ssh.DiscardRequests(requests)
				for ch := range channels {
					channel, reqs, _ := ch.Accept()
					go func() {
						for req := range reqs {
							if req.Type == "exec" {
								var payload struct{ Command string }
								_ = ssh.Unmarshal(req.Payload, &payload)
								_ = req.Reply(true, nil)
								_, _ = channel.Write([]byte(conn.Permissions.Extensions["user"] + ":" + payload.Command))
								_, _ = channel.SendRequest("exit-status", false, ssh.Marshal(struct{ Code uint32 }{0}))
								_ = channel.Close()
								return
							}
							_ = req.Reply(false, nil)
						}
					}()
				}
			}()
		}
	}()
	return listener.Addr().String()
}

func gatewayFixture(t *testing.T, startDir string) (client func(user, password string) (*ssh.Client, error)) {
	t.Helper()
	clientPEM, _ := records.NewKeyPEM()
	clientSigner, _ := SignerFromPEM(clientPEM)
	hostKeyPEM, _ := records.NewKeyPEM()
	hostSigner, _ := SignerFromPEM(hostKeyPEM)
	target := fakeHostSSHD(t, clientSigner.PublicKey())
	hash, err := HashPassword("senha-forte")
	if err != nil {
		t.Fatal(err)
	}
	account := records.SSHPeer{Offer: true, Target: target, Username: "bn-ahmed", PasswordHash: hash, HostUser: "deploy", StartDir: startDir}
	return func(user, password string) (*ssh.Client, error) {
		// TCP real: o net.Pipe e sincrono e os dois lados escrevem a versao ao mesmo tempo.
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return nil, err
		}
		defer listener.Close()
		remote, err := net.Dial("tcp", listener.Addr().String())
		if err != nil {
			return nil, err
		}
		server, err := listener.Accept()
		if err != nil {
			return nil, err
		}
		go Serve(server, Config{Account: account, HostSigner: hostSigner, ClientKey: clientSigner, Label: "teste"})
		conn, channels, requests, err := ssh.NewClientConn(remote, "gateway", &ssh.ClientConfig{
			User: user, Auth: []ssh.AuthMethod{ssh.Password(password)}, HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 10 * time.Second,
		})
		if err != nil {
			return nil, err
		}
		return ssh.NewClient(conn, channels, requests), nil
	}
}

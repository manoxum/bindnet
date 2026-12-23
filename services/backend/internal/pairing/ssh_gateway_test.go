package pairing

import (
	"bytes"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

// fakeHostSSHD faz de sshd do host: aceita so a chave do gateway e, para cada
// "exec", responde com o utilizador com que entraram e o comando recebido.
func fakeHostSSHD(t *testing.T, allowed ssh.PublicKey) string {
	t.Helper()
	hostKeyPEM, _ := newSSHKeyPEM()
	hostSigner, _ := signerFromPEM(hostKeyPEM)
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
	clientPEM, _ := newSSHKeyPEM()
	clientSigner, _ := signerFromPEM(clientPEM)
	hostKeyPEM, _ := newSSHKeyPEM()
	hostSigner, _ := signerFromPEM(hostKeyPEM)
	target := fakeHostSSHD(t, clientSigner.PublicKey())
	hash, err := hashSSHPassword("senha-forte")
	if err != nil {
		t.Fatal(err)
	}
	account := SSHPeer{Offer: true, Target: target, Username: "bn-ahmed", PasswordHash: hash, HostUser: "deploy", StartDir: startDir}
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
		go serveSSHGateway(server, sshGatewayConfig{account: account, hostSigner: hostSigner, clientKey: clientSigner, label: "teste"})
		conn, channels, requests, err := ssh.NewClientConn(remote, "gateway", &ssh.ClientConfig{
			User: user, Auth: []ssh.AuthMethod{ssh.Password(password)}, HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 10 * time.Second,
		})
		if err != nil {
			return nil, err
		}
		return ssh.NewClient(conn, channels, requests), nil
	}
}

func TestSSHGatewayMapsDedicatedAccountToHostUser(t *testing.T) {
	connect := gatewayFixture(t, "/srv/app")
	client, err := connect("bn-ahmed", "senha-forte")
	if err != nil {
		t.Fatalf("login com a conta dedicada devia passar: %v", err)
	}
	defer client.Close()
	session, err := client.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	out, err := session.Output("uname -a")
	if err != nil {
		t.Fatal(err)
	}
	// O host viu o utilizador MAPEADO (deploy), nao o da conta dedicada.
	if string(out) != "deploy:uname -a" {
		t.Fatalf("a sessao devia correr como o utilizador mapeado: %q", out)
	}
	// Redirecionamento de portas e recusado.
	if _, err := client.Dial("tcp", "127.0.0.1:22"); err == nil {
		t.Error("direct-tcpip devia ser recusado")
	}
}

func TestSSHGatewayRejectsWrongCredentials(t *testing.T) {
	connect := gatewayFixture(t, "")
	if _, err := connect("bn-ahmed", "errada"); err == nil {
		t.Error("senha errada devia ser recusada")
	}
	if _, err := connect("root", "senha-forte"); err == nil {
		t.Error("utilizador diferente do dedicado devia ser recusado")
	}
}

func TestSSHGatewayShellOpensInStartDir(t *testing.T) {
	connect := gatewayFixture(t, "/srv/app")
	client, err := connect("bn-ahmed", "senha-forte")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	session, _ := client.NewSession()
	var out bytes.Buffer
	session.Stdout = &out
	if err := session.Shell(); err != nil {
		t.Fatal(err)
	}
	_ = session.Wait()
	if !strings.Contains(out.String(), "cd '/srv/app' && exec") {
		t.Fatalf("o shell devia abrir na pasta inicial: %q", out.String())
	}
}

func TestValidateSSHAccount(t *testing.T) {
	good := SSHPeer{Offer: true, Username: "bn-x", HostUser: "deploy", StartDir: "/srv/app", Target: "10.91.0.1:22"}
	if err := validateSSHAccount(good); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*SSHPeer){
		"root":      func(p *SSHPeer) { p.HostUser = "root" },
		"sem mapa":  func(p *SSHPeer) { p.HostUser = "" },
		"dir ..":    func(p *SSHPeer) { p.StartDir = "/srv/../etc" },
		"dir aspas": func(p *SSHPeer) { p.StartDir = "/srv/a'b" },
		"dir rel":   func(p *SSHPeer) { p.StartDir = "srv" },
		"user mau":  func(p *SSHPeer) { p.Username = "Bad User" },
		"alvo mau":  func(p *SSHPeer) { p.Target = "sem-porta" },
		"host user": func(p *SSHPeer) { p.HostUser = "a b" },
	} {
		bad := good
		mutate(&bad)
		if validateSSHAccount(bad) == nil {
			t.Errorf("%s devia ser recusado", name)
		}
	}
}

func TestSSHPasswordHash(t *testing.T) {
	hash, err := hashSSHPassword("abc")
	if err != nil || !checkSSHPassword(hash, "abc") || checkSSHPassword(hash, "abd") || checkSSHPassword("", "abc") {
		t.Fatal("hash/verificacao de senha incorreta")
	}
	if p, err := newSSHPassword(); err != nil || len(p) < 24 {
		t.Fatalf("senha gerada fraca: %q %v", p, err)
	}
}

func TestDecideSSHWithoutWaiter(t *testing.T) {
	s := &Service{}
	if err := s.DecideSSH(1, true); err == nil {
		t.Error("decidir um pedido inexistente devia falhar")
	}
	ch := s.sshWaiter(7)
	if err := s.DecideSSH(7, false); err != nil {
		t.Fatal(err)
	}
	if <-ch {
		t.Error("a decisao devia ser negar")
	}
	if err := s.DecideSSH(7, true); err == nil {
		t.Error("segunda decisao devia falhar")
	}
}

func TestListHostUsersFiltersSystemAccounts(t *testing.T) {
	path := t.TempDir() + "/passwd"
	content := "root:x:0:0:root:/root:/bin/bash\n" +
		"daemon:x:1:1::/usr/sbin:/usr/sbin/nologin\n" +
		"zootakuxy:x:1000:1000:Z:/home/zootakuxy:/bin/bash\n" +
		"deploy:x:1001:1001::/srv/deploy:/bin/zsh\n" +
		"svc:x:1002:1002::/var/svc:/usr/sbin/nologin\n" +
		"nobody:x:65534:65534::/nonexistent:/usr/sbin/nologin\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	old := hostPasswdPath
	hostPasswdPath = path
	defer func() { hostPasswdPath = old }()
	users, available := listHostUsers()
	if !available || len(users) != 2 || users[0].Name != "deploy" || users[1].Name != "zootakuxy" {
		t.Fatalf("so utilizadores normais com shell: %+v", users)
	}
	if known, exists := hostUserExists("root"); !known || exists {
		t.Error("root nunca pode ser mapeado")
	}
	hostPasswdPath = path + ".inexistente"
	if known, exists := hostUserExists("qualquer"); known || !exists {
		t.Error("sem lista montada, o nome escrito passa (so a validacao de formato)")
	}
}

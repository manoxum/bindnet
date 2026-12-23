package pairing

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"regexp"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/scrypt"
	"golang.org/x/crypto/ssh"
)

// Gateway SSH do Bindnet. O outro no nao fala com o sshd do host: fala com este
// gateway (por cima da ligacao assinada e aprovada), autentica-se com o
// utilizador e a senha dedicados que o dono lhe deu e o gateway abre a sessao
// no sshd do host como o utilizador MAPEADO (host_user), a comecar em start_dir.
// Os privilegios do no sao, portanto, exatamente os desse utilizador do host,
// sem criar contas no host nem dar mais acesso ao worker. So passam sessoes
// (shell, exec, sftp); redirecionamento de portas e recusado.

var (
	sshUserPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,31}$`)
	// host_user: nome de utilizador POSIX; root so passa se o dono o pedir de
	// proposito (ver validateSSHAccount).
	hostUserPattern = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)
	startDirPattern = regexp.MustCompile(`^/[A-Za-z0-9._/@+-]*$`)
)

const (
	sshAuthTries    = 3
	sshHandshake    = 20 * time.Second
	sshUpstreamDial = 10 * time.Second
)

func newSSHKeyPEM() (string, error) {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", err
	}
	der, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		return "", err
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})), nil
}

func signerFromPEM(value string) (ssh.Signer, error) {
	return ssh.ParsePrivateKey([]byte(value))
}

// AuthorizedKeyLine e a linha que o dono acrescenta ao authorized_keys do
// utilizador do host para o gateway poder entrar como ele.
func authorizedKeyLine(clientKeyPEM string) (string, error) {
	signer, err := signerFromPEM(clientKeyPEM)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey()))) + " bindnet-gateway", nil
}

// --- senhas: scrypt com sal, sem dependencias alem de x/crypto.

func hashSSHPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := scrypt.Key([]byte(password), salt, 1<<15, 8, 1, 32)
	if err != nil {
		return "", err
	}
	return "scrypt$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(key), nil
}

func checkSSHPassword(hash, password string) bool {
	parts := strings.Split(hash, "$")
	if len(parts) != 3 || parts[0] != "scrypt" {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[1])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[2])
	if err1 != nil || err2 != nil {
		return false
	}
	got, err := scrypt.Key([]byte(password), salt, 1<<15, 8, 1, 32)
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}

// newSSHPassword gera uma senha forte (160 bits) para o utilizador dedicado.
func newSSHPassword() (string, error) {
	raw := make([]byte, 20)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	text := strings.ToLower(base64.RawURLEncoding.EncodeToString(raw))
	return text[:8] + "-" + text[8:16] + "-" + text[16:24] + "-" + hex.EncodeToString(raw[:2]), nil
}

// validateSSHAccount confere o mapeamento. root nunca e aceite aqui: dar a um
// no remoto privilegios de root exige entrar no sshd do host como outro
// utilizador e usar sudo, de forma consciente.
func validateSSHAccount(item SSHPeer) error {
	if item.Username != "" && !sshUserPattern.MatchString(item.Username) {
		return errors.New("utilizador SSH inválido (minúsculas, números, - e _, 2 a 32 caracteres)")
	}
	if item.Offer && item.HostUser == "" {
		return errors.New("indique o utilizador do host a que este nó fica equivalente")
	}
	if item.HostUser != "" {
		if !hostUserPattern.MatchString(item.HostUser) {
			return errors.New("utilizador do host inválido")
		}
		if item.HostUser == "root" {
			return errors.New("o utilizador do host não pode ser root: use um utilizador normal (com sudo, se for preciso)")
		}
	}
	if item.StartDir != "" && (!startDirPattern.MatchString(item.StartDir) || strings.Contains(item.StartDir, "..")) {
		return errors.New("pasta inicial inválida (caminho absoluto, sem ..)")
	}
	if item.Target != "" {
		if _, _, err := net.SplitHostPort(item.Target); err != nil {
			return errors.New("destino do sshd inválido (host:porta)")
		}
	}
	return nil
}

// sshGatewayConfig e o que o gateway precisa para servir um no.
type sshGatewayConfig struct {
	account    SSHPeer
	hostSigner ssh.Signer
	clientKey  ssh.Signer
	label      string // nome do no, para os logs
	onSession  func(user string)
}

// serveSSHGateway atende uma ligacao ja aprovada: handshake SSH como servidor,
// autenticacao pelo utilizador/senha dedicados e proxy das sessoes.
func serveSSHGateway(conn net.Conn, cfg sshGatewayConfig) {
	defer conn.Close()
	failures := 0
	server := &ssh.ServerConfig{
		MaxAuthTries: sshAuthTries,
		PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			// Compara sempre a senha (tempo constante) mesmo com utilizador errado.
			okPassword := checkSSHPassword(cfg.account.PasswordHash, string(password))
			okUser := subtle.ConstantTimeCompare([]byte(meta.User()), []byte(cfg.account.Username)) == 1
			if okPassword && okUser && cfg.account.Username != "" {
				return nil, nil
			}
			failures++
			time.Sleep(time.Duration(failures) * 500 * time.Millisecond)
			return nil, errors.New("credenciais recusadas")
		},
	}
	server.AddHostKey(cfg.hostSigner)
	_ = conn.SetDeadline(time.Now().Add(sshHandshake))
	serverConn, channels, requests, err := ssh.NewServerConn(conn, server)
	if err != nil {
		log.Printf("[backend] ssh de %s: handshake recusado: %v", cfg.label, err)
		return
	}
	_ = conn.SetDeadline(time.Time{})
	defer serverConn.Close()
	go ssh.DiscardRequests(requests)

	upstream, err := dialUpstream(cfg)
	if err != nil {
		log.Printf("[backend] ssh de %s: sshd do host inacessível como %s: %v", cfg.label, cfg.account.HostUser, err)
		for ch := range channels {
			_ = ch.Reject(ssh.ConnectionFailed, "o sshd do host recusou o utilizador mapeado; peça ao dono para autorizar a chave do gateway")
		}
		return
	}
	defer upstream.Close()
	if cfg.onSession != nil {
		cfg.onSession(cfg.account.HostUser)
	}
	for newChannel := range channels {
		if newChannel.ChannelType() != "session" {
			_ = newChannel.Reject(ssh.Prohibited, "só sessões; redirecionamento de portas não é permitido")
			continue
		}
		go proxySession(newChannel, upstream, cfg.account.StartDir)
	}
}

func dialUpstream(cfg sshGatewayConfig) (*ssh.Client, error) {
	client := &ssh.ClientConfig{
		User: cfg.account.HostUser,
		Auth: []ssh.AuthMethod{ssh.PublicKeys(cfg.clientKey)},
		// O destino e o proprio computador (ponte local do Docker): a chave do
		// host nao muda o que o gateway protege, que e a conta do outro no.
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         sshUpstreamDial,
	}
	return ssh.Dial("tcp", cfg.account.Target, client)
}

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

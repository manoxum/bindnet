package gateway

import (
	"crypto/subtle"
	"errors"
	"log"
	"net"
	"time"

	"golang.org/x/crypto/ssh"

	"bindnet/backend/internal/pairing/meshssh/records"
)

// Gateway SSH do Bindnet. O outro no nao fala com o sshd do host: fala com este
// gateway (por cima da ligacao assinada e aprovada), autentica-se com o
// utilizador e a senha dedicados que o dono lhe deu e o gateway abre a sessao
// no sshd do host como o utilizador MAPEADO (host_user), a comecar em start_dir.
// Os privilegios do no sao, portanto, exatamente os desse utilizador do host,
// sem criar contas no host nem dar mais acesso ao worker. So passam sessoes
// (shell, exec, sftp); redirecionamento de portas e recusado.

const (
	sshAuthTries    = 3
	sshHandshake    = 20 * time.Second
	sshUpstreamDial = 10 * time.Second
)

// sshGatewayConfig e o que o gateway precisa para servir um no.
type Config struct {
	Account    records.SSHPeer
	HostSigner ssh.Signer
	ClientKey  ssh.Signer
	Label      string // nome do no, para os logs
	OnSession  func(user string)
}

// serveSSHGateway atende uma ligacao ja aprovada: handshake SSH como servidor,
// autenticacao pelo utilizador/senha dedicados e proxy das sessoes.
func Serve(conn net.Conn, cfg Config) {
	defer conn.Close()
	failures := 0
	server := &ssh.ServerConfig{
		MaxAuthTries: sshAuthTries,
		PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			// Compara sempre a senha (tempo constante) mesmo com utilizador errado.
			okPassword := checkSSHPassword(cfg.Account.PasswordHash, string(password))
			okUser := subtle.ConstantTimeCompare([]byte(meta.User()), []byte(cfg.Account.Username)) == 1
			if okPassword && okUser && cfg.Account.Username != "" {
				return nil, nil
			}
			failures++
			time.Sleep(time.Duration(failures) * 500 * time.Millisecond)
			return nil, errors.New("credenciais recusadas")
		},
	}
	server.AddHostKey(cfg.HostSigner)
	_ = conn.SetDeadline(time.Now().Add(sshHandshake))
	serverConn, channels, requests, err := ssh.NewServerConn(conn, server)
	if err != nil {
		log.Printf("[backend] ssh de %s: handshake recusado: %v", cfg.Label, err)
		return
	}
	_ = conn.SetDeadline(time.Time{})
	defer serverConn.Close()
	go ssh.DiscardRequests(requests)

	upstream, err := dialUpstream(cfg)
	if err != nil {
		log.Printf("[backend] ssh de %s: sshd do host inacessível como %s: %v", cfg.Label, cfg.Account.HostUser, err)
		for ch := range channels {
			_ = ch.Reject(ssh.ConnectionFailed, "o sshd do host recusou o utilizador mapeado; peça ao dono para autorizar a chave do gateway")
		}
		return
	}
	defer upstream.Close()
	if cfg.OnSession != nil {
		cfg.OnSession(cfg.Account.HostUser)
	}
	for newChannel := range channels {
		if newChannel.ChannelType() != "session" {
			_ = newChannel.Reject(ssh.Prohibited, "só sessões; redirecionamento de portas não é permitido")
			continue
		}
		go proxySession(newChannel, upstream, cfg.Account.StartDir)
	}
}

func dialUpstream(cfg Config) (*ssh.Client, error) {
	client := &ssh.ClientConfig{
		User: cfg.Account.HostUser,
		Auth: []ssh.AuthMethod{ssh.PublicKeys(cfg.ClientKey)},
		// O destino e o proprio computador (ponte local do Docker): a chave do
		// host nao muda o que o gateway protege, que e a conta do outro no.
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         sshUpstreamDial,
	}
	return ssh.Dial("tcp", cfg.Account.Target, client)
}

package gateway

import (
	"bytes"
	"strings"
	"testing"
)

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

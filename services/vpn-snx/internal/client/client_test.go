package client

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fake imita as mensagens do SNX verdadeiro (build 800010003), que le a senha de /dev/tty.
const fake = `#!/bin/sh
[ "$1" = -d ] && exit 0
echo "$@" > "$0.args"
echo "Check Point's Linux SNX"
echo "build 800010003"
printf 'Please enter your password:'
stty -echo < /dev/tty; read password < /dev/tty; stty echo < /dev/tty; echo
case "$password" in
 errada) echo; echo 'SNX: Access denied - wrong user name or password '; exit 0;;
 outra) printf 'Please enter your password:'; read password < /dev/tty; exit 0;;
 cai) echo; echo 'SNX: Connection aborted.'; exit 0;;
 muda) exit 0;;
esac
echo 'SNX authentication:'
echo 'Please confirm the connection to gateway: vpn.exemplo VPN Certificate'
echo 'Root CA fingerprint: AAAA BBBB  CCCC'
printf 'Do you accept? [y]es/[N]o:'
read answer < /dev/tty
echo "$answer" > "$0.answer"
[ "$answer" = y ] || exit 0
echo 'SNX - connected.'
echo
echo 'Session parameters:'
echo '==================='
echo 'Office Mode IP      : 172.16.10.7'
echo 'DNS Server          : 10.1.0.2'
echo 'Secondary DNS Server: 10.1.0.3'
echo 'DNS Suffix          : interno.exemplo'
echo 'Timeout             : 12 hours '
(setsid sleep 3 &)
`

func program(t *testing.T) SNX {
	path := filepath.Join(t.TempDir(), "snx")
	if err := os.WriteFile(path, []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	return SNX{Program: path, StateDir: t.TempDir()}
}

func TestConnects(t *testing.T) {
	snx := program(t)
	known := filepath.Join(snx.StateDir, "ana.db")
	_ = os.WriteFile(known, nil, 0o600)
	start := time.Now()
	session, err := snx.Connect(context.Background(), Target{Server: "vpn.exemplo", Port: 4443, Username: "ana", Password: "se gredo$'", Trusted: "AAAA BBBB CCCC"})
	if err != nil {
		t.Fatal(err)
	}
	if session.OfficeIP != "172.16.10.7" || strings.Join(session.DNS, ",") != "10.1.0.2,10.1.0.3" || session.Suffix != "interno.exemplo" || session.Timeout != "12 hours" {
		t.Fatalf("%+v", session)
	}
	if took := time.Since(start); took > 2500*time.Millisecond {
		t.Fatalf("ficou a espera do processo em segundo plano: %v", took)
	}
	if args, _ := os.ReadFile(snx.Program + ".args"); string(args) != "-s vpn.exemplo -u ana -p 4443\n" {
		t.Fatalf("%q", args)
	}
	if _, err := os.Stat(known); err == nil {
		t.Fatal("o SNX tem de voltar a perguntar pelo certificado")
	}
}

func TestNeverAcceptsAnotherCertificate(t *testing.T) {
	for _, trusted := range []string{"", "AAAA BBBB DDDD"} {
		snx := program(t)
		_, err := snx.Connect(context.Background(), Target{Server: "g", Username: "ana", Password: "boa", Trusted: trusted})
		var unknown *UntrustedError
		if !errors.As(err, &unknown) || unknown.Fingerprint != "AAAA BBBB CCCC" {
			t.Fatalf("%q: %v", trusted, err)
		}
		if answer, err := os.ReadFile(snx.Program + ".answer"); err == nil && strings.TrimSpace(string(answer)) == "y" {
			t.Fatal("aceitou")
		}
	}
}

func TestFailures(t *testing.T) {
	for password, stop := range map[string]bool{"errada": true, "outra": true, "cai": false, "muda": false} {
		_, err := program(t).Connect(context.Background(), Target{Server: "g", Username: "ana", Password: password})
		var refused *RefusedError
		if err == nil || errors.As(err, &refused) != stop {
			t.Errorf("%s: %v", password, err)
		}
		if err != nil && strings.Contains(err.Error(), password) {
			t.Errorf("a senha apareceu no erro: %v", err)
		}
	}
}

func TestReasonHidesThePassword(t *testing.T) {
	talk := &dialog{password: "s3gredo"}
	talk.feed("SNX: falhou com s3gredo\r\n")
	if _, err := talk.result(); err == nil || strings.Contains(err.Error(), "s3gredo") {
		t.Fatal(err)
	}
}

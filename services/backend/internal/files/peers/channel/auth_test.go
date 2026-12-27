package channel

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"bindnet/backend/internal/pairing"
)

// A assinatura de um envio cobre nome, tamanho e conteudo: mudar qualquer um
// invalida-a, e uma transferencia longa conta a janela desde o inicio.
func TestSendSignatureBindsNameSizeAndDigest(t *testing.T) {
	key := strings.Repeat("ab", 32)
	p := pairing.Pairing{ID: "id", SharedKey: key}
	path := "/api/mesh/pairing/id/files/inbox"
	started := time.Now()
	ts := started.Unix()
	sig := pairing.Sign(key, "PUT", path, ts, Canonical("a.txt", 10, "dead", ""))
	ok := func(body []byte, at time.Time) error {
		return pairing.SignedAt(p, "PUT", path, strconv.FormatInt(ts, 10), sig, body, at)
	}
	if err := ok(Canonical("a.txt", 10, "dead", ""), started); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{Canonical("b.txt", 10, "dead", ""), Canonical("a.txt", 11, "dead", ""), Canonical("a.txt", 10, "beef", ""), Canonical("a.txt", 10, "dead", "outro")} {
		if ok(bad, started) == nil {
			t.Fatal("a assinatura devia cobrir nome, tamanho, conteudo e destino")
		}
	}
	// o relogio ao fim de um envio demorado nao conta: vale o instante do inicio.
	if err := ok(Canonical("a.txt", 10, "dead", ""), started.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if ok(Canonical("a.txt", 10, "dead", ""), started.Add(10*time.Minute)) == nil {
		t.Fatal("um pedido antigo devia ser recusado")
	}
}

package files

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"bindnet/backend/internal/pairing"
)

// As rotas de pares convivem com as do emparelhamento no mesmo ServeMux.
func TestPeerRoutesHaveNoConflicts(t *testing.T) {
	mux := http.NewServeMux()
	pairing.RegisterRoutes(mux, nil, &pairing.Service{}, nil)
	NewPeers(&Service{}, &pairing.Service{}).RegisterPeerRoutes(mux)
	NewPeers(&Service{}, &pairing.Service{}).RegisterPanelRoutes(mux, nil, nil)
	RegisterRoutes(mux, nil, &Service{}, nil)
}

// A assinatura de um envio cobre nome, tamanho e conteudo: mudar qualquer um
// invalida-a, e uma transferencia longa conta a janela desde o inicio.
func TestSendSignatureBindsNameSizeAndDigest(t *testing.T) {
	key := strings.Repeat("ab", 32)
	p := pairing.Pairing{ID: "id", SharedKey: key}
	path := "/api/mesh/pairing/id/files/inbox"
	started := time.Now()
	ts := started.Unix()
	sig := pairing.Sign(key, "PUT", path, ts, canonical("a.txt", 10, "dead", ""))
	ok := func(body []byte, at time.Time) error {
		return pairing.SignedAt(p, "PUT", path, strconv.FormatInt(ts, 10), sig, body, at)
	}
	if err := ok(canonical("a.txt", 10, "dead", ""), started); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{canonical("b.txt", 10, "dead", ""), canonical("a.txt", 11, "dead", ""), canonical("a.txt", 10, "beef", ""), canonical("a.txt", 10, "dead", "outro")} {
		if ok(bad, started) == nil {
			t.Fatal("a assinatura devia cobrir nome, tamanho, conteudo e destino")
		}
	}
	// o relogio ao fim de um envio demorado nao conta: vale o instante do inicio.
	if err := ok(canonical("a.txt", 10, "dead", ""), started.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if ok(canonical("a.txt", 10, "dead", ""), started.Add(10*time.Minute)) == nil {
		t.Fatal("um pedido antigo devia ser recusado")
	}
}

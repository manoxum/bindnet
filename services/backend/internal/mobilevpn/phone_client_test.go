package mobilevpn

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"bindnet/backend/internal/pairing"
)

const (
	phoneID  = "11111111-2222-4333-8444-555555555555"
	phoneKey = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
)

// fakeEgress faz de vpn-egress: devolve a lista de paises e ecoa o canal.
func fakeEgress(t *testing.T, policies chan<- string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer segredo" {
			t.Error("vpn-egress chamado sem token")
		}
		if r.URL.Path == "/vpn/overview" {
			_, _ = io.WriteString(w, `{"countries":[{"code":"PT"}]}`)
			return
		}
		policies <- r.Header.Get("X-Vpn-Policy")
		conn, _, _ := http.NewResponseController(w).Hijack()
		defer conn.Close()
		_, _ = io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: bindnet-vpn\r\nConnection: Upgrade\r\n\r\n")
		_, _ = io.Copy(conn, conn)
	}))
}

// testPhone assina os pedidos como o celular emparelhado.
type testPhone struct {
	t      *testing.T
	server *httptest.Server
}

func (p testPhone) signed(method, suffix, key, body string) *http.Request {
	path := "/api/mesh/pairing/" + phoneID + suffix
	r, _ := http.NewRequest(method, p.server.URL+path, strings.NewReader(body))
	now := time.Now().Unix()
	r.Header.Set(pairing.HeaderPairingID, phoneID)
	r.Header.Set(pairing.HeaderTimestamp, strconv.FormatInt(now, 10))
	r.Header.Set(pairing.HeaderSignature, pairing.Sign(key, method, path, now, []byte(body)))
	return r
}

func (p testPhone) call(method, suffix, key, body string) (int, string) {
	res, err := http.DefaultClient.Do(p.signed(method, suffix, key, body))
	if err != nil {
		p.t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(data)
}

func (p testPhone) open() (net.Conn, *bufio.Reader, int) {
	conn, err := net.Dial("tcp", p.server.Listener.Addr().String())
	if err != nil {
		p.t.Fatal(err)
	}
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	r := p.signed("GET", "/vpn", phoneKey, "")
	r.Header.Set("Connection", "Upgrade")
	r.Header.Set("Upgrade", "bindnet-vpn")
	_ = r.Write(conn)
	reader := bufio.NewReader(conn)
	res, err := http.ReadResponse(reader, r)
	if err != nil {
		p.t.Fatal(err)
	}
	return conn, reader, res.StatusCode
}

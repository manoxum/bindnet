package mobilevpn

import (
	"bufio"
	"context"
	"database/sql"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"bindnet/backend/internal/pairing"
	"bindnet/backend/internal/vpn"
)

const (
	phoneID  = "11111111-2222-4333-8444-555555555555"
	phoneKey = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
)

// O celular pede, o dono decide, o canal abre com a politica certa e fecha
// quando a permissao acaba. BINDNET_TEST_DATABASE_URL_A com as migracoes.
func TestPhoneVPN(t *testing.T) {
	dsn := os.Getenv("BINDNET_TEST_DATABASE_URL_A")
	if dsn == "" {
		t.Skip("BINDNET_TEST_DATABASE_URL_A nao definido")
	}
	ctx := context.Background()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`DELETE FROM mesh_pairings`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO mesh_pairings (id, role, state, peer_fingerprint, peer_name, shared_key, mobile)
		VALUES ($1::uuid, 'receiver', 'active', 'cccccccccccccccc', 'Pixel', $2, true)`, phoneID, phoneKey); err != nil {
		t.Fatal(err)
	}

	policies := make(chan string, 4)
	egress := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	defer egress.Close()

	var notices int
	pairings := pairing.NewService(db, "", nil)
	pairings.SetNotifier(func(string, string, string, string, bool) { notices++ })
	s := NewService(db, pairings, vpn.NewEgress(egress.URL, "segredo"))
	mux := http.NewServeMux()
	s.registerPhone(mux)
	server := httptest.NewServer(mux)
	defer server.Close()

	signed := func(method, suffix, key, body string) *http.Request {
		path := "/api/mesh/pairing/" + phoneID + suffix
		r, _ := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		now := time.Now().Unix()
		r.Header.Set(pairing.HeaderPairingID, phoneID)
		r.Header.Set(pairing.HeaderTimestamp, strconv.FormatInt(now, 10))
		r.Header.Set(pairing.HeaderSignature, pairing.Sign(key, method, path, now, []byte(body)))
		return r
	}
	call := func(method, suffix, key, body string) (int, string) {
		res, err := http.DefaultClient.Do(signed(method, suffix, key, body))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(data)
	}
	open := func() (net.Conn, *bufio.Reader, int) {
		conn, err := net.Dial("tcp", server.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		r := signed("GET", "/vpn", phoneKey, "")
		r.Header.Set("Connection", "Upgrade")
		r.Header.Set("Upgrade", "bindnet-vpn")
		_ = r.Write(conn)
		reader := bufio.NewReader(conn)
		res, err := http.ReadResponse(reader, r)
		if err != nil {
			t.Fatal(err)
		}
		return conn, reader, res.StatusCode
	}

	if code, _ := call("GET", "/vpn/grant", strings.Repeat("b", 64), ""); code != http.StatusUnauthorized {
		t.Fatalf("assinatura errada = %d", code)
	}
	if code, body := call("GET", "/vpn/grant", phoneKey, ""); code != 200 || !strings.Contains(body, `"state":"none"`) || !strings.Contains(body, `"PT"`) {
		t.Fatalf("sem pedido = %d %s", code, body)
	}
	if conn, _, code := open(); code != http.StatusForbidden {
		t.Fatalf("canal sem permissao = %d", code)
	} else {
		conn.Close()
	}
	for range 2 { // repetir o pedido nao volta a avisar o dono
		if code, body := call("POST", "/vpn/request", phoneKey, `{"country":"pt"}`); code != 200 || !strings.Contains(body, `"state":"requested"`) {
			t.Fatalf("pedido = %d %s", code, body)
		}
	}
	if notices != 1 {
		t.Fatalf("avisos = %d", notices)
	}
	if _, err := s.Decide(ctx, phoneID, true, nil); err != nil {
		t.Fatal(err)
	}
	conn, reader, code := open()
	defer conn.Close()
	if code != http.StatusSwitchingProtocols || <-policies != `{"mode":"countries","countries":["PT"]}` {
		t.Fatalf("canal permitido = %d", code)
	}
	_, _ = io.WriteString(conn, "eco")
	echo := make([]byte, 3)
	if _, err := io.ReadFull(reader, echo); err != nil || string(echo) != "eco" || !s.connected(phoneID) {
		t.Fatalf("eco = %q %v", echo, err)
	}
	if _, err := s.Decide(ctx, phoneID, false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := reader.ReadByte(); err != io.EOF {
		t.Fatalf("o canal devia fechar com a recusa: %v", err)
	}
	if code, _ := call("POST", "/vpn/request", phoneKey, `{}`); code != http.StatusTooManyRequests {
		t.Fatalf("pedido logo apos recusa = %d", code)
	}
	if _, err := s.Decide(ctx, phoneID, true, &vpn.Policy{Mode: "direct"}); err == nil {
		t.Fatal("uma saida direta nao e VPN")
	}
}

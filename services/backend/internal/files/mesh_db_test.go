package files

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"bindnet/backend/internal/blobstore"
	"bindnet/backend/internal/pairing"
)

const (
	meshPhone  = "11111111-2222-4333-8444-555555555555"
	meshTablet = "21111111-2222-4333-8444-555555555555"
	meshGuest  = "31111111-2222-4333-8444-555555555555"
	meshOffice = "41111111-2222-4333-8444-555555555555"
)

// O computador serve de ponte: o celular ve os outros nos, envia-lhes, traz o
// que partilham e so recebe deles quando se mostra na malha.
func TestMeshFilesThroughTheComputer(t *testing.T) {
	dsn := os.Getenv("BINDNET_TEST_DATABASE_URL_A")
	if dsn == "" {
		t.Skip("BINDNET_TEST_DATABASE_URL_A nao definido")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key := strings.Repeat("ab", 32)

	// O outro computador: tem um celular a mostra e partilha um ficheiro.
	var delivered string
	office := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch suffix := strings.TrimPrefix(r.URL.Path, "/_bindnet/pairing/"+meshOffice+"/files/"); suffix {
		case "phones":
			_, _ = io.WriteString(w, `{"phones":[{"id":"far-phone","name":"Galaxy"}]}`)
		case "shared":
			_, _ = io.WriteString(w, `{"files":[{"id":"f1","name":"plano.pdf","sizeBytes":5}]}`)
		case "shared/f1":
			w.Header().Set("Content-Disposition", `attachment; filename=plano.pdf`)
			_, _ = io.WriteString(w, "plano")
		case "inbox":
			data, _ := io.ReadAll(r.Body)
			sum := sha256.Sum256(data)
			q := r.URL.Query()
			ts, _ := strconv.ParseInt(r.Header.Get(pairing.HeaderTimestamp), 10, 64)
			want := pairing.Sign(key, "PUT", "/api/mesh/pairing/"+meshOffice+"/files/inbox", ts, canonical(q.Get("name"), int64(len(data)), hex.EncodeToString(sum[:]), q.Get("to")))
			if want != r.Header.Get(pairing.HeaderSignature) {
				http.Error(w, "assinatura", http.StatusUnauthorized)
				return
			}
			delivered = q.Get("to") + "/" + q.Get("name") + "/" + string(data)
		default:
			http.NotFound(w, r)
		}
	}))
	defer office.Close()
	// O canal direto e sempre a porta 80: liga-se ao servidor de teste.
	real := peerHTTP
	defer func() { peerHTTP = real }()
	peerHTTP = &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, office.Listener.Addr().String())
	}}}

	for _, q := range []string{`DELETE FROM mesh_pairings`, `DELETE FROM shared_files`, `DELETE FROM peer_files_in`, `DELETE FROM phone_mesh_visibility`} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	for i, n := range []struct {
		id, name    string
		mobile, all bool
	}{{meshPhone, "Pixel", true, true}, {meshTablet, "Tablet", true, true}, {meshGuest, "Convidado", true, false}, {meshOffice, "Escritorio", false, false}} {
		if _, err := db.Exec(`INSERT INTO mesh_pairings (id, role, state, peer_fingerprint, peer_name, shared_key, mobile, offer_enabled, offer_all, channels)
			VALUES ($1::uuid, 'receiver', 'active', $2, $3, $4, $5, true, $6, ARRAY['127.0.0.1:1'])`, n.id, strings.Repeat(strconv.Itoa(i), 16), n.name, key, n.mobile, n.all); err != nil {
			t.Fatal(err)
		}
	}
	peers := NewPeers(NewService(db, blobstore.New(t.TempDir())), pairing.NewService(db, "", nil))
	mux := http.NewServeMux()
	peers.RegisterPeerRoutes(mux)
	call := func(id, method, suffix, query string, signed []byte, body string) (int, string) {
		path := "/api/mesh/pairing/" + id + "/files/" + suffix
		r := httptest.NewRequest(method, path+query, strings.NewReader(body))
		now := time.Now().Unix()
		r.Header.Set(pairing.HeaderPairingID, id)
		r.Header.Set(pairing.HeaderTimestamp, strconv.FormatInt(now, 10))
		r.Header.Set(pairing.HeaderSignature, pairing.Sign(key, method, path, now, signed))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w.Code, strings.TrimSpace(w.Body.String())
	}
	send := func(from, to string) (int, string) {
		sum := sha256.Sum256([]byte("foto"))
		query := url.Values{"name": {"a.jpg"}, "size": {"4"}, "to": {to}}
		return call(from, "PUT", "inbox", "?"+query.Encode(), canonical("a.jpg", 4, hex.EncodeToString(sum[:]), to), "foto")
	}
	nodes := func(id string) string {
		code, body := call(id, "GET", "nodes", "", nil, "")
		var out struct{ Nodes []Node }
		if code != 200 || json.Unmarshal([]byte(body), &out) != nil {
			t.Fatalf("nos = %d %s", code, body)
		}
		var names []string
		for _, n := range out.Nodes {
			names = append(names, n.Name+n.Via)
		}
		return strings.Join(names, " ")
	}

	// O tablet ainda nao se mostra: nem aparece nem recebe.
	if got := nodes(meshPhone); !strings.Contains(got, "Escritorio") || !strings.Contains(got, "GalaxyEscritorio") || strings.Contains(got, "Tablet") || strings.Contains(got, "Pixel") {
		t.Fatalf("nos do celular = %q", got)
	}
	for _, from := range []string{meshPhone, meshOffice} {
		if code, body := send(from, meshTablet); code != http.StatusFailedDependency || body != errPhoneHidden.Error() {
			t.Fatalf("escondido = %d %s", code, body)
		}
	}
	show := `{"visible":true}`
	if code, body := call(meshTablet, "POST", "visibility", "", []byte(show), show); code != 200 {
		t.Fatalf("mostrar = %d %s", code, body)
	}
	if got := nodes(meshPhone); !strings.Contains(got, "Tablet") {
		t.Fatalf("o tablet devia aparecer: %q", got)
	}
	if code, body := call(meshOffice, "GET", "phones", "", nil, ""); code != 200 || !strings.Contains(body, meshTablet) || strings.Contains(body, meshPhone) {
		t.Fatalf("celulares para o outro computador = %d %s", code, body)
	}
	for _, from := range []string{meshPhone, meshOffice} {
		if code, body := send(from, meshTablet); code != 200 {
			t.Fatalf("enviar ao tablet = %d %s", code, body)
		}
	}
	if list, err := listForPhone(context.Background(), db, meshTablet); err != nil || len(list) != 2 || list[0].From != "Escritorio" || list[1].From != "Pixel" {
		t.Fatalf("lista do tablet = %+v %v", list, err)
	}

	// Para fora: o outro computador e o celular dele, e o que ele partilha.
	for to, want := range map[string]string{meshOffice: "/a.jpg/foto", meshOffice + ":far-phone": "far-phone/a.jpg/foto"} {
		if code, body := send(meshPhone, to); code != 200 || delivered != want {
			t.Fatalf("enviar a %s = %d %s (%q)", to, code, body, delivered)
		}
	}
	if code, body := call(meshPhone, "GET", "nodes/"+meshOffice+"/shared", "", nil, ""); code != 200 || !strings.Contains(body, "plano.pdf") {
		t.Fatalf("partilhados = %d %s", code, body)
	}
	if code, body := call(meshPhone, "GET", "nodes/"+meshOffice+"/shared/f1", "", nil, ""); code != 200 || body != "plano" {
		t.Fatalf("trazer = %d %s", code, body)
	}

	// Um celular com so alguns servicos nao chega a malha; e um computador nao
	// usa este para chegar a outro.
	if code, _ := call(meshGuest, "GET", "nodes", "", nil, ""); code != http.StatusForbidden {
		t.Fatalf("convidado ve a malha: %d", code)
	}
	for _, bad := range [][2]string{{meshGuest, meshOffice}, {meshOffice, meshOffice}} {
		if code, _ := send(bad[0], bad[1]); code != http.StatusFailedDependency {
			t.Fatalf("%v devia ser recusado: %d", bad, code)
		}
	}
	if got, err := listReceived(context.Background(), db); err != nil || len(got) != 0 {
		t.Fatalf("nada devia ficar na caixa deste computador: %+v %v", got, err)
	}
}

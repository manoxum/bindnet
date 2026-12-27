package peers

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"bindnet/backend/internal/blobstore"
	"bindnet/backend/internal/files/peers/channel"
	"bindnet/backend/internal/files/peers/mailbox"
	"bindnet/backend/internal/files/storage"
	"bindnet/backend/internal/pairing"
)

// O dono envia a um celular, so esse o ve e descarrega, e o que o celular
// envia fica a espera de aceitacao. BINDNET_TEST_DATABASE_URL_A com as migracoes.
func TestPhoneFiles(t *testing.T) {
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
	const phone, other = "11111111-2222-4333-8444-555555555555", "21111111-2222-4333-8444-555555555555"
	key := strings.Repeat("ab", 32)
	for _, q := range []string{`DELETE FROM mesh_pairings`, `DELETE FROM shared_files`, `DELETE FROM peer_files_in`} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	for i, id := range []string{phone, other} {
		if _, err := db.Exec(`INSERT INTO mesh_pairings (id, role, state, peer_fingerprint, peer_name, shared_key, mobile)
			VALUES ($1::uuid, 'receiver', 'active', $2, 'Pixel', $3, true)`, id, strings.Repeat(strconv.Itoa(i), 16), key); err != nil {
			t.Fatal(err)
		}
	}
	svc := storage.NewService(db, blobstore.New(t.TempDir()))
	peers := NewPeers(svc, pairing.NewService(db, "", nil))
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
		return w.Code, w.Body.String()
	}
	list := func(id string) []mailbox.PhoneFile {
		code, body := call(id, "GET", "shared", "", nil, "")
		var out struct{ Files []mailbox.PhoneFile }
		if code != 200 || json.Unmarshal([]byte(body), &out) != nil {
			t.Fatalf("lista = %d %s", code, body)
		}
		return out.Files
	}

	upload := httptest.NewRequest("POST", "/?name=nota.txt", strings.NewReader("ola"))
	upload.SetPathValue("pid", phone)
	file, err := peers.upload(upload)
	if err != nil {
		t.Fatal(err)
	}
	if got := list(phone); len(got) != 1 || !got[0].Sent || got[0].Fetched || got[0].ShareToken != "" {
		t.Fatalf("lista do celular = %+v", got)
	}
	if got := list(other); len(got) != 0 {
		t.Fatalf("outro celular ve %+v", got)
	}
	if code, _ := call(other, "GET", "shared/"+file.ID, "", nil, ""); code != http.StatusNotFound {
		t.Fatalf("outro celular descarrega = %d", code)
	}
	if code, body := call(phone, "GET", "shared/"+file.ID, "", nil, ""); code != 200 || body != "ola" {
		t.Fatalf("descarregar = %d %q", code, body)
	}
	if got := list(phone); !got[0].Fetched {
		t.Fatal("devia ficar marcado como recebido")
	}
	if err := peers.Send(ctx, phone, file); err != nil || list(phone)[0].Fetched {
		t.Fatalf("reenviar devia voltar a ser novo: %v", err)
	}

	sum := sha256.Sum256([]byte("foto"))
	query := "?" + url.Values{"name": {"férias 1.jpg"}, "size": {"4"}}.Encode()
	if code, body := call(phone, "PUT", "inbox", query, channel.Canonical("férias 1.jpg", 4, hex.EncodeToString(sum[:]), ""), "foto"); code != 200 {
		t.Fatalf("enviar = %d %s", code, body)
	}
	got, err := mailbox.ListReceived(ctx, db)
	if err != nil || len(got) != 1 || got[0].State != mailbox.InboxPending || got[0].PeerName != "Pixel" {
		t.Fatalf("caixa = %+v %v", got, err)
	}
	blob, err := svc.Blobs.Open(storage.Bucket, got[0].ObjectKey)
	if err != nil {
		t.Fatal(err)
	}
	defer blob.Close()
	if data, _ := io.ReadAll(blob); string(data) != "foto" {
		t.Fatalf("conteudo = %q", data)
	}
}

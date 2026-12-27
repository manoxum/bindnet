package peers

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"bindnet/backend/internal/files/peers/channel"
	"bindnet/backend/internal/pairing"
)

const (
	meshPhone  = "11111111-2222-4333-8444-555555555555"
	meshTablet = "21111111-2222-4333-8444-555555555555"
	meshGuest  = "31111111-2222-4333-8444-555555555555"
	meshOffice = "41111111-2222-4333-8444-555555555555"
)

// fakeOffice e o outro computador: tem um celular a mostra e partilha um
// ficheiro. delivered fica com o ultimo envio que recebeu.
func fakeOffice(key string, delivered *string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
			want := pairing.Sign(key, "PUT", "/api/mesh/pairing/"+meshOffice+"/files/inbox", ts, channel.Canonical(q.Get("name"), int64(len(data)), hex.EncodeToString(sum[:]), q.Get("to")))
			if want != r.Header.Get(pairing.HeaderSignature) {
				http.Error(w, "assinatura", http.StatusUnauthorized)
				return
			}
			*delivered = q.Get("to") + "/" + q.Get("name") + "/" + string(data)
		default:
			http.NotFound(w, r)
		}
	}))
}

// seedMesh limpa a base e emparelha os quatro nos do ensaio.
func seedMesh(t *testing.T, db *sql.DB, key string) {
	t.Helper()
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
}

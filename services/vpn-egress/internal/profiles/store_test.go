package profiles

import (
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type resolver []netip.Addr

func (r resolver) LookupNetIP(context.Context, string, string) ([]netip.Addr, error) { return r, nil }
func profile(t *testing.T) string {
	key, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	cert := &x509.Certificate{SerialNumber: big.NewInt(1)}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	// Credential-based profiles need only their CA, no fake client key/certificate.
	return "client\ndev tun\nproto udp\nremote vpn.example 1194\n<ca>\n" + string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})) + "</ca>\n"
}
func TestUploadPreservesPrivateCredentialsAndOnlyListsMetadata(t *testing.T) {
	dir := t.TempDir()
	store := New(dir)
	input := Upload{Name: "My profile", Country: "us", Profile: profile(t), Username: "account", Password: "private-password"}
	metadata, err := store.Import(context.Background(), input, resolver{netip.MustParseAddr("8.8.8.8")})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := New(dir).List()
	if err != nil || len(rows) != 1 || rows[0].Country != "US" || !rows[0].HasCredentials {
		t.Fatal(rows, err)
	}
	data, _ := json.Marshal(rows)
	if strings.Contains(string(data), input.Password) || strings.Contains(string(data), "remote") {
		t.Fatal("profile secrets disclosed")
	}
	info, err := os.Stat(filepath.Join(dir, metadata.ID+".json"))
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("profile is not private", err)
	}
	servers, err := New(dir).Servers()
	if err != nil || len(servers) != 1 || servers[0].Password != input.Password || !strings.Contains(servers[0].Profile, "remote 8.8.8.8 1194") {
		t.Fatal("profile not pinned/preserved", err)
	}
	if err := store.Delete(metadata.ID); err != nil {
		t.Fatal(err)
	}
	if rows, _ := store.List(); len(rows) != 0 {
		t.Fatal("deleted upload still listed")
	}
	if err := store.Delete("../profiles/legacy"); err == nil {
		t.Fatal("traversal accepted")
	}
}
func TestUploadRejectsScriptsMixedDNSAndCredentialInjection(t *testing.T) {
	raw := profile(t)
	for _, input := range []Upload{{Name: "Bad", Profile: raw + "up /bin/sh\n"}, {Name: "Bad", Profile: raw, Username: "a\nb", Password: "p"}, {Name: "Bad", Country: "Europe", Profile: raw}} {
		if _, err := New(t.TempDir()).Import(context.Background(), input, resolver{netip.MustParseAddr("8.8.8.8")}); err == nil {
			t.Fatal("unsafe upload accepted")
		}
	}
	if _, err := New(t.TempDir()).Import(context.Background(), Upload{Name: "Bad", Profile: raw}, resolver{netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr("127.0.0.1")}); err == nil {
		t.Fatal("private DNS accepted")
	}
	store := New(t.TempDir())
	if err := os.Symlink("/etc/passwd", filepath.Join(store.dir, "upload-"+strings.Repeat("a", 32)+".json")); err != nil {
		t.Fatal(err)
	}
	if rows, err := store.List(); err != nil || len(rows) != 0 {
		t.Fatal("profile symlink followed")
	}
}

func TestWorkerProfileKeepsSelectedIdentityCredentialsAndSanitization(t *testing.T) {
	raw := strings.Replace(profile(t), "vpn.example", "8.8.8.8", 1)
	server, err := vpngate.LocalProfile(raw)
	if err != nil {
		t.Fatal(err)
	}
	server.ID = "upload-" + strings.Repeat("a", 32)
	server.Username = "private-user"
	server.Password = "private-password"
	server.Country = "US"
	store := New(t.TempDir())
	if err := store.InstallWorker(server); err != nil {
		t.Fatal(err)
	}
	rows, err := store.Servers()
	if err != nil || len(rows) != 1 || rows[0].ID != server.ID || rows[0].Password != server.Password {
		t.Fatal("source selection changed", err)
	}
	server.Profile += "up /bin/sh\n"
	if err := store.InstallWorker(server); err == nil {
		t.Fatal("unsafe worker profile accepted")
	}
}

func TestRecordTestAndRemoveExpired(t *testing.T) {
	store := New(t.TempDir())
	res := resolver{netip.MustParseAddr("8.8.8.8")}
	now := time.Now()
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	expired, err := store.Import(context.Background(), Upload{Name: "old", Profile: profile(t), ExpiresAt: &past}, res)
	if err != nil {
		t.Fatal(err)
	}
	kept, err := store.Import(context.Background(), Upload{Name: "new", Profile: profile(t), ExpiresAt: &future}, res)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := store.RecordTest(kept.ID, false, "sem resposta", now); err != nil || !ok {
		t.Fatalf("RecordTest = %v, %v", ok, err)
	}
	if ok, _ := store.RecordTest("upload-"+strings.Repeat("0", 32), true, "", now); ok {
		t.Fatal("perfil inexistente não pode gravar teste")
	}
	removed, err := store.RemoveExpired(now)
	if err != nil || len(removed) != 1 || removed[0] != expired.ID {
		t.Fatalf("RemoveExpired = %v, %v", removed, err)
	}
	rows, _ := store.List()
	if len(rows) != 1 || rows[0].ID != kept.ID || rows[0].Test == nil || rows[0].Test.Healthy || rows[0].Test.Error != "sem resposta" {
		t.Fatalf("perfis = %+v", rows)
	}
}

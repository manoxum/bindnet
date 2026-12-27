package local

import (
	"bindnet/vpn-egress/internal/vpngate/relay"
	"bindnet/vpn-egress/internal/vpngate/relaytest"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProviderCredentialsAndEncryptionSurvivePrivateImport(t *testing.T) {
	raw := relaytest.ValidProfile(t) + "cipher AES-256-GCM\nauth SHA256\ndata-ciphers AES-256-GCM:AES-128-GCM\nfast-io\npull\nroute-delay 2\n"
	data, _ := json.Marshal(AccountProfile{Profile: raw, Username: "public-provider-user", Password: "provider-password", Provider: "vpnbook"})
	dir := t.TempDir()
	s, err := ImportAccount(dir, data)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ReadLocal(dir)
	if err != nil || len(rows) != 1 || rows[0].Username != s.Username || rows[0].Password != s.Password || !strings.Contains(rows[0].Profile, "auth SHA256") || !strings.Contains(rows[0].Profile, "cipher AES-256-GCM") {
		t.Fatal("provider profile changed", err)
	}
	info, err := os.Stat(filepath.Join(dir, s.ID+".json"))
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("private account file permissions", err)
	}
	for _, a := range []AccountProfile{
		{Profile: raw, Username: "injected\nuser", Password: "p"},
		{Profile: raw + "up /bin/sh\n", Username: "u", Password: "p"},
		{Profile: raw + "auth invalid-command\n", Username: "u", Password: "p"},
	} {
		b, _ := json.Marshal(a)
		if _, err := Account(b); err == nil {
			t.Fatal("unsafe provider account accepted")
		}
	}
}

func TestRenewManagedAccountKeepsIdentityAndDoesNotTouchOtherProviders(t *testing.T) {
	dir := t.TempDir()
	raw := relaytest.ValidProfile(t)
	original, _ := json.Marshal(AccountProfile{Profile: raw, Username: "vpnbook", Password: "old", Provider: "vpnbook"})
	saved, err := ImportAccount(dir, original)
	if err != nil {
		t.Fatal(err)
	}
	fresh := saved
	fresh.Password = "renewed"
	fresh.ID = "feed-identity"
	if err := RefreshAccounts(dir, []relay.Server{fresh}); err != nil {
		t.Fatal(err)
	}
	rows, err := ReadLocal(dir)
	if err != nil || len(rows) != 1 || rows[0].Password != "renewed" || rows[0].ID != saved.ID {
		t.Fatal("managed credentials not renewed without changing identity", err)
	}
	fresh.Provider, fresh.Password = "other-provider", "unexpected"
	if err := RefreshAccounts(dir, []relay.Server{fresh}); err != nil {
		t.Fatal(err)
	}
	rows, _ = ReadLocal(dir)
	if rows[0].Password != "renewed" {
		t.Fatal("unrelated provider overwrote account")
	}
}

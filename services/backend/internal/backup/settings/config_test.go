package settings

import (
	"testing"
)

func TestMergeKeepsSecretsAndValidates(t *testing.T) {
	current := Config{IntervalHours: 24, KeepCount: 7, Passphrase: "frase-antiga-longa", WebDAVPassword: "s", GDriveClientID: "id", GDriveRefreshToken: "r"}
	base := PublicConfig{IntervalHours: 24, KeepCount: 7, GDriveClientID: "id"}
	next, err := Merge(current, base)
	if err != nil || next.Passphrase != current.Passphrase || next.WebDAVPassword != "s" || next.GDriveRefreshToken != "r" {
		t.Fatalf("merge = %+v, %v", next, err)
	}
	changed := base
	changed.GDriveClientID = "outro"
	if next, _ := Merge(current, changed); next.GDriveRefreshToken != "" {
		t.Fatal("trocar o client ID desliga a conta")
	}
	for _, bad := range []PublicConfig{{IntervalHours: 0, KeepCount: 7}, {IntervalHours: 24, KeepCount: 7, Passphrase: "curta"}, {IntervalHours: 24, KeepCount: 7, WebDAVURL: "ftp://x"}} {
		if _, err := Merge(current, bad); err == nil {
			t.Errorf("esperava erro para %+v", bad)
		}
	}
	if _, err := Merge(Config{}, PublicConfig{IntervalHours: 24, KeepCount: 7, ScheduleEnabled: true}); err == nil {
		t.Fatal("agendar sem frase-passe deve falhar")
	}
	if (Config{Passphrase: "x", WebDAVPassword: "y"}).Public().Passphrase != "" {
		t.Fatal("segredos nunca vao para o painel")
	}
}

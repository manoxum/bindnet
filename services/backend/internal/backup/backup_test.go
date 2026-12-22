package backup

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSealOpenRoundTrip(t *testing.T) {
	snap := Snapshot{Format: 1, CreatedAt: time.Unix(0, 0).UTC(), Schema: "20261222", Tables: map[string]json.RawMessage{"ca": json.RawMessage(`[{"id":"x"}]`)}}
	data, err := Seal("frase-passe-longa", snap)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"id":"x"`) {
		t.Fatal("conteudo nao pode ir em claro")
	}
	got, err := Open("frase-passe-longa", data)
	if err != nil || got.Schema != snap.Schema || string(got.Tables["ca"]) != `[{"id":"x"}]` {
		t.Fatalf("Open = %+v, %v", got, err)
	}
	if _, err := Open("frase-passe-errada", data); !errors.Is(err, ErrPassphrase) {
		t.Fatalf("frase errada deve falhar: %v", err)
	}
	tampered := strings.Replace(string(data), `"iterations":600000`, `"iterations":600001`, 1)
	if _, err := Open("frase-passe-longa", []byte(tampered)); err == nil {
		t.Fatal("cabecalho alterado deve falhar")
	}
	if _, err := Seal("curta", snap); err == nil {
		t.Fatal("frase curta deve ser recusada")
	}
}

func TestTablesListHasNoDuplicates(t *testing.T) {
	seen := map[string]bool{}
	for _, tb := range tables {
		if seen[tb.name] || strings.ContainsAny(tb.name, " ;\"'") {
			t.Fatalf("tabela invalida ou repetida: %s", tb.name)
		}
		seen[tb.name] = true
	}
}

func TestRegisterRoutesHasNoConflicts(t *testing.T) {
	RegisterRoutes(http.NewServeMux(), nil, &Service{}, nil)
}

func TestMergeKeepsSecretsAndValidates(t *testing.T) {
	current := Config{IntervalHours: 24, KeepCount: 7, Passphrase: "frase-antiga-longa", WebDAVPassword: "s", GDriveClientID: "id", GDriveRefreshToken: "r"}
	base := PublicConfig{IntervalHours: 24, KeepCount: 7, GDriveClientID: "id"}
	next, err := merge(current, base)
	if err != nil || next.Passphrase != current.Passphrase || next.WebDAVPassword != "s" || next.GDriveRefreshToken != "r" {
		t.Fatalf("merge = %+v, %v", next, err)
	}
	changed := base
	changed.GDriveClientID = "outro"
	if next, _ := merge(current, changed); next.GDriveRefreshToken != "" {
		t.Fatal("trocar o client ID desliga a conta")
	}
	for _, bad := range []PublicConfig{{IntervalHours: 0, KeepCount: 7}, {IntervalHours: 24, KeepCount: 7, Passphrase: "curta"}, {IntervalHours: 24, KeepCount: 7, WebDAVURL: "ftp://x"}} {
		if _, err := merge(current, bad); err == nil {
			t.Errorf("esperava erro para %+v", bad)
		}
	}
	if _, err := merge(Config{}, PublicConfig{IntervalHours: 24, KeepCount: 7, ScheduleEnabled: true}); err == nil {
		t.Fatal("agendar sem frase-passe deve falhar")
	}
	if (Config{Passphrase: "x", WebDAVPassword: "y"}).Public().Passphrase != "" {
		t.Fatal("segredos nunca vao para o painel")
	}
}

// O painel envia a frase-passe com encodeURIComponent no cabecalho; uma
// frase com acentos tem de abrir a copia cifrada com a mesma frase em UTF-8.
func TestAccentedPassphraseThroughHeaderEncoding(t *testing.T) {
	plain := "maçã-verde-2026€"
	data, err := Seal(plain, Snapshot{Format: 1, Tables: map[string]json.RawMessage{}})
	if err != nil {
		t.Fatal(err)
	}
	fromBrowser := "ma%C3%A7%C3%A3-verde-2026%E2%82%AC" // encodeURIComponent(plain)
	decoded, err := url.PathUnescape(fromBrowser)
	if err != nil || decoded != plain {
		t.Fatalf("decode = %q, %v", decoded, err)
	}
	if _, err := Open(decoded, data); err != nil {
		t.Fatalf("Open com frase acentuada: %v", err)
	}
}

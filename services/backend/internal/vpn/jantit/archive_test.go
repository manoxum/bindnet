package jantit

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

func makeArchive(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for name, raw := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = entry.Write([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
func TestProfilesKeepOneRemoteAndPreferUDP(t *testing.T) {
	raw := "client\nremote hu1.vpnjantit.com 1194\nremote 1.1.1.1 1194\n<ca>\nremote inside certificate\n</ca>\nup /evil/script\n"
	data := makeArchive(t, map[string]string{"../../hu1-tcp-1194.ovpn": raw, "root/hu1-udp-1194.ovpn": raw})
	rows, err := Profiles(data)
	if err != nil || len(rows) != 2 || rows[0].Name != "hu1-udp-1194.ovpn" {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
	if strings.Contains(rows[0].Raw, "remote 1.1.1.1") || !strings.Contains(rows[0].Raw, "remote inside certificate") || !strings.Contains(rows[0].Raw, "up /evil/script") {
		t.Fatal("must keep first remote, inline blocks and untrusted directives for the existing validator to reject")
	}
}
func TestProfilesRejectInvalidAndExcessiveArchives(t *testing.T) {
	for _, data := range [][]byte{[]byte("not zip"), makeArchive(t, map[string]string{"x.txt": "not profile"}), makeArchive(t, map[string]string{"x.ovpn": "client"}), makeArchive(t, map[string]string{"x.ovpn": strings.Repeat("x", 129<<10)})} {
		if _, err := Profiles(data); err == nil {
			t.Fatal("accepted invalid archive")
		}
	}
}

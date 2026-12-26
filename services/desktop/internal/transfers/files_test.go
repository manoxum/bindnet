package transfers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSafeName(t *testing.T) {
	for given, want := range map[string]string{
		"../../etc/passwd": "passwd", `C:\x\a.txt`: "a.txt", ".bashrc": "bashrc", "": "ficheiro", "..": "ficheiro",
		"a\x00b\n.txt": "ab.txt", "con.txt": "_con.txt", `a:b?.pdf`: "a_b_.pdf", "fim. ": "fim", strings.Repeat("é", 200) + ".pdf": strings.Repeat("é", 90) + ".pdf",
	} {
		if got := SafeName(given); got != want {
			t.Errorf("SafeName(%q) = %q, queria %q", given, got, want)
		}
	}
}

func TestReserveNeverReplaces(t *testing.T) {
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "a.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	file, path, err := reserve(folder, "a.txt")
	if err != nil || filepath.Base(path) != "a (1).txt" {
		t.Fatalf("%s %v", path, err)
	}
	file.Close()
}

func TestShareLink(t *testing.T) {
	if got := shareLink("https://admin.bindnet.local.com", "t"); got != "http://bindnet.local.com/api/files/s/t" {
		t.Error(got)
	}
	if got := shareLink("http://10.0.0.1:9090", "t"); got != "http://10.0.0.1:9090/api/files/s/t" {
		t.Error(got)
	}
}

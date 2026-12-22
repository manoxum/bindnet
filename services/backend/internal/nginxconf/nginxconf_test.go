package nginxconf

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadSiteFollowsAbsoluteNginxLinks(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"sites-available", "sites-enabled"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "sites-available", "a.local.com"), []byte("server_name a.local.com;"), 0644); err != nil {
		t.Fatal(err)
	}
	absolute := filepath.Join(root, "sites-enabled", "a.local.com")
	if err := os.Symlink("/etc/nginx/sites-available/a.local.com", absolute); err != nil {
		t.Fatal(err)
	}
	data, err := ReadSite(root, absolute)
	if err != nil || string(data) != "server_name a.local.com;" {
		t.Fatalf("ReadSite = %q, %v", data, err)
	}

	broken := filepath.Join(root, "sites-enabled", "gone")
	if err := os.Symlink("/etc/nginx/sites-available/gone", broken); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadSite(root, broken); !os.IsNotExist(err) {
		t.Fatalf("link partido devia dar IsNotExist, veio %v", err)
	}
}

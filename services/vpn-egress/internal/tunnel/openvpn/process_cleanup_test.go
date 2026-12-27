package openvpn

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestStoppedNativeProcessRemovesEphemeralProfileAndCredentials(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "native")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"client.ovpn", "auth"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("private fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	p := &Process{cmd: cmd, Done: make(chan error, 1), directory: dir}
	go func() { p.Done <- cmd.Wait() }()
	p.Stop()
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("temporary native secrets remained after shutdown", err)
	}
}

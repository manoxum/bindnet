package networkmanager

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// O nmcli falso valida a configuracao no instante do reload, sem tocar
// no NetworkManager ou no radio real da maquina.
func TestManageWifiInterfaceLifecycle(t *testing.T) {
	cases := []struct {
		name       string
		concurrent bool
		failure    string
		wantError  bool
		wantManage bool
	}{
		{name: "preserva estacao e reserva AP antes do reload", concurrent: true, wantManage: true},
		{name: "stop remove reserva e devolve placa", wantManage: true},
		{name: "reload falha e impede start", concurrent: true, failure: "reload", wantError: true},
		{name: "placa ausente impede start", concurrent: true, failure: "missing", wantError: true, wantManage: true},
		{name: "placa ausente tolerada no stop", failure: "missing", wantManage: true},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			dropin := filepath.Join(dir, "hotspot.conf")
			calls := filepath.Join(dir, "calls")
			if err := os.WriteFile(dropin, []byte("[keyfile]\nunmanaged-devices=interface-name:wlan0;interface-name:ap0\n"), 0644); err != nil {
				t.Fatal(err)
			}
			script := `#!/bin/sh
set -eu
printf '%s\n' "$*" >> "$NM_TEST_CALLS"
if [ "$*" = 'general reload conf' ]; then
  if [ "$NM_TEST_RESERVED" = true ]; then
    content=$(/bin/cat "$NM_TEST_DROPIN")
    [ "$content" = '[keyfile]
unmanaged-devices=interface-name:ap0' ] || exit 40
  else
    [ ! -e "$NM_TEST_DROPIN" ] || exit 41
  fi
  [ "$NM_TEST_FAILURE" != reload ] || exit 42
elif [ "$*" = 'device set wlan0 managed yes' ]; then
  if [ "$NM_TEST_FAILURE" = missing ]; then
    printf "Error: Device 'wlan0' not found.\n"
    exit 43
  fi
else
  exit 44
fi
`
			if err := os.WriteFile(filepath.Join(dir, "nmcli"), []byte(script), 0755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir)
			t.Setenv("NM_TEST_CALLS", calls)
			t.Setenv("NM_TEST_DROPIN", dropin)
			t.Setenv("NM_TEST_FAILURE", test.failure)
			reserved := "false"
			if test.concurrent {
				reserved = "true"
			}
			t.Setenv("NM_TEST_RESERVED", reserved)
			err := manageWifiInterface("wlan0", dropin, test.concurrent)
			if (err != nil) != test.wantError {
				t.Fatalf("erro = %v, esperado erro = %v", err, test.wantError)
			}
			output, err := os.ReadFile(calls)
			if err != nil {
				t.Fatal(err)
			}
			want := "general reload conf\n"
			if test.wantManage {
				want += "device set wlan0 managed yes\n"
			}
			if string(output) != want {
				t.Fatalf("chamadas = %q, esperado %q", output, want)
			}
			t.Setenv("NM_TEST_RESERVED", "false")
			t.Setenv("NM_TEST_FAILURE", "")
			for range 2 {
				if err := manageWifiInterface("wlan0", dropin, false); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestManageWifiInterfaceWriteFailure(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	err := manageWifiInterface("wlan0", filepath.Join(t.TempDir(), "missing", "hotspot.conf"), true)
	if err == nil || !strings.Contains(err.Error(), "falha ao reservar ap0") {
		t.Fatalf("esperada falha de escrita antes de chamar nmcli: %v", err)
	}
}

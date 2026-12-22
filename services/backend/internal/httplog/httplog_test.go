package httplog

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeReload struct{ fail bool }

func (f fakeReload) Reload(context.Context) error {
	if f.fail {
		return errors.New("nginx -t falhou")
	}
	return nil
}

func TestEnableWritesConfAndRollsBack(t *testing.T) {
	root := t.TempDir()
	svc := NewService(root, fakeReload{})
	if err := svc.SetEnabled(context.Background(), true); err != nil || !svc.Enabled() {
		t.Fatalf("enable: %v", err)
	}
	conf, _ := os.ReadFile(filepath.Join(root, confName))
	if !strings.Contains(string(conf), "escape=json") || !strings.Contains(string(conf), nginxLogPath) {
		t.Fatalf("conf inesperada: %s", conf)
	}
	if err := svc.SetEnabled(context.Background(), false); err != nil || svc.Enabled() {
		t.Fatalf("disable: %v", err)
	}
	broken := NewService(t.TempDir(), fakeReload{fail: true})
	if err := broken.SetEnabled(context.Background(), true); err == nil || broken.Enabled() {
		t.Fatal("nginx recusando deve desfazer")
	}
}

func TestReadParsesFiltersAndAdvancesCursor(t *testing.T) {
	root := t.TempDir()
	svc := NewService(root, fakeReload{})
	_ = os.MkdirAll(filepath.Join(root, logDir), 0o755)
	lines := `{"t":"2026-12-22T10:00:00+00:00","c":"10.0.0.5","sch":"https","h":"app.local","m":"GET","u":"/api/x?y=1","s":"200","b":"512","rt":"0.012","ut":"0.010","up":"10.91.0.20:3000","r":"","a":"curl"}
{"t":"2026-12-22T10:00:01+00:00","c":"10.0.0.5","sch":"https","h":"app.local","m":"POST","u":"/login","s":"502","b":"0","rt":"0.5","ut":"0.2, 0.3","up":"10.0.0.1:80, 10.0.0.2:80","r":"","a":"curl"}
{"t":"incompleta`
	_ = os.WriteFile(svc.logPath(), []byte(lines), 0o644)
	all, cursor, err := svc.Read(0, Filter{}, 100)
	if err != nil || len(all) != 2 {
		t.Fatalf("Read = %d, %v", len(all), err)
	}
	if all[1].Upstream != "10.0.0.2:80" || all[1].UpstreamMs != 300 || all[0].DurationMs != 12 || all[0].Bytes != 512 {
		t.Fatalf("parse: %+v", all)
	}
	errs, _, _ := svc.Read(0, Filter{Status: "err"}, 100)
	if len(errs) != 1 || errs[0].Status != 502 {
		t.Fatalf("filtro err: %+v", errs)
	}
	again, _, _ := svc.Read(cursor, Filter{}, 100)
	if len(again) != 0 {
		t.Fatal("cursor deve avancar so ate a ultima linha completa")
	}
	if fresh, _, _ := svc.Read(1<<40, Filter{}, 100); len(fresh) != 2 {
		t.Fatal("cursor alem do fim (ficheiro truncado) recomeca")
	}
}

func TestRegisterRoutesHasNoConflicts(t *testing.T) {
	RegisterRoutes(http.NewServeMux(), nil, NewService(t.TempDir(), fakeReload{}), nil)
}

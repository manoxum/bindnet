package integrationsites

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAvailabilityAndReplace(t *testing.T) {
	ctx := context.Background()
	edge, root := newFakeEdge(), t.TempDir()
	for name, content := range map[string]string{
		"manual":    "server { server_name App.local.com www.local.com; }\n",
		"desligado": "server { server_name livre.local.com; }\n",
	} {
		edge.files[name] = content
		edge.enabled[name] = name == "manual"
	}
	edge.files["painel-app"] = "# bindnet-app: kaxafirme\nserver { server_name kaxafirme.local.com; }\n"
	edge.files["tunel"] = "# Gerado pelo Bindnet: tunel\nserver { server_name tunel.local.com; }\n"
	edge.enabled["painel-app"], edge.enabled["tunel"] = true, true
	_ = os.MkdirAll(filepath.Join(root, "conf.d"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "conf.d", "x.conf"), []byte("server {\n  server_name conf.local.com;\n}\n"), 0o644)
	svc := &Service{edge: edge, root: root}

	checks, err := svc.Availability(ctx, "t", "", []string{
		"app.local.com", "livre.local.com", "kaxafirme.local.com", "tunel.local.com", "conf.local.com", "bindnet.local.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if c := checks[0]; c.Available || len(c.Sites) != 1 || !c.Sites[0].Replaceable || len(c.Sites[0].ServerNames) != 2 {
		t.Fatalf("site manual: %+v", c)
	}
	if !checks[1].Available {
		t.Fatalf("um site desativado não ocupa o domínio: %+v", checks[1])
	}
	for i, reason := range map[int]string{2: blockedApp, 3: blockedBindnet, 4: blockedConfig} {
		if c := checks[i]; c.Available || c.Sites[0].Replaceable || c.Sites[0].Reason != reason {
			t.Errorf("%s devia estar protegido (%s): %+v", c.Domain, reason, c)
		}
	}
	if checks[5].Available || !checks[5].Reserved {
		t.Fatalf("domínio do painel: %+v", checks[5])
	}

	if names, err := svc.sitesToReplace(ctx, "t", "kxf-a", nil, []string{"app.local.com"}, []string{"manual", "alheio"}); err != nil || len(names) != 1 || names[0] != "manual" {
		t.Fatalf("só os sites em conflito são desativados: %v %v", names, err)
	}
	for _, domains := range [][]string{{"kaxafirme.local.com"}, {"conf.local.com"}} {
		if _, err := svc.sitesToReplace(ctx, "t", "kxf-a", nil, domains, []string{"painel-app", "conf.d/x.conf"}); !errors.Is(err, ErrConflict) {
			t.Fatalf("%v é protegido mesmo com confirmação: %v", domains, err)
		}
	}

	_, err = svc.sitesToReplace(ctx, "t", "kxf-a", nil, []string{"app.local.com"}, nil)
	w := httptest.NewRecorder()
	respond(w, nil, err, statusFor(err))
	var body struct{ Conflicts []Availability }
	if json.Unmarshal(w.Body.Bytes(), &body) != nil || w.Code != 409 || len(body.Conflicts) != 1 || body.Conflicts[0].Sites[0].Name != "manual" {
		t.Fatalf("o 409 deve dizer que site ocupa o domínio: %d %s", w.Code, strings.TrimSpace(w.Body.String()))
	}
}

package edge

import "testing"

func TestParseApp(t *testing.T) {
	c := inspected{Name: "/kaxafirme-frontend-1"}
	c.Config.Labels = map[string]string{"io.bindnet.app": "kaxafirme", "io.bindnet.app.pair": "/api/integrations/bindnet/auto-pair"}
	app, ok := parseApp(c)
	if !ok || app.Port != "80" || app.Subdomain != "kaxafirme" || app.Container != "kaxafirme-frontend-1" {
		t.Fatalf("app inesperada: %+v %v", app, ok)
	}
	for _, bad := range []map[string]string{
		{"io.bindnet.app": "Kaxa Firme"},
		{"io.bindnet.app": "kxf", "io.bindnet.app.port": "80;rm"},
		{"io.bindnet.app": "kxf", "io.bindnet.app.pair": "http://evil"},
		{"io.bindnet.app": "kxf", "io.bindnet.app.subdomain": "a.b"},
	} {
		c.Config.Labels = bad
		if _, ok := parseApp(c); ok {
			t.Fatalf("etiquetas invalidas aceites: %v", bad)
		}
	}

	legacy := inspected{Name: "/kaxafirme-frontend-1"}
	legacy.Config.Image = "brainsoftstp/private:kaxafirme-frontend-main-v1"
	legacy.Config.Labels = map[string]string{"com.docker.compose.service": "frontend"}
	if app, ok := parseApp(legacy); !ok || app.App != "kaxafirme" || app.Pair == "" {
		t.Fatalf("KaxaFirme antigo nao reconhecido: %+v", app)
	}
}

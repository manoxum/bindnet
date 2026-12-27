package publishing

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"bindnet/backend/internal/nginxsites"
)

type fakeEdge struct {
	files   map[string]string
	enabled map[string]bool
	refuse  bool
	reloads int
}

func newFakeEdge() *fakeEdge {
	return &fakeEdge{files: map[string]string{}, enabled: map[string]bool{}}
}

var serverNamePattern = regexp.MustCompile(`server_name\s+([^;]+);`)

func serverNames(content string) []string {
	var out []string
	for _, m := range serverNamePattern.FindAllStringSubmatch(content, -1) {
		out = append(out, strings.Fields(m[1])...)
	}
	return out
}

func (f *fakeEdge) List() ([]nginxsites.Site, error) {
	var out []nginxsites.Site
	for name, content := range f.files {
		out = append(out, nginxsites.Site{Name: name, Enabled: f.enabled[name], ServerNames: serverNames(content), ManagedBy: nginxsites.ManagedBy(content)})
	}
	return out, nil
}

func (f *fakeEdge) Read(name string) (string, error) {
	if c, ok := f.files[name]; ok {
		return c, nil
	}
	return "", nginxsites.ErrNotFound
}

func (f *fakeEdge) Save(_ context.Context, name, content string, enable bool) error {
	if f.refuse {
		return errors.New("nginx -t falhou")
	}
	f.files[name] = content
	if enable {
		f.enabled[name] = true
	}
	return nil
}

func (f *fakeEdge) SetEnabled(_ context.Context, name string, enabled bool) error {
	if _, ok := f.files[name]; !ok {
		return nginxsites.ErrNotFound
	}
	f.enabled[name] = enabled
	return nil
}

func (f *fakeEdge) Delete(_ context.Context, name string) error {
	delete(f.files, name)
	delete(f.enabled, name)
	return nil
}

func (f *fakeEdge) Reload(context.Context) error { f.reloads++; return nil }

type fakeCerts struct{ issued, removed []string }

func (f *fakeCerts) Ensure(_ context.Context, name string, _ []string) (string, string, bool, error) {
	f.issued = append(f.issued, name)
	return "/etc/nginx/ssl/" + name + "/server.crt", "/etc/nginx/ssl/" + name + "/server.key", true, nil
}

func (f *fakeCerts) Remove(_ context.Context, name string) error {
	f.removed = append(f.removed, name)
	return nil
}

package files

import (
	"net/http"
	"testing"
)

func TestCleanName(t *testing.T) {
	cases := map[string]string{"../../etc/passwd": "passwd", "C:\\fotos\\a.jpg": "a.jpg", "..": "", "ok\x00.txt": "ok.txt"}
	for in, want := range cases {
		if got := cleanName(in); got != want {
			t.Errorf("cleanName(%q) = %q, want %q", in, got, want)
		}
	}
}

// RegisterRoutes nao pode entrar em panico por padroes sobrepostos no
// ServeMux (ex.: /api/files/{id}/download contra /api/files/s/{token}).
func TestRegisterRoutesHasNoConflicts(t *testing.T) {
	RegisterRoutes(http.NewServeMux(), nil, &Service{}, nil)
}

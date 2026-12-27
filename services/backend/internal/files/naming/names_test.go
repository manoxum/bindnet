package naming

import "testing"

func TestCleanName(t *testing.T) {
	cases := map[string]string{"../../etc/passwd": "passwd", "C:\\fotos\\a.jpg": "a.jpg", "..": "", "ok\x00.txt": "ok.txt"}
	for in, want := range cases {
		if got := CleanName(in); got != want {
			t.Errorf("cleanName(%q) = %q, want %q", in, got, want)
		}
	}
}

package settings

import "testing"

func TestParseMeshMode(t *testing.T) {
	cases := map[string]MeshMode{
		"":        {Send: true, Receive: true},
		"lixo":    {Send: true, Receive: true},
		"both":    {Send: true, Receive: true},
		"receive": {Receive: true},
		"send":    {Send: true},
		"off":     {},
	}
	for value, want := range cases {
		if got := parseMeshMode(value); got != want {
			t.Errorf("%q: %+v, esperado %+v", value, got, want)
		}
	}
}

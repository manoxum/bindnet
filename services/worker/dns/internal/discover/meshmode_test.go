package discover

import "testing"

func TestParseMeshMode(t *testing.T) {
	cases := map[string]meshMode{
		"":        {send: true, receive: true},
		"lixo":    {send: true, receive: true},
		"both":    {send: true, receive: true},
		"receive": {receive: true},
		"send":    {send: true},
		"off":     {},
	}
	for value, want := range cases {
		if got := parseMeshMode(value); got != want {
			t.Errorf("%q: %+v, esperado %+v", value, got, want)
		}
	}
}

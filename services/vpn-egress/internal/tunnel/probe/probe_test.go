package probe

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestHealthProbeRequiresPublicExitAndSuccessfulHTTP(t *testing.T) {
	for _, test := range []struct {
		body   string
		status int
		valid  bool
	}{{"fl=foo\nip=8.8.8.8\n", 200, true}, {"ip=127.0.0.1\n", 200, false}, {"<html>challenge</html>", 200, false}, {"ip=8.8.8.8", 403, false}} {
		_, err := traceIP(&http.Response{StatusCode: test.status, Body: io.NopCloser(strings.NewReader(test.body))})
		if (err == nil) != test.valid {
			t.Fatal(test, err)
		}
	}
}

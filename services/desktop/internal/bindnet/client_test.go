package bindnet

import (
	"strings"
	"testing"
)

func TestExplainGateway(t *testing.T) {
	if got := explain(502, "<html>502</html>", false); !strings.Contains(got, "reiniciar") {
		t.Fatalf("502 do nginx: %q", got)
	}
	// O backend também responde 502 com a sua própria explicação: mantém-se.
	if got := explain(502, "o worker não respondeu", false); got != "o worker não respondeu" {
		t.Fatalf("502 do backend: %q", got)
	}
}

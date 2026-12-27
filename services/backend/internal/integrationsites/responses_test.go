package integrationsites

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"bindnet/backend/internal/integrationsites/publishing"
)

func TestConflictResponse(t *testing.T) {
	var err error = &publishing.ConflictError{Domains: []publishing.Availability{{Domain: "app.local.com", Sites: []publishing.ConflictSite{{Name: "manual", ServerNames: []string{"app.local.com"}, Replaceable: true}}}}}
	w := httptest.NewRecorder()
	respond(w, nil, err, statusFor(err))
	var body struct{ Conflicts []publishing.Availability }
	if json.Unmarshal(w.Body.Bytes(), &body) != nil || w.Code != 409 || len(body.Conflicts) != 1 || body.Conflicts[0].Sites[0].Name != "manual" {
		t.Fatalf("o 409 deve dizer que site ocupa o domínio: %d %s", w.Code, strings.TrimSpace(w.Body.String()))
	}
}

package zonecheck

import (
	"testing"
)

func TestCheckDomainsAndSuggestion(t *testing.T) {
	checks := CheckDomains([]string{"app.loja.local.com", "*.loja.local.com", "api.costa.bnet", "exemplo.org"}, []string{"local.com", "local"}, []string{"bnet"})
	if !checks[0].Local || checks[0].Zone != "local.com" || !checks[1].Local || !checks[2].Local || checks[3].Local {
		t.Fatalf("checks = %+v", checks)
	}
	if got := SuggestDomain("Web_App", "Loja", []string{"local", "local.com"}); got != "web-app.loja.local.com" {
		t.Fatalf("sugestão = %s", got)
	}
}

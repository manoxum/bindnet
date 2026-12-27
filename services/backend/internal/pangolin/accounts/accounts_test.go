package accounts

import (
	"net/http/httptest"
	"strings"
	"testing"

	"bindnet/backend/internal/pangolin/pangolintest"
)

func TestAccountsIsolateRemoteIDsAndSecrets(t *testing.T) {
	s := testAccounts(t)
	for _, query := range []string{
		`INSERT INTO pangolin_account_sites(account_id,site_id,name,newt_id,secret) VALUES('other',7,'Outro','other-id','OTHER-PRIVATE')`,
		`INSERT INTO pangolin_account_resources(account_id,resource_id,site_id,local_domain) VALUES('test',12,7,'a.local')`,
		`INSERT INTO pangolin_account_resources(account_id,resource_id,site_id,local_domain) VALUES('other',12,7,'b.local')`,
	} {
		if _, err := s.DB.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	ctx := t.Context()
	a, _ := LoadConfig(ctx, s.DB, "test")
	b, _ := LoadConfig(ctx, s.DB, "other")
	if a.APIKey != "SECRET-A" || b.APIKey != "SECRET-B" {
		t.Fatal("chaves devem estar isoladas por conta")
	}
	siteA, _ := s.LocalSite(ctx, "test", 7)
	siteB, _ := s.LocalSite(ctx, "other", 7)
	if siteA.Secret != "private-secret" || siteB.Secret != "OTHER-PRIVATE" {
		t.Fatal("siteId igual em contas diferentes não pode misturar credenciais")
	}
	domainsA, _ := s.ResourceDomains(ctx, "test")
	domainsB, _ := s.ResourceDomains(ctx, "other")
	if domainsA[12] != "a.local" || domainsB[12] != "b.local" {
		t.Fatal("resourceId igual não pode misturar domínios")
	}
	if ConnectorPath("test", 7) == ConnectorPath("other", 7) {
		t.Fatal("containers precisam de identidades diferentes")
	}
	w := httptest.NewRecorder()
	s.listAccounts(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 200 || strings.Contains(w.Body.String(), "SECRET") {
		t.Fatal("listagem de contas não pode expor chaves")
	}
}

func TestAccountWithConnectorsCannotBeDeleted(t *testing.T) {
	s := testAccounts(t)
	req := httptest.NewRequest("DELETE", "/", nil)
	req.SetPathValue("accountId", "test")
	w := httptest.NewRecorder()
	s.deleteAccount(w, req)
	if w.Code != 409 {
		t.Fatal("conta com sites não pode ser removida")
	}
	if _, err := LoadConfig(req.Context(), s.DB, "test"); err != nil {
		t.Fatal("configuração deve ser preservada")
	}
}

func testAccounts(t *testing.T) *Service {
	t.Helper()
	return New(pangolintest.DB(t), nil, nil, &pangolintest.Audit{})
}

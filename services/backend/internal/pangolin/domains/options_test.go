package domains

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bindnet/backend/internal/pangolin/api"
	"bindnet/backend/internal/pangolin/publication"
)

func TestFreeDomainSelectionUsesOfficialAvailabilityAndRechecks(t *testing.T) {
	checks := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/org/org/domains" {
			_, _ = w.Write([]byte(`{"success":true,"data":{"domains":[],"pagination":{"total":0}}}`))
			return
		}
		if r.URL.Path != "/v1/domain/check-namespace-availability" || r.URL.Query().Get("subdomain") != "minha-app" {
			t.Errorf("rota de disponibilidade incorreta: %s", r.URL)
		}
		checks++
		if checks == 1 {
			_, _ = w.Write([]byte(`{"success":true,"data":{"available":true,"options":[{"fullDomain":"minha-app.hostlocal.app","domainId":"free-domain","domainNamespaceId":"hostlocal.app"}]}}`))
		} else {
			_, _ = w.Write([]byte(`{"success":true,"data":{"available":false,"options":[]}}`))
		}
	}))
	defer server.Close()
	c := api.New(api.Config{APIURL: server.URL, OrgID: "org"})
	options, err := domainOptions(context.Background(), c, "minha-app")
	if err != nil || len(options.Options) != 1 || options.Options[0].DomainID != "free-domain" {
		t.Fatalf("opções da API não preservadas: %v %v", options, err)
	}
	err = ValidateDomain(context.Background(), c, publication.ResourceRequest{Mode: "http", DomainID: "free-domain", Subdomain: "minha-app"})
	if err == nil || !strings.Contains(err.Error(), "não está disponível") || checks != 2 {
		t.Fatal("nome deve ser revalidado antes de criar recurso/site")
	}
}

func TestFreeDomainAcceptsAvailableNamespaceWithoutOwnDomain(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/domains") {
			_, _ = w.Write([]byte(`{"success":true,"data":{"domains":[],"pagination":{"total":0}}}`))
		} else {
			_, _ = w.Write([]byte(`{"success":true,"data":{"available":true,"options":[{"fullDomain":"app.tunneled.to","domainId":"free-domain","domainNamespaceId":"tunneled.to"}]}}`))
		}
	}))
	defer server.Close()
	c := api.New(api.Config{APIURL: server.URL, OrgID: "org"})
	if err := ValidateDomain(context.Background(), c, publication.ResourceRequest{Mode: "http", DomainID: "free-domain", Subdomain: "app"}); err != nil {
		t.Fatal(err)
	}
}

func TestFreeDomain404UsesNamespacesFromExistingResources(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/domain/check-namespace-availability":
			w.WriteHeader(404)
		case "/v1/org/org/domains":
			_, _ = w.Write([]byte(`{"success":true,"data":{"domains":[],"pagination":{"total":"0"}}}`))
		case "/v1/org/org/public-resources":
			_, _ = w.Write([]byte(`{"success":true,"data":{"resources":[{"resourceId":12,"domainId":"shared","fullDomain":"old.hostlocal.app","mode":"http"}],"pagination":{"total":1}}}`))
		case "/v1/public-resource/12":
			_, _ = w.Write([]byte(`{"success":true,"data":{"resourceId":12,"domainId":"shared","fullDomain":"old.hostlocal.app","subdomain":"old","mode":"http"}}`))
		default:
			t.Errorf("rota inesperada: %s", r.URL.Path)
		}
	}))
	defer remote.Close()
	c := api.New(api.Config{APIURL: remote.URL, OrgID: "org"})
	result, err := domainOptions(context.Background(), c, "new")
	if err != nil || len(result.Options) != 1 {
		t.Fatalf("404 não deve bloquear o fluxo de namespaces conhecidos: %+v, %v", result, err)
	}
	if result.Options[0].FullDomain != "new.hostlocal.app" || result.AvailabilityKnown {
		t.Fatal("opção inferida não pode prometer disponibilidade global")
	}
}

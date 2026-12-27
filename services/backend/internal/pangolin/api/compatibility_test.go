package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"bindnet/backend/internal/pangolin/publication"
)

func TestCloudDomainsAcceptStringPaginationTotal(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":{"domains":[],"pagination":{"total":"0","limit":100,"offset":0}}}`))
	}))
	defer remote.Close()
	result, err := New(Config{APIURL: remote.URL}).Domains(context.Background())
	if err != nil || len(result) != 0 {
		t.Fatalf("resposta real do Cloud deve ser aceita: %v", err)
	}
}

func TestConfigAndTargetValidation(t *testing.T) {
	for _, raw := range []string{"file:///etc/passwd", "https://user:pass@host", "https://host/v1", "https://host?key=secret", "https://host/#fragment"} {
		if validateURL(raw) == nil {
			t.Errorf("URL insegura aceita: %s", raw)
		}
	}
	v := publication.ResourceRequest{Name: "Portal", Mode: "http", SiteID: 1, DomainID: "domain", IP: "::1", Port: 8080, Method: "http"}
	if err := v.Validate(); err != nil {
		t.Fatal(err)
	}
	if v.RemoteBody()["subdomain"] != nil {
		t.Fatal("domínio base deve enviar subdomain nulo")
	}
	v.IP = "http://localhost/path"
	if v.Validate() == nil {
		t.Fatal("destino com caminho não pode ser aceito")
	}
}

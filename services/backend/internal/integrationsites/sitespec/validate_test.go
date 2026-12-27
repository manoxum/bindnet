package sitespec

import (
	"testing"
)

func validSpec() Spec {
	return Spec{Ref: "clx123abc", Domains: []string{"App.Loja.local.com"}, Alias: "loja-app", Port: 3000, SSL: "bindnet", ForceHTTPS: true}
}

func TestValidateRejectsDangerousInput(t *testing.T) {
	s := validSpec()
	if err := s.Validate(); err != nil || s.Domains[0] != "app.loja.local.com" {
		t.Fatalf("spec valida: %v %v", err, s.Domains)
	}
	bad := []func(*Spec){
		func(s *Spec) { s.Alias = "10.91.0.1" },
		func(s *Spec) { s.Alias = "backend" },
		func(s *Spec) { s.Alias = "bindnet-frontend-1" },
		func(s *Spec) { s.Domains = []string{"*.local.com"} },
		func(s *Spec) { s.Domains = []string{"*.bindnet.local.com"} },
		func(s *Spec) { s.Domains = []string{"admin.bindnet.local.com"} },
		func(s *Spec) { s.Domains = []string{"semponto"} },
		func(s *Spec) { s.SSL = "letsencrypt" },
		func(s *Spec) { s.Ref = "../etc" },
		func(s *Spec) { s.Routes = []Route{{Path: "/x;evil"}} },
		func(s *Spec) { s.Routes = []Route{{Path: "/a", Profile: "shell"}} },
		func(s *Spec) { s.ReadTimeout = 999999 },
	}
	for i, mutate := range bad {
		s := validSpec()
		mutate(&s)
		if s.Validate() == nil {
			t.Errorf("caso %d devia falhar: %+v", i, s)
		}
	}
	shared := validSpec()
	shared.Domains = []string{"app.loja.local.com", "api.loja.local.com"}
	shared.Wildcard = "*.loja.local.com"
	if err := shared.Validate(); err != nil {
		t.Fatalf("curinga partilhado deve ser aceite: %v", err)
	}
	if name, domains := CertificateFor(shared, "kxf-x"); name != "kxf-wild-loja-local-com" || len(domains) != 2 || domains[0] != "*.loja.local.com" {
		t.Fatalf("CertificateFor = %s %v", name, domains)
	}
	for _, wildcard := range []string{"*.outra.local.com", "*.local.com", "*.bindnet.local.com"} {
		bad := validSpec()
		bad.Wildcard = wildcard
		if bad.Validate() == nil {
			t.Errorf("curinga %s devia falhar", wildcard)
		}
	}
	wild := validSpec()
	wild.Domains = []string{"*.loja.local.com"}
	if err := wild.Validate(); err != nil {
		t.Fatalf("curinga por stack deve ser aceite: %v", err)
	}
}

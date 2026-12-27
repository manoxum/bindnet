package naming

import (
	"reflect"
	"testing"
)

func TestMeshZonesKeepsOnlyConcreteZones(t *testing.T) {
	got := MeshZones("xcosta.bnet.com, bnet, *.costa.bnet, xcosta.bnet.com")
	if want := []string{"xcosta.bnet.com", "costa.bnet"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("zonas = %v, esperava %v", got, want)
	}
}

func TestBuildFQDN(t *testing.T) {
	if fqdn, err := BuildFQDN(" Tomatos ", "xcosta.bnet.com"); err != nil || fqdn != "tomatos.xcosta.bnet.com" {
		t.Fatalf("fqdn = %q, %v", fqdn, err)
	}
	if fqdn, err := BuildFQDN("admin.drcae", "xcosta.bnet.com"); err != nil || fqdn != "admin.drcae.xcosta.bnet.com" {
		t.Fatalf("fqdn multi-rotulo = %q, %v", fqdn, err)
	}
	for _, bad := range []string{"", "a b", "-x", "x;y", "a..b", "x$host"} {
		if _, err := BuildFQDN(bad, "xcosta.bnet.com"); err == nil {
			t.Fatalf("nome %q devia ser recusado", bad)
		}
	}
}

func TestAutoNameUsesMostSpecificLocalTLD(t *testing.T) {
	tlds := []string{"local.com", "finstp.st", "sgdp.finstp.st"}
	cases := map[string]string{
		"admin.drcae.local.com": "admin.drcae",
		"db.sgdp.finstp.st":     "db",
		"provider.finstp.st":    "provider",
	}
	for service, want := range cases {
		if got, ok := AutoName(service, tlds); !ok || got != want {
			t.Fatalf("AutoName(%s) = %q,%v; esperava %q", service, got, ok, want)
		}
	}
	if _, ok := AutoName("console.local", tlds); ok {
		t.Fatal("servico fora dos TLDs locais nao pode ter nome automatico")
	}
}

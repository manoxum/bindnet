package network

import (
	"reflect"
	"sort"
	"testing"
)

func TestHostDNSRouteDomainsIncludesMultiLabelSuffixes(t *testing.T) {
	got := hostDNSRouteDomains(map[string]string{
		"DNS_LOCAL_TLDS": "local,test,ah,local.com, **.a.b.local.org",
		"DOMAINS":        "ahmed.bnet; LOCAL.COM",
	})
	want := []string{"~a.b.local.org", "~ah", "~ahmed.bnet", "~local", "~local.com", "~test"}
	want = append(want, "~bindnet.local.com", "~admin.bindnet.local.com", "~nginx.local.com", "~minio.local.com")
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("hostDNSRouteDomains() = %v, want %v", got, want)
	}
}

func TestHostDNSRouteDomainsDropsInvalidAndDuplicateValues(t *testing.T) {
	got := hostDNSRouteDomains(map[string]string{
		"DNS_LOCAL_TLDS": "local,local,inválido,-bad,bad-,a..b",
	})
	want := []string{"~local"}
	want = append(want, "~bindnet.local.com", "~admin.bindnet.local.com", "~nginx.local.com", "~minio.local.com")
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("hostDNSRouteDomains() = %v, want %v", got, want)
	}
}

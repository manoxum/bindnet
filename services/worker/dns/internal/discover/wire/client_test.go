package wire

import (
	"testing"
	"time"

	"bindnet/dns-provider/internal/core"
)

func TestDiscoverURLForDirectAndGatewayPeers(t *testing.T) {
	if got := URL("10.0.0.2:8531", "/discover/info", ""); got != "http://10.0.0.2:8531/discover/info" {
		t.Fatalf("direct peer url = %q", got)
	}
	if got := URL("https://ahmed.example.org/", "/discover/routes", "fp 1"); got != "https://ahmed.example.org/_bindnet/discover/routes?from=fp+1" {
		t.Fatalf("gateway peer url = %q", got)
	}
}

func TestSignedRequestVerifies(t *testing.T) {
	p := core.Pairing{ID: "id-1", SharedKey: "00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff"}
	req, err := signedRequest("https://ahmed.example.org", "/discover/routes", p)
	if err != nil {
		t.Fatal(err)
	}
	if req.URL.Path != "/_bindnet/discover/routes" {
		t.Fatalf("path = %s", req.URL.Path)
	}
	if err := core.VerifyRequest(p.SharedKey, "GET", "/discover/routes", req.Header.Get(core.HeaderTimestamp), req.Header.Get(core.HeaderSignature), nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := core.VerifyRequest(p.SharedKey, "GET", "/discover/info", req.Header.Get(core.HeaderTimestamp), req.Header.Get(core.HeaderSignature), nil, time.Now()); err == nil {
		t.Fatal("assinatura de outro caminho aceite")
	}
}

package providers

import (
	"context"
	"os"
	"strings"
	"testing"
)

// Este teste só consulta APIs oficiais e valida perfis; nunca liga túneis.
func TestLiveLEAPDiscovery(t *testing.T) {
	if os.Getenv("BINDNET_TEST_LIVE_PROVIDERS") != "1" {
		t.Skip("consulta externa só mediante pedido explícito")
	}
	for _, source := range []leapProvider{riseupSource, coopSource} {
		t.Run(source.id, func(t *testing.T) {
			servers, err := discoverLEAP(context.Background(), source)
			if err != nil {
				t.Fatal(err)
			}
			if len(servers) == 0 {
				t.Fatal("no compatible gateways")
			}
			countries := map[string]bool{}
			for _, server := range servers {
				countries[server.Country] = true
				if !server.CertificateOnly || strings.Contains(server.Profile, "auth-user-pass") || server.ExpiresAt.IsZero() {
					t.Fatal("invalid certificate-based profile")
				}
			}
			t.Logf("%d candidatos; %d códigos de país (vazio significa localização não anunciada); certificados válidos", len(servers), len(countries))
		})
	}
}

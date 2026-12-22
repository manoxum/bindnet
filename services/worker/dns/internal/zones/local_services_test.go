package zones

import "testing"

func TestLocalServicesResolveWithoutOperatorZonesOrPeerRoutes(t *testing.T) {
	for _, name := range []string{"bindnet.local.com.", "admin.bindnet.local.com.", "nginx.local.com.", "minio.local.com."} {
		_, kind, hop := For(name, nil)
		if kind != Local || len(hop) != 0 {
			t.Fatalf("%s não pertence ao nó local", name)
		}
	}
}

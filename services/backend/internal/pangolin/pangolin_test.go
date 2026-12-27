package pangolin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTunnelRoutesRequireSession(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, nil, nil, nil, nil)
	for _, route := range []string{"GET /api/tunnels/config", "PUT /api/tunnels/config", "POST /api/tunnels/sites", "DELETE /api/tunnels/sites/1", "POST /api/tunnels/sites/1/start", "POST /api/tunnels/resources", "PATCH /api/tunnels/resources/1", "PATCH /api/tunnels/resources/1/destination"} {
		parts := strings.SplitN(route, " ", 2)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(parts[0], strings.Replace(parts[1], "/api/tunnels/", "/api/tunnels/accounts/test/", 1), nil))
		if w.Code != 401 {
			t.Errorf("rota não protegida: %s (%d)", route, w.Code)
		}
	}
}

func TestUnknownAccountRoutesRemainAuthenticated(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, nil, nil, nil, nil)
	for _, path := range []string{"/api/tunnels/accounts", "/api/tunnels/accounts/test/resources/12/settings", "/api/tunnels/accounts/test/resources/12/rules", "/api/tunnels/accounts/test/domain-options?subdomain=app", "/api/tunnels/accounts/test/access-options/users"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 401 {
			t.Errorf("rota não protegida: %s (%d)", path, w.Code)
		}
	}
}

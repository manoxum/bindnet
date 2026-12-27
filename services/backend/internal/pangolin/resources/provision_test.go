package resources

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bindnet/backend/internal/pangolin/accounts"
	"bindnet/backend/internal/pangolin/api"
	"bindnet/backend/internal/pangolin/pangolintest"
	"bindnet/backend/internal/pangolin/resources/previews"
)

func TestCreateResourceStagesBeforeTargetAndKeepsSSO(t *testing.T) {
	s := testResources(t)
	var steps []string
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		steps = append(steps, r.Method+" "+r.URL.Path)
		var body map[string]any
		if r.Method != "GET" {
			_ = json.NewDecoder(r.Body).Decode(&body)
		}
		switch r.URL.Path {
		case "/v1/org/org/domains":
			_, _ = w.Write([]byte(`{"success":true,"data":{"domains":[{"domainId":"domain","baseDomain":"example.com","type":"ns"}],"pagination":{"total":1}}}`))
		case "/v1/org/org/public-resource":
			if body["sso"] != nil || body["enabled"] != nil || body["mode"] != "http" {
				t.Error("criação deve preservar SSO e usar schema oficial")
			}
			_, _ = w.Write([]byte(`{"success":true,"data":{"resourceId":12,"enabled":true,"sso":true}}`))
		case "/v1/public-resource/12":
			if body["enabled"] != false {
				t.Error("recurso deve ser desativado antes do destino")
			}
			_, _ = w.Write([]byte(`{"success":true,"data":{}}`))
		case "/v1/public-resource/12/target":
			if body["siteId"] != float64(7) || body["method"] != "http" {
				t.Error("destino precisa de site e esquema")
			}
			_, _ = w.Write([]byte(`{"success":true,"data":{"targetId":19}}`))
		default:
			t.Errorf("rota não esperada: %s", r.URL.Path)
		}
	}))
	defer remote.Close()
	c := api.New(api.Config{ID: "test", APIURL: remote.URL, OrgID: "org", APIKey: "key"})
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"name":"Portal","siteId":7,"domainId":"domain","localDomain":"portal.local","method":"http"}`))
	w := httptest.NewRecorder()
	if err := s.createResource(w, req, c); err != nil {
		t.Fatal(err)
	}
	if w.Code != 201 {
		t.Fatalf("status: %d, %s", w.Code, w.Body.String())
	}
	if len(steps) != 4 || !strings.Contains(steps[2], "POST /v1/public-resource/12") || !strings.Contains(steps[3], "/target") {
		t.Fatalf("sequência incorreta: %v", steps)
	}
	var resource api.Resource
	_ = json.Unmarshal(w.Body.Bytes(), &resource)
	if resource.Enabled || !resource.Managed {
		t.Fatal("recurso deve permanecer desativado e gerido")
	}
	ids, err := s.ResourceIDs(req.Context(), "test")
	if err != nil || ids[12] != 7 {
		t.Fatal("recurso deve ser persistido com o site")
	}
}

func TestFailedTargetKeepsRecoverableIDWhenCompensationFails(t *testing.T) {
	s := testResources(t)
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/domains"):
			_, _ = w.Write([]byte(`{"success":true,"data":{"domains":[{"domainId":"domain"}],"pagination":{"total":1}}}`))
		case r.Method == "PUT" && strings.HasSuffix(r.URL.Path, "/public-resource"):
			_, _ = w.Write([]byte(`{"success":true,"data":{"resourceId":12}}`))
		case r.Method == "POST":
			_, _ = w.Write([]byte(`{"success":true,"data":{}}`))
		default:
			w.WriteHeader(503)
			_, _ = w.Write([]byte(`{"message":"PRIVATE"}`))
		}
	}))
	defer remote.Close()
	c := api.New(api.Config{ID: "test", APIURL: remote.URL, OrgID: "org", APIKey: "key"})
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"name":"Portal","siteId":7,"domainId":"domain","localDomain":"portal.local","method":"http"}`))
	err := s.createResource(httptest.NewRecorder(), req, c)
	if err == nil || !strings.Contains(err.Error(), "12") || strings.Contains(err.Error(), "PRIVATE") {
		t.Fatalf("falha parcial deve identificar recurso sem vazar resposta: %v", err)
	}
	ids, _ := s.ResourceIDs(req.Context(), "test")
	if ids[12] != 7 {
		t.Fatal("recurso órfão precisa permanecer rastreável")
	}
}

func testResources(t *testing.T) *Service {
	t.Helper()
	base := accounts.New(pangolintest.DB(t), nil, nil, &pangolintest.Audit{})
	return New(base, previews.New(base))
}

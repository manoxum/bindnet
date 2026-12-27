package tunnel

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAccountContainerNamesNeverCollide(t *testing.T) {
	if containerName("first", 7) == containerName("second", 7) {
		t.Fatal("sites de contas diferentes não podem controlar o mesmo container")
	}
	if containerName("legacy", 7) != "bindnet-newt-7" {
		t.Fatal("integração legada deve manter o container existente")
	}
	calls := 0
	d := fakeDocker(func(r *http.Request) (int, string) { calls++; return 404, `{}` })
	for _, account := range []string{"", "../docker", "A", "--privileged"} {
		req := httptest.NewRequest("GET", "/", nil)
		req.SetPathValue("id", "7")
		req.SetPathValue("accountId", account)
		w := httptest.NewRecorder()
		handler(d, "status")(w, req)
		if w.Code != 400 {
			t.Errorf("conta inválida aceita: %q", account)
		}
	}
	if calls != 0 {
		t.Fatal("conta inválida não deve contactar o Docker")
	}
}

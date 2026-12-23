package vpn

import (
	"bindnet/backend/internal/vpn/jantit"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestJantitImportRecoversLostResponse(t *testing.T) {
	imports := 0
	exists := false
	session := &jantit.Session{Server: "hu1", Username: "bnuser"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("missing egress authentication")
		}
		w.Header().Set("Content-Type", "application/json")
		if req.Method == "GET" {
			if exists {
				_, _ = w.Write([]byte(`{"profiles":[{"id":"upload-existing","name":"VPN Jantit · hu1 · bnuser"}]}`))
			} else {
				_, _ = w.Write([]byte(`{"profiles":[]}`))
			}
			return
		}
		imports++
		exists = true
		var in map[string]string
		if err := json.NewDecoder(req.Body).Decode(&in); err != nil {
			t.Error(err)
		}
		if in["profile"] != "client" {
			t.Error("profile not forwarded")
		}
		// O armazenamento terminou, mas a resposta perdeu-se antes de chegar ao backend.
		http.Error(w, "lost response", http.StatusBadGateway)
	}))
	defer server.Close()
	r := &routes{egress: NewEgress(server.URL, "test-token")}
	if _, err := r.importJantit(context.Background(), session, jantit.Profile{Raw: "client"}); err == nil {
		t.Fatal("expected first response failure")
	}
	result, err := r.importJantit(context.Background(), session, jantit.Profile{Raw: "client"})
	if err != nil || result == nil || imports != 1 {
		t.Fatalf("result=%v imports=%d err=%v", result, imports, err)
	}
}

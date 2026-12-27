package jantit

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

// Mensagem observada numa resposta real do br3 com CAPTCHA inválido.
const captchaRejectionPage = `<div class="cv-alert info" role="alert"><font color="red">Please do the Captcha or please turn down your ads block, Thank you</font></div>`

func TestCreateExplainsProviderCaptchaRejection(t *testing.T) {
	client := NewClient()
	client.http.Transport = roundTripper(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(captchaRejectionPage)), Request: req}, nil
	})
	_, err := client.Create(context.Background(), &Challenge{URL: origin + "/create-free-account"}, "bindnet", "password", "token")
	if err == nil || !strings.Contains(err.Error(), "CAPTCHA recusado pelo VPN Jantit") {
		t.Fatalf("motivo da recusa perdido: %v", err)
	}
}

func TestCaptchaRejectionAllowsFreshTokenWithoutDuplicatingAccount(t *testing.T) {
	posts := 0
	archive := makeArchive(t, map[string]string{"br3-udp-1194.ovpn": "client\nremote br3.vpnjantit.com 1194\n"})
	client := NewClient()
	client.http.Transport = roundTripper(func(req *http.Request) (*http.Response, error) {
		body := string(archive)
		if req.Method == "POST" {
			posts++
			if posts == 1 {
				body = captchaRejectionPage
			} else {
				body = `<div role="alert">Account successfully created</div>`
			}
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})
	session := &Session{client: client, Challenge: Challenge{URL: origin + "/create-free-account", download: origin + "/download-openvpn.php?server=br3"}, Username: "bindnet", Password: "password"}
	if _, err := session.Complete(context.Background(), Completion{Token: "rejected"}); err == nil {
		t.Fatal("CAPTCHA recusado deveria falhar")
	}
	profiles, err := session.Complete(context.Background(), Completion{Token: "new-token"})
	if err != nil || len(profiles) != 1 || posts != 2 {
		t.Fatalf("recuperação bloqueada: perfis=%d POSTs=%d erro=%v", len(profiles), posts, err)
	}
	if _, err := session.Complete(context.Background(), Completion{Token: "another-token"}); err != nil {
		t.Fatal(err)
	}
	if posts != 2 {
		t.Fatal("criação confirmada foi repetida")
	}
}

func makeArchive(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for name, raw := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = entry.Write([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

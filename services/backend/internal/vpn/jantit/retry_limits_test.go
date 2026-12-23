package jantit

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func rejectedSession(t *testing.T) (*Session, *int) {
	t.Helper()
	posts := new(int)
	client := NewClient()
	client.http.Transport = roundTripper(func(req *http.Request) (*http.Response, error) {
		if req.Method == "POST" {
			*posts++
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(captchaRejectionPage)), Request: req}, nil
	})
	return &Session{client: client, Username: "bindnet", Password: "password", Challenge: Challenge{URL: origin + "/create-free-account"}}, posts
}
func TestCaptchaRetriesNeedFreshTokensAndStopAtThree(t *testing.T) {
	session, posts := rejectedSession(t)
	for i, token := range []string{"first", "first", "second", "third", "fourth"} {
		_, err := session.Complete(context.Background(), Completion{Token: token})
		var failure *CreationError
		if !errors.As(err, &failure) {
			t.Fatalf("expected classified failure, got %v", err)
		}
		if failure.Retryable != (i < 3) {
			t.Fatalf("step %d retryable=%v", i, failure.Retryable)
		}
		if i == 1 && *posts != 1 {
			t.Fatal("same CAPTCHA token was sent twice")
		}
	}
	if *posts != 3 {
		t.Fatalf("creation requests=%d, expected three", *posts)
	}
}
func TestCaptchaRejectionRefreshesHiddenFields(t *testing.T) {
	client := NewClient()
	posts := 0
	client.http.Transport = roundTripper(func(req *http.Request) (*http.Response, error) {
		posts++
		if err := req.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if posts == 2 && req.PostForm.Get("csrf") != "renewed-token" {
			t.Fatal("retry reused stale hidden fields")
		}
		page := captchaRejectionPage + strings.ReplaceAll(formPage, "session-token", "renewed-token")
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(page)), Request: req}, nil
	})
	challenge, err := parseChallenge(formPage, origin+"/create-free-account?server=hu1&type=OpenVPN", "hu1")
	if err != nil {
		t.Fatal(err)
	}
	session := &Session{client: client, Username: "bindnet", Password: "password", Challenge: challenge}
	for _, token := range []string{"first", "second"} {
		_, _ = session.Complete(context.Background(), Completion{Token: token})
	}
	if posts != 2 {
		t.Fatalf("posts=%d", posts)
	}
}
func TestProviderErrorsAreClassifiedWithoutReturningHTML(t *testing.T) {
	for _, test := range []struct {
		page, code string
		retry      bool
	}{
		{captchaRejectionPage, "captcha_rejected", true},
		{`<div role="alert">Username already exists</div>`, "username_unavailable", false},
		{`<div role="alert">Maximum accounts reached, server full</div>`, "provider_limit", false},
		{`<div role="alert">Enter username and password that you need.</div>`, "creation_unconfirmed", false},
	} {
		_, err := createdUsername(test.page, "bindnet")
		var failure *CreationError
		if !errors.As(err, &failure) || failure.Code != test.code || failure.Retryable != test.retry {
			t.Fatalf("error=%+v expected=%+v", err, test)
		}
		if strings.Contains(failure.Message, "<") {
			t.Fatal("HTML returned to operator")
		}
	}
}

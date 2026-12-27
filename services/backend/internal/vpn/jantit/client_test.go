package jantit

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCreationKeepsSessionAndHiddenFields(t *testing.T) {
	calls := 0
	c := NewClient()
	c.http.Transport = roundTripper(func(req *http.Request) (*http.Response, error) {
		calls++
		body := formPage
		header := http.Header{}
		if calls == 1 {
			header.Add("Set-Cookie", "session=abc; Path=/; Secure")
		} else {
			cookie, err := req.Cookie("session")
			if err != nil || cookie.Value != "abc" {
				t.Fatal("session cookie lost")
			}
			if req.Method != "POST" {
				t.Fatal("creation must be POST")
			}
			if err := req.ParseForm(); err != nil {
				t.Fatal(err)
			}
			if req.PostForm.Get("csrf") != "session-token" || req.PostForm.Get("h-captcha-response") != "solved" || req.PostForm.Get("g-recaptcha-response") != "solved" || req.PostForm.Get("user") != "bindnet" || req.PostForm.Get("pass") != "password" {
				t.Fatal("missing form fields")
			}
			body = `<div role="alert">Account successfully created</div>`
		}
		return &http.Response{StatusCode: 200, Header: header, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})
	ch, err := c.Prepare(context.Background(), "hu1")
	if err != nil {
		t.Fatal(err)
	}
	user, err := c.Create(context.Background(), &ch, "bindnet", "password", "solved")
	if err != nil || user != "bindnet-vpnjantit.com" || calls != 2 {
		t.Fatalf("user=%s calls=%d err=%v", user, calls, err)
	}
}

func TestInvalidServerNeverMakesRequest(t *testing.T) {
	c := NewClient()
	c.http.Transport = roundTripper(func(*http.Request) (*http.Response, error) { t.Fatal("unexpected network request"); return nil, nil })
	for _, server := range []string{"../secret", "host?type=SSH", "", "https://evil.example"} {
		if _, err := c.Prepare(context.Background(), server); err == nil {
			t.Fatal("accepted invalid server")
		}
	}
}

func TestSessionLimitExpiryAndLock(t *testing.T) {
	sessions := NewSessions()
	var first *Session
	for i := 0; i < 8; i++ {
		row, err := sessions.New("hu1", NewClient(), Challenge{})
		if err != nil {
			t.Fatal(err)
		}
		if first == nil {
			first = row
		}
	}
	if _, err := sessions.New("hu1", NewClient(), Challenge{}); err == nil {
		t.Fatal("unbounded sessions")
	}
	if !first.Lock() || first.Lock() {
		t.Fatal("concurrent completion accepted")
	}
	first.Unlock()
	first.ExpiresAt = time.Now().Add(-time.Second)
	if sessions.Get(first.ID) != nil {
		t.Fatal("expired session accepted")
	}
	if _, err := sessions.New("hu1", NewClient(), Challenge{}); err != nil {
		t.Fatal(err)
	}
}

func TestCreationIsNotRepeatedAfterUncertainResult(t *testing.T) {
	c := NewClient()
	calls := 0
	c.http.Transport = roundTripper(func(req *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(formPage)), Request: req}, nil
	})
	session := &Session{client: c, Challenge: Challenge{URL: origin + "/create-free-account"}, Username: "test", Password: "test"}
	for i := 0; i < 2; i++ {
		if _, err := session.Complete(context.Background(), Completion{Token: "token"}); err == nil {
			t.Fatal("unconfirmed creation accepted")
		}
	}
	if calls != 1 {
		t.Fatalf("creation repeated %d times", calls)
	}
}

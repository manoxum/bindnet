package jantit

import (
	"strings"
	"testing"
)

const formPage = `<div>Your VPN or SSH account have been create.</div>
<form action="/create-free-account?type=OpenVPN&amp;server=hu1" method="post">
<input type="hidden" name="csrf" value="session-token">
<div class="h-captcha" data-sitekey="site-key"></div></form>
<a href="download-openvpn.php?server=hu1">Download</a>`

func TestParseChallenge(t *testing.T) {
	target := origin + "/create-free-account?server=hu1&type=OpenVPN"
	ch, err := parseChallenge(formPage, target, "hu1")
	if err != nil || ch.SiteKey != "site-key" || ch.fields.Get("csrf") != "session-token" || ch.download != origin+"/download-openvpn.php?server=hu1" {
		t.Fatalf("challenge=%+v err=%v", ch, err)
	}
	for _, bad := range []string{
		strings.ReplaceAll(formPage, "/create-free-account?", "https://evil.example/create-free-account?"),
		strings.ReplaceAll(formPage, "download-openvpn.php?", "https://evil.example/download-openvpn.php?"),
		strings.ReplaceAll(formPage, "hu1", "other"),
		strings.ReplaceAll(formPage, "data-sitekey", "data-other"),
	} {
		if _, err := parseChallenge(bad, target, "hu1"); err == nil {
			t.Fatal("accepted foreign or incomplete form")
		}
	}
}
func TestCreatedUsernameRequiresResult(t *testing.T) {
	for _, page := range []string{formPage, `<div role="alert">Account not successfully created</div>`, `<div role="alert">Error: account created unsuccessfully</div>`, `<div role="alert">CAPTCHA successfully validated; username already exists</div>`} {
		if _, err := createdUsername(page, "bindnet"); err == nil {
			t.Fatal("accepted tutorial or failed creation")
		}
	}
	user, err := createdUsername(`<div class="cv-alert success" role="alert">Your VPN or SSH account have been create.</div>`, "bindnet")
	if err != nil || user != "bindnet-vpnjantit.com" {
		t.Fatalf("user=%q err=%v", user, err)
	}
}
func TestCatalogLinks(t *testing.T) {
	page := `<a href="free-openvpn-hungary">Hungary</a><a href="https://evil.example/free-openvpn-france">bad</a><a href="/free-openvpn-port-443">category</a><a href="free-openvpn-hungary">duplicate</a>`
	rows := catalogLinks(page, false)
	if len(rows) != 1 || rows[0].ID != "hungary" {
		t.Fatalf("locations=%+v", rows)
	}
	page = `<a href="/create-free-account?server=hu1&amp;type=OpenVPN">Create</a><a href="/create-premium-account?server=hu2&amp;type=OpenVPN">Paid</a><a href="/create-free-account?server=bad/path&amp;type=OpenVPN">bad</a>`
	rows = catalogLinks(page, true)
	if len(rows) != 1 || rows[0].ID != "hu1" {
		t.Fatalf("servers=%+v", rows)
	}
}

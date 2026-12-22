package providers

import "testing"

func TestPublicCredentialParserRejectsChangedOrInjectedPage(t *testing.T) {
	user, pass, err := bookCredentials(`<code>unrelated</code><code>vpnbook</code><code>public&amp;password</code>`)
	if err != nil || user != "vpnbook" || pass != "public&password" {
		t.Fatal("published credentials not parsed", err)
	}
	for _, page := range []string{`<code>other</code><code>password</code>`, "<code>vpnbook</code><code>line1&#10;line2</code>", `<code>vpnbook</code>`} {
		if _, _, err := bookCredentials(page); err == nil {
			t.Fatal("changed or injected credentials accepted")
		}
	}
}

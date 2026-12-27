package outcome

import (
	"errors"
	"strings"
	"testing"
)

// Formulário real: o tutorial da página nunca pode contar como confirmação.
const formPage = `<div>Your VPN or SSH account have been create.</div>
<form action="/create-free-account?type=OpenVPN&amp;server=hu1" method="post">
<input type="hidden" name="csrf" value="session-token">
<div class="h-captcha" data-sitekey="site-key"></div></form>
<a href="download-openvpn.php?server=hu1">Download</a>`

// Mensagem observada numa resposta real do br3 com CAPTCHA inválido.
const captchaRejectionPage = `<div class="cv-alert info" role="alert"><font color="red">Please do the Captcha or please turn down your ads block, Thank you</font></div>`

func TestCreatedUsernameRequiresResult(t *testing.T) {
	for _, page := range []string{formPage, `<div role="alert">Account not successfully created</div>`, `<div role="alert">Error: account created unsuccessfully</div>`, `<div role="alert">CAPTCHA successfully validated; username already exists</div>`} {
		if _, err := CreatedUsername(page, "bindnet"); err == nil {
			t.Fatal("accepted tutorial or failed creation")
		}
	}
	user, err := CreatedUsername(`<div class="cv-alert success" role="alert">Your VPN or SSH account have been create.</div>`, "bindnet")
	if err != nil || user != "bindnet-vpnjantit.com" {
		t.Fatalf("user=%q err=%v", user, err)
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
		_, err := CreatedUsername(test.page, "bindnet")
		var failure *CreationError
		if !errors.As(err, &failure) || failure.Code != test.code || failure.Retryable != test.retry {
			t.Fatalf("error=%+v expected=%+v", err, test)
		}
		if strings.Contains(failure.Message, "<") {
			t.Fatal("HTML returned to operator")
		}
	}
}

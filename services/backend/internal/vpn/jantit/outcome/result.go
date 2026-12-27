// Package outcome interpreta a resposta do Jantit a um pedido de criação de conta.
package outcome

import (
	"fmt"
	"regexp"
	"strings"

	"bindnet/backend/internal/vpn/jantit/markup"

	"golang.org/x/net/html"
)

// CreationError distingue uma recusa explícita de um resultado incerto.
// Nunca inclui HTML, tokens ou credenciais recebidos do fornecedor.
type CreationError struct {
	Code           string `json:"code"`
	Message        string `json:"message"`
	Retryable      bool   `json:"retryable"`
	AccountCreated bool   `json:"accountCreated,omitempty"`
}

func (e *CreationError) Error() string { return e.Message }

var successMessage = regexp.MustCompile(`(?i)\b(?:account (?:has |have )?been creat(?:ed|e)|account (?:was )?(?:successfully )?created|successfully created (?:your |the )?(?:vpn |ssh )?account)\b`)

var providerLimit = regexp.MustCompile(`(?i)\b(limit(?:ed|s)?|full|maximum)\b`)

var captchaRejection = regexp.MustCompile(`(?i)(please do the captcha|captcha.{0,50}(invalid|incorrect|expired|failed|wrong|error)|(invalid|incorrect|expired|failed|wrong).{0,30}captcha)`)

func CreatedUsername(page, user string) (string, error) {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return "", fmt.Errorf("resposta de criação inválida")
	}
	messages := []string{}
	markup.Walk(doc, func(n *html.Node) {
		if n.Type == html.ElementNode && (markup.Attr(n, "role") == "alert" || strings.Contains(" "+markup.Attr(n, "class")+" ", " cv-alert ")) {
			messages = append(messages, markup.Text(n))
		}
	})
	for _, message := range messages {
		lower := strings.ToLower(message)
		if captchaRejection.MatchString(message) {
			return "", &CreationError{Code: "captcha_rejected", Message: "CAPTCHA recusado pelo VPN Jantit. Resolva um novo desafio ou conclua no site oficial. Verifique também se o bloqueador de anúncios interfere no CAPTCHA.", Retryable: true}
		}
		if strings.Contains(lower, "already") && (strings.Contains(lower, "user") || strings.Contains(lower, "account")) {
			return "", &CreationError{Code: "username_unavailable", Message: "O VPN Jantit informa que o utilizador já existe. Verifique se a conta foi criada antes de continuar manualmente."}
		}
		if providerLimit.MatchString(message) {
			return "", &CreationError{Code: "provider_limit", Message: "O VPN Jantit informa um limite de contas ou de capacidade. Consulte o site oficial ou escolha outro servidor."}
		}
	}
	// O tutorial nunca confirma criação; só mensagens de resultado são aceites.
	for _, message := range messages {
		lower := strings.ToLower(message)
		if !strings.Contains(lower, "not ") && !strings.Contains(lower, "fail") && !strings.Contains(lower, "error") && !strings.Contains(lower, "unsuccess") && successMessage.MatchString(message) {
			return user + "-vpnjantit.com", nil
		}
	}
	return "", &CreationError{Code: "creation_unconfirmed", Message: "O VPN Jantit não confirmou a criação da conta. O resultado é incerto: verifique no site oficial antes de tentar criar outra conta."}
}

package jantit

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"bindnet/backend/internal/vpn/jantit/archive"
	"bindnet/backend/internal/vpn/jantit/outcome"
)

var accountPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9@._-]{0,127}$`)

var passwordPattern = regexp.MustCompile(`^[A-Za-z0-9]{1,50}$`)

type Completion struct {
	Token    string `json:"token"`
	Manual   bool   `json:"manual"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func (s *Session) Complete(ctx context.Context, in Completion) ([]archive.Profile, error) {
	if s.account == "" {
		if in.Manual {
			user := strings.TrimSpace(in.Username)
			if !accountPattern.MatchString(user) || !passwordPattern.MatchString(in.Password) {
				return nil, fmt.Errorf("informe o utilizador completo e a palavra-passe apresentados pelo Jantit")
			}
			s.account, s.Password = user, in.Password
		} else {
			if in.Token == "" || len(in.Token) > 16384 {
				return nil, fmt.Errorf("resolva o CAPTCHA antes de continuar")
			}
			if s.attempted {
				return nil, &outcome.CreationError{Code: "creation_unconfirmed", Message: "Verifique a criação no site oficial e continue pela opção manual."}
			}
			if s.tokens == nil {
				s.tokens = map[string]bool{}
			}
			if len(s.tokens) >= 3 {
				return nil, &outcome.CreationError{Code: "captcha_attempt_limit", Message: "As três tentativas de CAPTCHA falharam. Continue pelo site oficial."}
			}
			if s.tokens[in.Token] {
				return nil, &outcome.CreationError{Code: "captcha_token_used", Message: "Este CAPTCHA já foi enviado. Resolva um novo desafio.", Retryable: true}
			}
			s.tokens[in.Token] = true
			// Só a recusa explícita de CAPTCHA permite enviar um token novo.
			// Depois de um resultado incerto, a criação continua bloqueada.
			s.attempted = true
			account, err := s.client.Create(ctx, &s.Challenge, s.Username, s.Password, in.Token)
			if err != nil {
				if failure, ok := err.(*outcome.CreationError); ok && failure.Code == "captcha_rejected" {
					s.attempted = false
					if len(s.tokens) >= 3 {
						failure.Retryable = false
						failure.Message += " Limite de três tentativas atingido; continue no site oficial."
					}
				}
				return nil, err
			}
			s.account = account
		}
	}
	data, err := s.client.Download(ctx, s.Challenge)
	if err != nil {
		return nil, err
	}
	profiles, err := archive.Read(data)
	if err != nil {
		return nil, err
	}
	return profiles, nil
}

func (s *Session) Account() string { return s.account }

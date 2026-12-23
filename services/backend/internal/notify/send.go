package notify

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var client = &http.Client{Timeout: 10 * time.Second}

// Send regista a mensagem no sino do painel e envia-a a todos os canais
// configurados (usado por monitor, hotspot e copias de seguranca).
func Send(ctx context.Context, db *sql.DB, title, message string) {
	Publish(ctx, db, KindSystem, title, message, "", true)
}

// Send2 envia so aos canais externos. Sem canal nenhum, nao faz nada. Erros
// so sao registados: uma notificacao falhada nunca interrompe quem a pediu.
func Send2(ctx context.Context, db *sql.DB, title, message string) {
	cfg, err := Load(ctx, db)
	if err != nil {
		log.Printf("[backend] notificacao: falha ao ler configuracao: %v", err)
		return
	}
	if err := SendWith(ctx, cfg, title, message); err != nil {
		log.Printf("[backend] notificacao %q falhou: %v", title, err)
	}
}

// SendWith envia com uma configuracao explicita (usado tambem pelo botao
// "Enviar teste").
func SendWith(ctx context.Context, cfg Config, title, message string) error {
	var errs []error
	if cfg.NtfyURL != "" {
		errs = append(errs, sendNtfy(ctx, cfg.NtfyURL, title, message))
	}
	if cfg.TelegramToken != "" && cfg.TelegramChatID != "" {
		errs = append(errs, sendTelegram(ctx, cfg.TelegramToken, cfg.TelegramChatID, title, message))
	}
	return errors.Join(errs...)
}

func sendNtfy(ctx context.Context, topicURL, title, message string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, topicURL, strings.NewReader(message))
	if err != nil {
		return err
	}
	req.Header.Set("Title", title)
	req.Header.Set("Tags", "bindnet")
	return do(req, "ntfy")
}

func sendTelegram(ctx context.Context, token, chatID, title, message string) error {
	form := url.Values{"chat_id": {chatID}, "text": {title + "\n" + message}}
	endpoint := "https://api.telegram.org/bot" + url.PathEscape(token) + "/sendMessage"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return do(req, "telegram")
}

func do(req *http.Request, channel string) error {
	resp, err := client.Do(req)
	if err != nil {
		// Nao devolve err.Error() cru: no Telegram o URL leva o token.
		return fmt.Errorf("%s inacessivel", channel)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return fmt.Errorf("%s respondeu %d: %s", channel, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

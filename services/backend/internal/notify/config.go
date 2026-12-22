// Package notify envia notificacoes do Bindnet (monitor, dispositivo novo,
// consumo) para ntfy e/ou Telegram. E a camada mais baixa: so depende do
// banco, para monitor, inventario e hotspot o poderem usar sem ciclos.
package notify

import (
	"context"
	"database/sql"
)

// Config e a configuracao guardada; o token do Telegram so sai daqui para
// enviar mensagens, nunca para o painel (ver PublicConfig).
type Config struct {
	NtfyURL           string
	TelegramToken     string
	TelegramChatID    string
	AlertNewDevice    bool
	AlertDailyUsageMB int
}

// PublicConfig e o que o painel ve e envia.
type PublicConfig struct {
	NtfyURL            string `json:"ntfyUrl"`
	TelegramConfigured bool   `json:"telegramConfigured"`
	TelegramChatID     string `json:"telegramChatId"`
	// TelegramToken so e lido no PUT: vazio mantem o atual.
	TelegramToken     string `json:"telegramToken,omitempty"`
	ClearTelegram     bool   `json:"clearTelegram,omitempty"`
	AlertNewDevice    bool   `json:"alertNewDevice"`
	AlertDailyUsageMB int    `json:"alertDailyUsageMb"`
}

func Load(ctx context.Context, db *sql.DB) (Config, error) {
	var c Config
	err := db.QueryRowContext(ctx, `
		SELECT ntfy_url, telegram_token, telegram_chat_id, alert_new_device, alert_daily_usage_mb
		FROM notify_config WHERE id = 1`).Scan(&c.NtfyURL, &c.TelegramToken, &c.TelegramChatID, &c.AlertNewDevice, &c.AlertDailyUsageMB)
	if err == sql.ErrNoRows {
		return Config{}, nil
	}
	return c, err
}

func (c Config) Public() PublicConfig {
	return PublicConfig{
		NtfyURL: c.NtfyURL, TelegramConfigured: c.TelegramToken != "", TelegramChatID: c.TelegramChatID,
		AlertNewDevice: c.AlertNewDevice, AlertDailyUsageMB: c.AlertDailyUsageMB,
	}
}

func save(ctx context.Context, db *sql.DB, c Config) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO notify_config (id, ntfy_url, telegram_token, telegram_chat_id, alert_new_device, alert_daily_usage_mb, updated_at)
		VALUES (1, $1, $2, $3, $4, $5, CURRENT_TIMESTAMP)
		ON CONFLICT (id) DO UPDATE SET ntfy_url = EXCLUDED.ntfy_url, telegram_token = EXCLUDED.telegram_token,
			telegram_chat_id = EXCLUDED.telegram_chat_id, alert_new_device = EXCLUDED.alert_new_device,
			alert_daily_usage_mb = EXCLUDED.alert_daily_usage_mb, updated_at = CURRENT_TIMESTAMP`,
		c.NtfyURL, c.TelegramToken, c.TelegramChatID, c.AlertNewDevice, c.AlertDailyUsageMB)
	return err
}

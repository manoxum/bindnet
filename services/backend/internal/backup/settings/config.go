package settings

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"strings"
	"time"

	"bindnet/backend/internal/backup/archive"
)

// Config e a linha de backup_config, com segredos.
type Config struct {
	ScheduleEnabled    bool
	IntervalHours      int
	KeepCount          int
	Passphrase         string
	LocalEnabled       bool
	WebDAVURL          string
	WebDAVUser         string
	WebDAVPassword     string
	GDriveClientID     string
	GDriveClientSecret string
	GDriveRefreshToken string
	GDriveAccount      string
	LastRunAt          *time.Time
	LastError          string
}

// PublicConfig e o que o painel ve; segredos so como "configurado". Nos
// PUT, campos secretos vazios mantem o valor guardado.
type PublicConfig struct {
	ScheduleEnabled    bool       `json:"scheduleEnabled"`
	IntervalHours      int        `json:"intervalHours"`
	KeepCount          int        `json:"keepCount"`
	PassphraseSet      bool       `json:"passphraseSet"`
	Passphrase         string     `json:"passphrase,omitempty"`
	LocalEnabled       bool       `json:"localEnabled"`
	WebDAVURL          string     `json:"webdavUrl"`
	WebDAVUser         string     `json:"webdavUser"`
	WebDAVPasswordSet  bool       `json:"webdavPasswordSet"`
	WebDAVPassword     string     `json:"webdavPassword,omitempty"`
	GDriveClientID     string     `json:"gdriveClientId"`
	GDriveSecretSet    bool       `json:"gdriveClientSecretSet"`
	GDriveClientSecret string     `json:"gdriveClientSecret,omitempty"`
	GDriveConnected    bool       `json:"gdriveConnected"`
	GDriveAccount      string     `json:"gdriveAccount"`
	DisconnectGDrive   bool       `json:"disconnectGdrive,omitempty"`
	LastRunAt          *time.Time `json:"lastRunAt"`
	LastError          string     `json:"lastError"`
}

// Load le a linha de backup_config (ou os valores iniciais).
func Load(ctx context.Context, db *sql.DB) (Config, error) {
	var c Config
	err := db.QueryRowContext(ctx, `
		SELECT schedule_enabled, interval_hours, keep_count, passphrase, local_enabled, webdav_url, webdav_user,
			webdav_password, gdrive_client_id, gdrive_client_secret, gdrive_refresh_token, gdrive_account, last_run_at, last_error
		FROM backup_config WHERE id = 1`).Scan(&c.ScheduleEnabled, &c.IntervalHours, &c.KeepCount, &c.Passphrase, &c.LocalEnabled,
		&c.WebDAVURL, &c.WebDAVUser, &c.WebDAVPassword, &c.GDriveClientID, &c.GDriveClientSecret, &c.GDriveRefreshToken,
		&c.GDriveAccount, &c.LastRunAt, &c.LastError)
	if errors.Is(err, sql.ErrNoRows) {
		return Config{IntervalHours: 24, KeepCount: 7, LocalEnabled: true}, nil
	}
	return c, err
}

// Save grava a configuracao.
func Save(ctx context.Context, db *sql.DB, c Config) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO backup_config (id, schedule_enabled, interval_hours, keep_count, passphrase, local_enabled, webdav_url,
			webdav_user, webdav_password, gdrive_client_id, gdrive_client_secret, gdrive_refresh_token, gdrive_account)
		VALUES (1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (id) DO UPDATE SET schedule_enabled = $1, interval_hours = $2, keep_count = $3, passphrase = $4,
			local_enabled = $5, webdav_url = $6, webdav_user = $7, webdav_password = $8, gdrive_client_id = $9,
			gdrive_client_secret = $10, gdrive_refresh_token = $11, gdrive_account = $12`,
		c.ScheduleEnabled, c.IntervalHours, c.KeepCount, c.Passphrase, c.LocalEnabled, c.WebDAVURL, c.WebDAVUser,
		c.WebDAVPassword, c.GDriveClientID, c.GDriveClientSecret, c.GDriveRefreshToken, c.GDriveAccount)
	return err
}

// RecordRunResult guarda o instante e o erro da ultima copia.
func RecordRunResult(ctx context.Context, db *sql.DB, errText string) {
	_, _ = db.ExecContext(ctx, `UPDATE backup_config SET last_run_at = CURRENT_TIMESTAMP, last_error = $1 WHERE id = 1`, errText)
}

func (c Config) Public() PublicConfig {
	return PublicConfig{
		ScheduleEnabled: c.ScheduleEnabled, IntervalHours: c.IntervalHours, KeepCount: c.KeepCount,
		PassphraseSet: c.Passphrase != "", LocalEnabled: c.LocalEnabled, WebDAVURL: c.WebDAVURL, WebDAVUser: c.WebDAVUser,
		WebDAVPasswordSet: c.WebDAVPassword != "", GDriveClientID: c.GDriveClientID, GDriveSecretSet: c.GDriveClientSecret != "",
		GDriveConnected: c.GDriveRefreshToken != "", GDriveAccount: c.GDriveAccount, LastRunAt: c.LastRunAt, LastError: c.LastError,
	}
}

// Merge valida o pedido do painel e aplica-o sobre a configuracao atual.
func Merge(current Config, req PublicConfig) (Config, error) {
	next := current
	if req.IntervalHours < 1 || req.IntervalHours > 720 || req.KeepCount < 1 || req.KeepCount > 100 {
		return current, errors.New("intervalo entre 1 e 720 horas e retencao entre 1 e 100 copias")
	}
	next.ScheduleEnabled, next.IntervalHours, next.KeepCount, next.LocalEnabled = req.ScheduleEnabled, req.IntervalHours, req.KeepCount, req.LocalEnabled
	if req.Passphrase != "" {
		if len(req.Passphrase) < archive.MinPassphrase {
			return current, errors.New("a frase-passe precisa de pelo menos 12 caracteres")
		}
		next.Passphrase = req.Passphrase
	}
	next.WebDAVURL, next.WebDAVUser = strings.TrimSpace(req.WebDAVURL), strings.TrimSpace(req.WebDAVUser)
	if next.WebDAVURL != "" {
		parsed, err := url.Parse(next.WebDAVURL)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
			return current, errors.New("URL WebDAV invalido (pasta de destino, ex.: https://nuvem/remote.php/dav/files/eu/bindnet/)")
		}
	}
	if req.WebDAVPassword != "" {
		next.WebDAVPassword = req.WebDAVPassword
	}
	if strings.TrimSpace(req.GDriveClientID) != next.GDriveClientID {
		next.GDriveClientID = strings.TrimSpace(req.GDriveClientID)
		next.GDriveRefreshToken, next.GDriveAccount = "", ""
	}
	if req.GDriveClientSecret != "" {
		next.GDriveClientSecret = strings.TrimSpace(req.GDriveClientSecret)
	}
	if req.DisconnectGDrive {
		next.GDriveRefreshToken, next.GDriveAccount = "", ""
	}
	if next.ScheduleEnabled && next.Passphrase == "" {
		return current, errors.New("defina a frase-passe antes de ligar as copias automaticas")
	}
	return next, nil
}

package integrations

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strings"
	"time"
)

func newIntegrationToken() (string, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return "", err
	}
	return "bnet_" + base64.RawURLEncoding.EncodeToString(key), nil
}
func integrationTokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// RequireIntegrationToken consulta o estado atual para respeitar revogacao e validade.
func RequireIntegrationToken(w http.ResponseWriter, r *http.Request, db *sql.DB) (string, bool) {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer bnet_") {
		http.Error(w, "token de integração inválido", 401)
		return "", false
	}
	token := strings.TrimPrefix(header, "Bearer ")
	var id string
	err := db.QueryRowContext(r.Context(), `SELECT id FROM integration_tokens WHERE token_hash=$1 AND revoked_at IS NULL AND expires_at>CURRENT_TIMESTAMP`, integrationTokenHash(token)).Scan(&id)
	if err != nil {
		http.Error(w, "token de integração inválido ou expirado", 401)
		return "", false
	}
	if _, err = db.ExecContext(r.Context(), `UPDATE integration_tokens SET last_used_at=CURRENT_TIMESTAMP WHERE id=$1`, id); err != nil {
		http.Error(w, "falha ao registar uso do token", 500)
		return "", false
	}
	return id, true
}

// permanentTokenExpiry marca um token sem expiracao pratica (so revogacao).
var permanentTokenExpiry = time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)

// IssuePermanentIntegrationToken emite um token de integracao sem
// expiracao (revogavel) para uma aplicacao integrada automaticamente.
func IssuePermanentIntegrationToken(ctx context.Context, db *sql.DB, name string) (id, token string, err error) {
	if token, err = newIntegrationToken(); err != nil {
		return "", "", err
	}
	err = db.QueryRowContext(ctx, `INSERT INTO integration_tokens (name,prefix,token_hash,expires_at) VALUES ($1,$2,$3,$4) RETURNING id`,
		name, token[:13], integrationTokenHash(token), permanentTokenExpiry).Scan(&id)
	return id, token, err
}

// RevokeIntegrationToken revoga um token pelo id (sem efeito se ja revogado).
func RevokeIntegrationToken(ctx context.Context, db *sql.DB, id string) error {
	_, err := db.ExecContext(ctx, `UPDATE integration_tokens SET revoked_at=CURRENT_TIMESTAMP WHERE id::text=$1 AND revoked_at IS NULL`, id)
	return err
}

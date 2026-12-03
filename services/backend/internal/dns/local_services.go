package dns

import (
	"context"
	"database/sql"
)

// HostDNSConfig conserva as zonas do operador ao sincronizar o resolved no boot.
func HostDNSConfig(ctx context.Context, db *sql.DB) (map[string]string, error) {
	return getDNSConfig(ctx, db)
}

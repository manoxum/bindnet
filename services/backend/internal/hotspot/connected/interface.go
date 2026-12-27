package connected

import (
	"context"
	"database/sql"

	"bindnet/backend/internal/hotspot/store/settings"
)

// WifiInterface busca WIFI_INTERFACE configurado pelo painel -
// usada tanto para ligar/desligar o hotspot quanto para listar clientes.
func WifiInterface(ctx context.Context, db *sql.DB) (string, error) {
	return settings.WifiInterface(ctx, db)
}

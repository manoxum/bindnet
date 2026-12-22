-- Inventario de dispositivos da rede local (Rede local -> Inventario, ver
-- services/backend/internal/inventory): uma linha por MAC visto na tabela
-- ARP do host, com nome amigavel dado pelo operador e fabricante (OUI).
CREATE TABLE IF NOT EXISTS lan_devices ();
ALTER TABLE lan_devices ADD COLUMN IF NOT EXISTS mac TEXT PRIMARY KEY;
ALTER TABLE lan_devices ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
ALTER TABLE lan_devices ADD COLUMN IF NOT EXISTS vendor TEXT NOT NULL DEFAULT '';
ALTER TABLE lan_devices ADD COLUMN IF NOT EXISTS last_ip TEXT NOT NULL DEFAULT '';
ALTER TABLE lan_devices ADD COLUMN IF NOT EXISTS last_interface TEXT NOT NULL DEFAULT '';
ALTER TABLE lan_devices ADD COLUMN IF NOT EXISTS first_seen_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
ALTER TABLE lan_devices ADD COLUMN IF NOT EXISTS last_seen_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
CREATE INDEX IF NOT EXISTS lan_devices_last_seen_idx ON lan_devices (last_seen_at);

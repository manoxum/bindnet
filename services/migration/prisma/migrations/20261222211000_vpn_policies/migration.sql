-- VPN do hotspot (Rede local -> VPN, ver SoT/vpn.md): configuracao unica
-- (linha id=1) e a politica de cada dispositivo (MAC). Perfis e catalogo
-- vivem no volume do vpn-egress, nao aqui.
CREATE TABLE IF NOT EXISTS vpn_settings ();
ALTER TABLE vpn_settings ADD COLUMN IF NOT EXISTS id INTEGER PRIMARY KEY DEFAULT 1;
ALTER TABLE vpn_settings ADD COLUMN IF NOT EXISTS enabled BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE vpn_settings ADD COLUMN IF NOT EXISTS default_policy TEXT NOT NULL DEFAULT '{"mode":"direct"}';
ALTER TABLE vpn_settings ADD COLUMN IF NOT EXISTS dns TEXT NOT NULL DEFAULT '1.1.1.1';
ALTER TABLE vpn_settings ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;

CREATE TABLE IF NOT EXISTS hotspot_device_vpn ();
ALTER TABLE hotspot_device_vpn ADD COLUMN IF NOT EXISTS mac TEXT PRIMARY KEY;
ALTER TABLE hotspot_device_vpn ADD COLUMN IF NOT EXISTS policy TEXT NOT NULL DEFAULT '{"mode":"direct"}';
ALTER TABLE hotspot_device_vpn ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;

-- Perfis dinamicos de VPN (Rede local -> VPN -> Perfis): fontes por ordem de
-- prioridade (paises e perfis .ovpn importados) e provedores permitidos.
-- Um dispositivo ou o padrao do hotspot aponta para eles (politica "dynamic").
CREATE TABLE IF NOT EXISTS vpn_dynamic_profiles ();
ALTER TABLE vpn_dynamic_profiles ADD COLUMN IF NOT EXISTS id TEXT PRIMARY KEY;
ALTER TABLE vpn_dynamic_profiles ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
ALTER TABLE vpn_dynamic_profiles ADD COLUMN IF NOT EXISTS sources TEXT NOT NULL DEFAULT '[]';
ALTER TABLE vpn_dynamic_profiles ADD COLUMN IF NOT EXISTS providers TEXT NOT NULL DEFAULT '[]';
ALTER TABLE vpn_dynamic_profiles ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;

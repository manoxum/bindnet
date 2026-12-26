-- Senha de acesso remoto de cada no (SoT/remote-control.md): guarda-se a chave
-- derivada, nunca a senha.
CREATE TABLE IF NOT EXISTS mesh_remote_password ();
ALTER TABLE mesh_remote_password ADD COLUMN IF NOT EXISTS pairing_id UUID PRIMARY KEY REFERENCES mesh_pairings(id) ON DELETE CASCADE;
ALTER TABLE mesh_remote_password ADD COLUMN IF NOT EXISTS access_key TEXT NOT NULL DEFAULT '';
ALTER TABLE mesh_remote_password ADD COLUMN IF NOT EXISTS screen BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE mesh_remote_password ADD COLUMN IF NOT EXISTS failures INTEGER NOT NULL DEFAULT 0;
ALTER TABLE mesh_remote_password ADD COLUMN IF NOT EXISTS locked_until TIMESTAMPTZ;
ALTER TABLE mesh_remote_password ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;

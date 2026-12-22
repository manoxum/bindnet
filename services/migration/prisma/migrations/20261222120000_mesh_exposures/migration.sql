-- Servicos locais publicados na malha Bindnet com um nome sob a zona da
-- malha (ver services/backend/internal/exposure).
CREATE TABLE IF NOT EXISTS mesh_exposures ();
ALTER TABLE mesh_exposures ADD COLUMN IF NOT EXISTS id UUID PRIMARY KEY DEFAULT gen_random_uuid();
ALTER TABLE mesh_exposures ADD COLUMN IF NOT EXISTS fqdn TEXT NOT NULL UNIQUE;
ALTER TABLE mesh_exposures ADD COLUMN IF NOT EXISTS service TEXT NOT NULL;
ALTER TABLE mesh_exposures ADD COLUMN IF NOT EXISTS source TEXT NOT NULL DEFAULT 'manual';
ALTER TABLE mesh_exposures ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;

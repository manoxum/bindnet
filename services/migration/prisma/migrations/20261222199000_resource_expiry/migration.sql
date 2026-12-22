-- Links de pre-visualizacao: um recurso Pangolin gerido pode ter validade.
-- Ao expirar, o backend remove-o do Pangolin e do cadastro local (ver
-- services/backend/internal/pangolin/resource_expiry.go). NULL = permanente.
ALTER TABLE pangolin_account_resources ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ;
CREATE INDEX IF NOT EXISTS pangolin_account_resources_expiry_idx ON pangolin_account_resources (expires_at) WHERE expires_at IS NOT NULL;

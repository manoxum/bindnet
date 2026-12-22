-- Sites publicados por aplicacoes integradas (KaxaFirme) atraves da API
-- /api/integrations/v1/sites (ver services/backend/internal/integrationsites).
-- O Bindnet gera a configuracao, emite/renova o certificado e remove tudo
-- quando a aplicacao pede ou quando o token e revogado.
CREATE TABLE IF NOT EXISTS integration_sites ();
-- Nome do ficheiro no nginx (kxf-<ref>), escolhido pelo Bindnet.
ALTER TABLE integration_sites ADD COLUMN IF NOT EXISTS name TEXT PRIMARY KEY;
-- Id da publicacao na aplicacao.
ALTER TABLE integration_sites ADD COLUMN IF NOT EXISTS ref TEXT NOT NULL DEFAULT '';
ALTER TABLE integration_sites ADD COLUMN IF NOT EXISTS token_id TEXT NOT NULL DEFAULT '';
ALTER TABLE integration_sites ADD COLUMN IF NOT EXISTS domains TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE integration_sites ADD COLUMN IF NOT EXISTS ssl TEXT NOT NULL DEFAULT 'none';
-- Pedido validado (Spec), para voltar a gerar o site na renovacao.
ALTER TABLE integration_sites ADD COLUMN IF NOT EXISTS spec JSONB NOT NULL DEFAULT '{}';
ALTER TABLE integration_sites ADD COLUMN IF NOT EXISTS cert_name TEXT NOT NULL DEFAULT '';
ALTER TABLE integration_sites ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
ALTER TABLE integration_sites ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
CREATE INDEX IF NOT EXISTS integration_sites_token_idx ON integration_sites (token_id);

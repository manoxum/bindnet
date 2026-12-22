-- Integracao automatica de aplicacoes compativeis (Integracoes ->
-- Aplicacoes, ver services/backend/internal/apps): uma linha por
-- aplicacao integrada, com o dominio local, o site nginx gerado e o token
-- de integracao emitido para ela (quando a aplicacao consome a API).
CREATE TABLE IF NOT EXISTS app_integrations (
  app_id TEXT PRIMARY KEY,
  container TEXT NOT NULL DEFAULT '',
  domain TEXT NOT NULL,
  token_id TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'integrated',
  last_error TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

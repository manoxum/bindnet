-- Sites do nginx desativados por uma integracao de aplicacao para dar
-- lugar ao site gerado (ex.: uma integracao manual anterior com o mesmo
-- dominio). Lista separada por virgulas; voltam a ser ativados quando a
-- integracao e removida (ver services/backend/internal/apps/conflict.go).
ALTER TABLE app_integrations ADD COLUMN IF NOT EXISTS replaced_sites TEXT NOT NULL DEFAULT '';

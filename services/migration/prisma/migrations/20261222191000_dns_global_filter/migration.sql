-- Filtro DNS global (DNS e conteudo -> Filtros, ver
-- services/backend/internal/dns/global_filter*.go): bloqueio de anuncios e
-- rastreadores para TODOS os clientes do dns-provider (LAN, host,
-- containers e hotspot), alem dos planos por perfil/dispositivo do hotspot.
CREATE TABLE IF NOT EXISTS dns_global_filter ();
ALTER TABLE dns_global_filter ADD COLUMN IF NOT EXISTS id INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1);
ALTER TABLE dns_global_filter ADD COLUMN IF NOT EXISTS enabled BOOLEAN NOT NULL DEFAULT false;
-- Slugs de hotspot_content_categories, separados por virgula.
ALTER TABLE dns_global_filter ADD COLUMN IF NOT EXISTS block_categories TEXT NOT NULL DEFAULT 'ads,tracking';
-- Dominios (um por linha); cobrem subdominios por sufixo.
ALTER TABLE dns_global_filter ADD COLUMN IF NOT EXISTS block_domains TEXT NOT NULL DEFAULT '';
ALTER TABLE dns_global_filter ADD COLUMN IF NOT EXISTS allow_domains TEXT NOT NULL DEFAULT '';
ALTER TABLE dns_global_filter ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
INSERT INTO dns_global_filter (id) VALUES (1) ON CONFLICT (id) DO NOTHING;

-- Lista dedicada de rastreadores (The Block List Project, formato hosts).
INSERT INTO "hotspot_content_categories" ("slug", "name", "source_urls") VALUES
  ('tracking', 'Rastreadores e telemetria', 'https://blocklistproject.github.io/Lists/tracking.txt')
ON CONFLICT ("slug") DO NOTHING;

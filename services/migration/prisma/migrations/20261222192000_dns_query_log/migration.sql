-- Registo de consultas DNS (DNS e conteudo -> Consultas DNS, ver
-- services/worker/dns/internal/querylog e services/backend/internal/dnslog).
-- Desligado por omissao: so grava depois de o operador ativar no painel.
CREATE TABLE IF NOT EXISTS dns_query_log_config ();
ALTER TABLE dns_query_log_config ADD COLUMN IF NOT EXISTS id INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1);
ALTER TABLE dns_query_log_config ADD COLUMN IF NOT EXISTS enabled BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE dns_query_log_config ADD COLUMN IF NOT EXISTS retention_hours INTEGER NOT NULL DEFAULT 24;
ALTER TABLE dns_query_log_config ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
INSERT INTO dns_query_log_config (id) VALUES (1) ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS dns_query_log ();
ALTER TABLE dns_query_log ADD COLUMN IF NOT EXISTS id BIGSERIAL PRIMARY KEY;
ALTER TABLE dns_query_log ADD COLUMN IF NOT EXISTS at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
ALTER TABLE dns_query_log ADD COLUMN IF NOT EXISTS client_ip TEXT NOT NULL DEFAULT '';
-- host | container | lan | hotspot
ALTER TABLE dns_query_log ADD COLUMN IF NOT EXISTS view TEXT NOT NULL DEFAULT '';
ALTER TABLE dns_query_log ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
ALTER TABLE dns_query_log ADD COLUMN IF NOT EXISTS qtype TEXT NOT NULL DEFAULT '';
ALTER TABLE dns_query_log ADD COLUMN IF NOT EXISTS rcode TEXT NOT NULL DEFAULT '';
-- local | mesh | public | blocked | nxdomain
ALTER TABLE dns_query_log ADD COLUMN IF NOT EXISTS kind TEXT NOT NULL DEFAULT '';
ALTER TABLE dns_query_log ADD COLUMN IF NOT EXISTS duration_ms INTEGER NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS dns_query_log_at_idx ON dns_query_log (at);

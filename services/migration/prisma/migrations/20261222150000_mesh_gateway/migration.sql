-- Gateway reverso da malha pelo Pangolin (ver services/backend/internal/meshtunnel/gateway*.go):
-- um recurso Pangolin escolhido no painel passa a ser a entrada publica deste
-- Bindnet; os vizinhos usam-no como caminho alternativo (ou unico, quando o
-- no esta remoto) para chegar aos servicos deste no.

-- Recurso Pangolin escolhido como endereco deste Bindnet (no maximo um).
CREATE TABLE IF NOT EXISTS mesh_gateway ();
ALTER TABLE mesh_gateway ADD COLUMN IF NOT EXISTS id INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1);
ALTER TABLE mesh_gateway ADD COLUMN IF NOT EXISTS account_id TEXT NOT NULL DEFAULT '';
ALTER TABLE mesh_gateway ADD COLUMN IF NOT EXISTS resource_id INTEGER NOT NULL DEFAULT 0;
ALTER TABLE mesh_gateway ADD COLUMN IF NOT EXISTS public_url TEXT NOT NULL DEFAULT '';
ALTER TABLE mesh_gateway ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;

-- Gateway do dono de cada rota, anunciado pela malha junto com a rota.
ALTER TABLE discover_routes ADD COLUMN IF NOT EXISTS owner_gateway TEXT NOT NULL DEFAULT '';

-- Gateway usado pelo site de tunel quando nenhum canal direto responde.
ALTER TABLE mesh_tunnels ADD COLUMN IF NOT EXISTS gateway TEXT NOT NULL DEFAULT '';

-- Gateway informado por um Bindnet encontrado na busca.
ALTER TABLE discover_peers ADD COLUMN IF NOT EXISTS gateway TEXT NOT NULL DEFAULT '';

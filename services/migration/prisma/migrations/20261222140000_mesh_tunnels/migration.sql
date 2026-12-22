-- Tunel local para os Bindnets remotos (ver services/backend/internal/meshtunnel):
-- os nomes de outro no resolvem para um IP local e o nginx deste no reparte
-- os pedidos pelos canais (IPs) desse no.

-- Todos os canais do vizinho por onde a rota chega (antes so em memoria).
ALTER TABLE discover_routes ADD COLUMN IF NOT EXISTS next_hops TEXT[] NOT NULL DEFAULT '{}';

-- Zonas remotas com site de tunel ativo no nginx; o dns-provider so responde
-- com IP local para nomes cobertos por estas zonas.
CREATE TABLE IF NOT EXISTS mesh_tunnels ();
ALTER TABLE mesh_tunnels ADD COLUMN IF NOT EXISTS id UUID PRIMARY KEY DEFAULT gen_random_uuid();
ALTER TABLE mesh_tunnels ADD COLUMN IF NOT EXISTS domain TEXT NOT NULL UNIQUE;
ALTER TABLE mesh_tunnels ADD COLUMN IF NOT EXISTS owner TEXT NOT NULL DEFAULT '';
ALTER TABLE mesh_tunnels ADD COLUMN IF NOT EXISTS hops TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE mesh_tunnels ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;

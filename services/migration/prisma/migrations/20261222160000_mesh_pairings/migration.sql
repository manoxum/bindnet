-- Emparelhamento entre Bindnets (ver services/backend/internal/pairing):
-- um lado emite o pedido, o outro aceita ou recusa; cada lado decide so o que
-- oferece (servicos expostos que o outro pode consumir) e se consome os do
-- outro, com validade propria (vale a menor). Qualquer lado revoga quando
-- quiser. So emparelhamentos ativos trocam rotas, tuneis e acessos.
CREATE TABLE IF NOT EXISTS mesh_pairings ();
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS id UUID PRIMARY KEY;
-- issuer: este no emitiu o pedido; receiver: este no recebeu-o.
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS role TEXT NOT NULL DEFAULT 'issuer';
-- pending_out | pending_in | active | declined_local | declined_remote |
-- cancelled_local | cancelled_remote | revoked_local | revoked_remote
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS state TEXT NOT NULL DEFAULT 'pending_out';
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS peer_fingerprint TEXT NOT NULL DEFAULT '';
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS peer_name TEXT NOT NULL DEFAULT '';
-- Canais do outro no: host:porta da descoberta e/ou URL do gateway.
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS channels TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS peer_gateway TEXT NOT NULL DEFAULT '';
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS peer_ca TEXT NOT NULL DEFAULT '';
-- Chaves X25519 (hex): a partilhada assina os pedidos entre os dois nos.
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS private_key TEXT NOT NULL DEFAULT '';
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS public_key TEXT NOT NULL DEFAULT '';
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS peer_public_key TEXT NOT NULL DEFAULT '';
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS shared_key TEXT NOT NULL DEFAULT '';
-- O que este no oferece ao outro e o que o outro oferece a este.
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS offer_enabled BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS offer_services TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS peer_offer_enabled BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS peer_offer_services TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ;
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS peer_expires_at TIMESTAMPTZ;
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS last_contact_at TIMESTAMPTZ;
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS last_error TEXT NOT NULL DEFAULT '';
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
CREATE INDEX IF NOT EXISTS mesh_pairings_peer_fingerprint_idx ON mesh_pairings (peer_fingerprint);

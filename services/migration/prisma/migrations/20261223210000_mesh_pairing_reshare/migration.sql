-- Servicos que o dono deixa o consumidor repartilhar (saltos A->B->C): subconjunto da oferta.
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS offer_reshare_services TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS peer_offer_reshare_services TEXT[] NOT NULL DEFAULT '{}';

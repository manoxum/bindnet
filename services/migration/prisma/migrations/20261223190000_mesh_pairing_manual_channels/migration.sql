-- Canais acrescentados a mao a um emparelhamento («reforco de canal»): sobrevivem a
-- sincronizacao, que substitui so os canais anunciados pelo outro.
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS manual_channels TEXT[] NOT NULL DEFAULT '{}';

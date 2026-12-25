-- Celular emparelhado com acesso a tudo o que este computador resolve, incluindo o que aparecer depois.
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS offer_all BOOLEAN NOT NULL DEFAULT false;

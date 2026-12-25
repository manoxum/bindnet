-- Celular (app Android) como no da malha: so consome, nao recebe ligacoes; a aceitacao fica guardada para ele a ler.
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS mobile BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE mesh_pairings ADD COLUMN IF NOT EXISTS mobile_accept TEXT NOT NULL DEFAULT '';

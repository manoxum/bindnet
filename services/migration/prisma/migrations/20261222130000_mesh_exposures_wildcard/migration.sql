-- Exposicoes de servicos do tipo zona (*.servico): atendem tambem *.fqdn.
ALTER TABLE mesh_exposures ADD COLUMN IF NOT EXISTS wildcard BOOLEAN NOT NULL DEFAULT false;

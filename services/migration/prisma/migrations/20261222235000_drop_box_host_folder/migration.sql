-- Pasta do host (relativa a BINDNET_HOST_FILES_DIR) para onde uma caixa de
-- rececao copia os ficheiros recebidos ('' = so no painel, '.' = a raiz).
ALTER TABLE file_drop_boxes ADD COLUMN IF NOT EXISTS host_folder TEXT NOT NULL DEFAULT '';

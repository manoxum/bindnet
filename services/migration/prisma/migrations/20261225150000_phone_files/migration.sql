-- Ficheiros que o dono enviou a um celular emparelhado. O celular nao recebe
-- ligacoes: ficam aqui em fila e e ele que os vem buscar (fetched_at).
-- pairing_id sem chave estrangeira, como em peer_files_in: o restauro de uma
-- copia de seguranca esvazia mesh_pairings.
CREATE TABLE IF NOT EXISTS phone_files_out (
    pairing_id TEXT NOT NULL,
    file_id UUID NOT NULL REFERENCES shared_files(id) ON DELETE CASCADE,
    sent_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    fetched_at TIMESTAMPTZ,
    PRIMARY KEY (pairing_id, file_id)
);

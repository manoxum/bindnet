-- Ficheiros de um no da malha (ou de outro celular) para um celular deste
-- computador, que serve de ponte. from_* vazio = enviado pelo dono no painel.
ALTER TABLE phone_files_out ADD COLUMN IF NOT EXISTS from_pairing TEXT NOT NULL DEFAULT '';
ALTER TABLE phone_files_out ADD COLUMN IF NOT EXISTS from_name TEXT NOT NULL DEFAULT '';

-- Celulares que aceitam receber ficheiros dos outros nos da malha: escolha
-- feita no app. Sem linha, o celular so troca com o seu computador.
CREATE TABLE IF NOT EXISTS phone_mesh_visibility (
    pairing_id TEXT PRIMARY KEY,
    visible BOOLEAN NOT NULL DEFAULT FALSE
);

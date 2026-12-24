-- Conta dedicada do SSH pela malha. A migracao 20261224000000_mesh_ssh chegou a
-- ser aplicada sem estas colunas; ADD COLUMN IF NOT EXISTS repara essas bases e
-- nao faz nada nas que ja as tem.
ALTER TABLE "mesh_ssh_peers" ADD COLUMN IF NOT EXISTS "username" TEXT NOT NULL DEFAULT '';
ALTER TABLE "mesh_ssh_peers" ADD COLUMN IF NOT EXISTS "password_hash" TEXT NOT NULL DEFAULT '';
ALTER TABLE "mesh_ssh_peers" ADD COLUMN IF NOT EXISTS "host_user" TEXT NOT NULL DEFAULT '';
ALTER TABLE "mesh_ssh_peers" ADD COLUMN IF NOT EXISTS "start_dir" TEXT NOT NULL DEFAULT '';

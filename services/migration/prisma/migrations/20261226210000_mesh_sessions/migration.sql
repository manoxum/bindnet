-- Tres sessoes por emparelhamento, cada uma com a sua validade: servicos
-- (offer_expires_at), controle remoto (mesh_remote_control) e ecra externo
-- (mesh_external_display, com a mesma forma). E senhas de acesso centrais,
-- ligadas a um ou varios nos.
ALTER TABLE "mesh_pairings" ADD COLUMN IF NOT EXISTS "offer_expires_at" TIMESTAMPTZ;

CREATE TABLE IF NOT EXISTS "mesh_external_display" ();
ALTER TABLE "mesh_external_display" ADD COLUMN IF NOT EXISTS "pairing_id" UUID NOT NULL
    CONSTRAINT "mesh_external_display_pkey" PRIMARY KEY
    CONSTRAINT "mesh_external_display_pairing_id_fkey" REFERENCES "mesh_pairings"("id") ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE "mesh_external_display" ADD COLUMN IF NOT EXISTS "grant_id" TEXT NOT NULL DEFAULT '';
ALTER TABLE "mesh_external_display" ADD COLUMN IF NOT EXISTS "state" TEXT NOT NULL DEFAULT 'none';
ALTER TABLE "mesh_external_display" ADD COLUMN IF NOT EXISTS "mode" TEXT NOT NULL DEFAULT '';
ALTER TABLE "mesh_external_display" ADD COLUMN IF NOT EXISTS "minutes" INTEGER NOT NULL DEFAULT 0;
ALTER TABLE "mesh_external_display" ADD COLUMN IF NOT EXISTS "screen" BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE "mesh_external_display" ADD COLUMN IF NOT EXISTS "expires_at" TIMESTAMPTZ;
ALTER TABLE "mesh_external_display" ADD COLUMN IF NOT EXISTS "notice" BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE "mesh_external_display" ADD COLUMN IF NOT EXISTS "enabled" BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE "mesh_external_display" ADD COLUMN IF NOT EXISTS "side" TEXT NOT NULL DEFAULT '';
ALTER TABLE "mesh_external_display" ADD COLUMN IF NOT EXISTS "position" INTEGER NOT NULL DEFAULT 0;
ALTER TABLE "mesh_external_display" ADD COLUMN IF NOT EXISTS "clipboard" BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE "mesh_external_display" ADD COLUMN IF NOT EXISTS "adb_serial" TEXT NOT NULL DEFAULT '';
ALTER TABLE "mesh_external_display" ADD COLUMN IF NOT EXISTS "updated_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;

CREATE TABLE IF NOT EXISTS "mesh_access_password" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid() CONSTRAINT "mesh_access_password_pkey" PRIMARY KEY,
    "name" TEXT NOT NULL DEFAULT '',
    "secret" TEXT NOT NULL DEFAULT '',
    "screen" BOOLEAN NOT NULL DEFAULT false,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
ALTER TABLE "mesh_remote_password" ADD COLUMN IF NOT EXISTS "password_id" UUID
    CONSTRAINT "mesh_remote_password_password_id_fkey" REFERENCES "mesh_access_password"("id") ON DELETE CASCADE ON UPDATE CASCADE;

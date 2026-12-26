-- Emparelhamento de controle: um acordo proprio por cima de um no ja
-- emparelhado, com pedido, aceitacao, validade e fim separados dos servicos e
-- ficheiros (SoT/remote-control.md). Tudo visto deste lado.
-- state: none | planned | pending_out | pending_in | active | declined | ended
-- mode: receive | send | both. minutes: duracao pedida, contada da aceitacao
-- (0 = enquanto durar o emparelhamento). screen: inclui ver o ecra e ouvir o som.
-- notice: falta avisar o outro do fim.
-- side: borda deste ecra que leva ao no (left | right | top | bottom).
CREATE TABLE IF NOT EXISTS "mesh_remote_control" ();
ALTER TABLE "mesh_remote_control" ADD COLUMN IF NOT EXISTS "pairing_id" UUID NOT NULL
    CONSTRAINT "mesh_remote_control_pkey" PRIMARY KEY
    CONSTRAINT "mesh_remote_control_pairing_id_fkey" REFERENCES "mesh_pairings"("id") ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE "mesh_remote_control" ADD COLUMN IF NOT EXISTS "grant_id" TEXT NOT NULL DEFAULT '';
ALTER TABLE "mesh_remote_control" ADD COLUMN IF NOT EXISTS "state" TEXT NOT NULL DEFAULT 'none';
ALTER TABLE "mesh_remote_control" ADD COLUMN IF NOT EXISTS "mode" TEXT NOT NULL DEFAULT '';
ALTER TABLE "mesh_remote_control" ADD COLUMN IF NOT EXISTS "minutes" INTEGER NOT NULL DEFAULT 0;
ALTER TABLE "mesh_remote_control" ADD COLUMN IF NOT EXISTS "screen" BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE "mesh_remote_control" ADD COLUMN IF NOT EXISTS "expires_at" TIMESTAMPTZ;
ALTER TABLE "mesh_remote_control" ADD COLUMN IF NOT EXISTS "notice" BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE "mesh_remote_control" ADD COLUMN IF NOT EXISTS "enabled" BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE "mesh_remote_control" ADD COLUMN IF NOT EXISTS "side" TEXT NOT NULL DEFAULT '';
ALTER TABLE "mesh_remote_control" ADD COLUMN IF NOT EXISTS "position" INTEGER NOT NULL DEFAULT 0;
ALTER TABLE "mesh_remote_control" ADD COLUMN IF NOT EXISTS "clipboard" BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE "mesh_remote_control" ADD COLUMN IF NOT EXISTS "adb_serial" TEXT NOT NULL DEFAULT '';
ALTER TABLE "mesh_remote_control" ADD COLUMN IF NOT EXISTS "updated_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;

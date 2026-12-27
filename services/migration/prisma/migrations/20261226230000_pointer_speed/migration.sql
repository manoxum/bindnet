-- Velocidade do ponteiro por no, em percentagem; 0 = automatica.
ALTER TABLE "mesh_remote_control" ADD COLUMN IF NOT EXISTS "pointer_speed" INTEGER NOT NULL DEFAULT 0;
ALTER TABLE "mesh_external_display" ADD COLUMN IF NOT EXISTS "pointer_speed" INTEGER NOT NULL DEFAULT 0;

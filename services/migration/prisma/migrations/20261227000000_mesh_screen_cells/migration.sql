ALTER TABLE "mesh_remote_control" ADD COLUMN IF NOT EXISTS "screen_cells" TEXT NOT NULL DEFAULT '';
ALTER TABLE "mesh_external_display" ADD COLUMN IF NOT EXISTS "screen_cells" TEXT NOT NULL DEFAULT '';

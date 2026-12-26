-- A tabela entrou na 20261224000000_mesh_ssh depois de essa migration já estar
-- aplicada em algumas instalações, onde por isso nunca foi criada (GET
-- /api/mesh/ssh respondia 500). Onde já existe, nada muda.
CREATE TABLE IF NOT EXISTS "mesh_ssh_gateway" ();
ALTER TABLE "mesh_ssh_gateway" ADD COLUMN IF NOT EXISTS "id" INTEGER NOT NULL DEFAULT 1
    CONSTRAINT "mesh_ssh_gateway_pkey" PRIMARY KEY
    CONSTRAINT "mesh_ssh_gateway_single" CHECK ("id" = 1);
ALTER TABLE "mesh_ssh_gateway" ADD COLUMN IF NOT EXISTS "host_key" TEXT NOT NULL;
ALTER TABLE "mesh_ssh_gateway" ADD COLUMN IF NOT EXISTS "client_key" TEXT NOT NULL;

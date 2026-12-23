-- SSH pela malha: por emparelhamento, este no oferece (ou nao) o seu SSH ao
-- outro, com aprovacao de cada ligacao (ou sem ela para um no de confianca), e
-- pode abrir uma porta local que liga ao SSH do outro.
CREATE TABLE "mesh_ssh_peers" (
    "pairing_id" UUID NOT NULL,
    "offer" BOOLEAN NOT NULL DEFAULT false,
    "trusted" BOOLEAN NOT NULL DEFAULT false,
    "target" TEXT NOT NULL DEFAULT '10.91.0.1:22',
    "forward_port" INTEGER NOT NULL DEFAULT 0,
    -- Conta dedicada do no: entra no gateway SSH do Bindnet com este utilizador e
    -- senha (guardada so como hash) e o Bindnet liga ao sshd do host como host_user,
    -- a comecar em start_dir (vazio = pasta pessoal desse utilizador).
    "username" TEXT NOT NULL DEFAULT '',
    "password_hash" TEXT NOT NULL DEFAULT '',
    "host_user" TEXT NOT NULL DEFAULT '',
    "start_dir" TEXT NOT NULL DEFAULT '',
    "updated_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT "mesh_ssh_peers_pkey" PRIMARY KEY ("pairing_id"),
    CONSTRAINT "mesh_ssh_peers_pairing_fkey" FOREIGN KEY ("pairing_id") REFERENCES "mesh_pairings"("id") ON DELETE CASCADE
);

CREATE TABLE "mesh_ssh_requests" (
    "id" BIGSERIAL NOT NULL,
    "pairing_id" UUID NOT NULL,
    "state" TEXT NOT NULL DEFAULT 'pending',
    "decided_by" TEXT NOT NULL DEFAULT '',
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "decided_at" TIMESTAMPTZ,
    CONSTRAINT "mesh_ssh_requests_pkey" PRIMARY KEY ("id"),
    CONSTRAINT "mesh_ssh_requests_pairing_fkey" FOREIGN KEY ("pairing_id") REFERENCES "mesh_pairings"("id") ON DELETE CASCADE
);
CREATE INDEX "mesh_ssh_requests_created_idx" ON "mesh_ssh_requests"("created_at");

-- Chaves do gateway SSH deste Bindnet (uma linha): a do servidor e a que o Bindnet
-- usa para entrar no sshd do host (o dono autoriza a publica uma vez).
CREATE TABLE "mesh_ssh_gateway" (
    "id" INTEGER NOT NULL DEFAULT 1,
    "host_key" TEXT NOT NULL,
    "client_key" TEXT NOT NULL,
    CONSTRAINT "mesh_ssh_gateway_pkey" PRIMARY KEY ("id"),
    CONSTRAINT "mesh_ssh_gateway_single" CHECK ("id" = 1)
);

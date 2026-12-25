-- VPN do servidor para um celular emparelhado: ele pede, o dono decide no painel.
-- state: requested | allowed | denied. policy: JSON da politica fixada pelo dono;
-- vazio = o celular escolhe o pais (country; vazio = automatico).
CREATE TABLE IF NOT EXISTS mesh_mobile_vpn (
    pairing_id UUID PRIMARY KEY REFERENCES mesh_pairings(id) ON DELETE CASCADE,
    state TEXT NOT NULL,
    policy TEXT NOT NULL DEFAULT '',
    country TEXT NOT NULL DEFAULT '',
    requested_at TIMESTAMPTZ,
    decided_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

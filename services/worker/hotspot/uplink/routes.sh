#!/usr/bin/env bash
# routes.sh - regras e rota da tabela dedicada do uplink. Sourced pelo
# entrypoint.sh antes de uplink.sh.

# Roteamento por politica: o MASQUERADE "-o <iface>" sozinho NAO muda
# por onde o trafego sai - quem decide e a tabela de rotas do host, e
# com duas rotas default simultaneas (ex.: Ethernet metric 100 +
# Wi-Fi metric 600) o kernel continuaria saindo pela de menor metric,
# ignorando a fonte escolhida aqui. As duas ip rules abaixo fazem o
# trafego do HOTSPOT_CIDR resolver destinos locais/LAN pela tabela
# main normalmente (suppress_prefixlength 0 ignora SO as rotas default
# dela) e buscar a rota default na tabela dedicada - que aponta sempre
# pra fonte de internet escolhida. "91" ecoa o prefixo interno
# 10.91.x do stack; as prioridades ficam antes da main (32766).
UPLINK_ROUTE_TABLE=91
UPLINK_RULE_PRIORITY_LOCAL=30090
UPLINK_RULE_PRIORITY_DEFAULT=30091

ensure_bindnet_uplink_ip_rules() {
  if ! ip rule show | grep -q "^${UPLINK_RULE_PRIORITY_LOCAL}:"; then
    ip rule add priority "${UPLINK_RULE_PRIORITY_LOCAL}" from "${HOTSPOT_CIDR}" lookup main suppress_prefixlength 0
  fi
  if ! ip rule show | grep -q "^${UPLINK_RULE_PRIORITY_DEFAULT}:"; then
    ip rule add priority "${UPLINK_RULE_PRIORITY_DEFAULT}" from "${HOTSPOT_CIDR}" lookup "${UPLINK_ROUTE_TABLE}"
  fi
}

apply_bindnet_uplink_route() {
  local iface="$1"
  local gateway
  gateway="$(ip -4 route show default dev "${iface}" 2>/dev/null \
    | awk '{ for (i = 1; i < NF; i++) if ($i == "via") { print $(i + 1); exit } }')"
  if [[ -n "${gateway}" ]]; then
    ip route replace default via "${gateway}" dev "${iface}" table "${UPLINK_ROUTE_TABLE}"
  else
    # Sem gateway conhecido na main (ex.: link ponto-a-ponto ou ainda
    # sem rota default): rota direta pelo proprio device.
    ip route replace default dev "${iface}" table "${UPLINK_ROUTE_TABLE}"
  fi
  # Fluxos ja estabelecidos ficariam presos ao SNAT/rota antigos pelo
  # conntrack mesmo com a rota nova - derruba as entradas dos clientes
  # do hotspot pra que reconectem ja pela fonte nova. Best-effort: sem
  # o binario conntrack, os fluxos antigos so expiram sozinhos.
  conntrack -D -s "${HOTSPOT_CIDR}" >/dev/null 2>&1 || true
}

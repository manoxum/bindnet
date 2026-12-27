#!/usr/bin/env bash
# uplink.sh - mecanica do uplink virtual estavel (bn-uplink) do
# hotspot: NAT/forward + roteamento por politica para a fonte real de
# internet. A decisao de QUANDO trocar a fonte (saude, failover,
# mudanca pelo painel) mora em uplink_monitor.sh. Sourced pelo
# entrypoint.sh depois de interfaces.sh (usa
# is_real_internet_interface e as variaveis
# BINDNET_UPLINK_INTERFACE/UPLINK_MONITOR_INTERVAL de la).
# As rotas moram em routes.sh e as chains em iptables.sh, ambos sourced antes.

apply_bindnet_uplink_rules() {
  local iface="$1"

  is_real_internet_interface "${iface}" || return 1
  ensure_bindnet_uplink_chains

  iptables -w -F "${UPLINK_FILTER_CHAIN}"
  iptables -w -t nat -F "${UPLINK_NAT_CHAIN}"
  iptables -w -A "${UPLINK_FILTER_CHAIN}" -s "${HOTSPOT_CIDR}" -o "${iface}" -j ACCEPT
  iptables -w -A "${UPLINK_FILTER_CHAIN}" -i "${iface}" -d "${HOTSPOT_CIDR}" -m conntrack --ctstate RELATED,ESTABLISHED -j ACCEPT
  iptables -w -t nat -A "${UPLINK_NAT_CHAIN}" -s "${HOTSPOT_CIDR}" -o "${iface}" -j MASQUERADE

  ensure_bindnet_uplink_ip_rules
  apply_bindnet_uplink_route "${iface}"

  REAL_INTERNET_INTERFACE="${iface}"
  INTERNET_INTERFACE="${iface}"
  local interface_display="${REAL_INTERNET_INTERFACE}"
  [[ "${INTERNET_STRATEGY}" == "auto" ]] && interface_display="auto (${REAL_INTERNET_INTERFACE})"
  log "Fonte real de internet do hotspot: ${interface_display}; create_ap recebe uplink virtual estavel ${CREATE_AP_INTERNET_INTERFACE}."
}

setup_bindnet_virtual_uplink() {
  validate_real_internet_interface

  if ! ip link show "${BINDNET_UPLINK_INTERFACE}" >/dev/null 2>&1; then
    ip link add "${BINDNET_UPLINK_INTERFACE}" type dummy || return 1
  fi
  # Configura antes de subir a dummy. Um IPv6 link-local aqui seria
  # interpretado pelo navegador do host como mudanca da propria rede.
  ip link set "${BINDNET_UPLINK_INTERFACE}" addrgenmode none || return 1
  # 3 (IFAPROT_KERNEL_LL) tambem remove o endereco automatico que uma
  # versao anterior possa ter deixado numa dummy ja existente.
  ip -6 address flush dev "${BINDNET_UPLINK_INTERFACE}" scope link proto 3 || return 1
  ip link set "${BINDNET_UPLINK_INTERFACE}" up || return 1
  sysctl -w net.ipv4.ip_forward=1 >/dev/null

  if ! apply_bindnet_uplink_rules "${REAL_INTERNET_INTERFACE}"; then
    log "ERRO: nao foi possivel aplicar NAT/forward para ${REAL_INTERNET_INTERFACE}."
    exit 1
  fi
}

# db_internet_strategy le o INTERNET_INTERFACE atual direto do banco -
# e o que permite o painel trocar a fonte de uplink com o hotspot no
# ar: como o create_ap so conhece o uplink virtual bn-uplink, mudar a
# fonte real e so retrocear o NAT, nunca reiniciar o AP. Vazio em
# falha de banco (o chamador mantem o valor atual).
db_internet_strategy() {
  psql_hotspot -Atqc "SELECT value FROM hotspot_config WHERE key = 'INTERNET_INTERFACE'" 2>/dev/null || true
}

# refresh_internet_strategy_from_db realinha INTERNET_INTERFACE/
# INTERNET_STRATEGY/REAL_INTERNET_INTERFACE deste processo com o banco
# - chamada por attempt_hotspot_cycle (entrypoint.sh) antes de cada
# rodada: um retry pos-queda deve raciocinar (modo W2W ou nao, uplink
# de qual placa) com a fonte que o painel escolheu por ultimo, nao com
# a que estava valendo quando o processo nasceu.
refresh_internet_strategy_from_db() {
  local desired
  desired="$(db_internet_strategy)"
  [[ -n "${desired}" && "${desired}" != "${INTERNET_STRATEGY}" ]] || return 0
  log "INTERNET_INTERFACE mudou no painel: ${INTERNET_STRATEGY} -> ${desired}; adotando o novo valor nesta tentativa."
  INTERNET_INTERFACE="${desired}"
  INTERNET_STRATEGY="${desired}"
  resolve_internet_interface
}

# start_uplink_monitor (e toda a logica de saude/failover/troca pelo
# painel) mora em uplink_monitor.sh - ver o comentario no topo de la.

cleanup_bindnet_uplink() {
  if [[ -n "${UPLINK_MONITOR_PID:-}" ]]; then
    kill "${UPLINK_MONITOR_PID}" >/dev/null 2>&1 || true
    wait "${UPLINK_MONITOR_PID}" >/dev/null 2>&1 || true
    UPLINK_MONITOR_PID=""
  fi

  remove_iptables_jump "" "FORWARD" "${UPLINK_FILTER_CHAIN}"
  remove_iptables_jump "nat" "POSTROUTING" "${UPLINK_NAT_CHAIN}"
  iptables -w -F "${UPLINK_FILTER_CHAIN}" >/dev/null 2>&1 || true
  iptables -w -X "${UPLINK_FILTER_CHAIN}" >/dev/null 2>&1 || true
  iptables -w -t nat -F "${UPLINK_NAT_CHAIN}" >/dev/null 2>&1 || true
  iptables -w -t nat -X "${UPLINK_NAT_CHAIN}" >/dev/null 2>&1 || true

  ip rule del priority "${UPLINK_RULE_PRIORITY_LOCAL}" >/dev/null 2>&1 || true
  ip rule del priority "${UPLINK_RULE_PRIORITY_DEFAULT}" >/dev/null 2>&1 || true
  ip route flush table "${UPLINK_ROUTE_TABLE}" >/dev/null 2>&1 || true

  ip link delete "${BINDNET_UPLINK_INTERFACE}" >/dev/null 2>&1 || true
}

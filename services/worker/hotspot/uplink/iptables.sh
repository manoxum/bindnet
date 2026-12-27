#!/usr/bin/env bash
# iptables.sh - chains BINDNET-HOTSPOT do uplink. Sourced pelo entrypoint.sh
# antes de uplink.sh.

UPLINK_FILTER_CHAIN="BINDNET-HOTSPOT"
UPLINK_NAT_CHAIN="BINDNET-HOTSPOT"

ensure_iptables_chain() {
  local table="$1"
  local chain="$2"
  if [[ -n "${table}" ]]; then
    iptables -w -t "${table}" -N "${chain}" >/dev/null 2>&1 || true
  else
    iptables -w -N "${chain}" >/dev/null 2>&1 || true
  fi
}

ensure_iptables_jump() {
  local table="$1"
  local parent="$2"
  local chain="$3"
  if [[ -n "${table}" ]]; then
    if ! iptables -w -t "${table}" -C "${parent}" -j "${chain}" >/dev/null 2>&1; then
      iptables -w -t "${table}" -I "${parent}" 1 -j "${chain}"
    fi
  elif ! iptables -w -C "${parent}" -j "${chain}" >/dev/null 2>&1; then
    iptables -w -I "${parent}" 1 -j "${chain}"
  fi
}

remove_iptables_jump() {
  local table="$1"
  local parent="$2"
  local chain="$3"
  if [[ -n "${table}" ]]; then
    while iptables -w -t "${table}" -C "${parent}" -j "${chain}" >/dev/null 2>&1; do
      iptables -w -t "${table}" -D "${parent}" -j "${chain}" >/dev/null 2>&1 || break
    done
  else
    while iptables -w -C "${parent}" -j "${chain}" >/dev/null 2>&1; do
      iptables -w -D "${parent}" -j "${chain}" >/dev/null 2>&1 || break
    done
  fi
}

ensure_bindnet_uplink_chains() {
  ensure_iptables_chain "" "${UPLINK_FILTER_CHAIN}"
  ensure_iptables_chain "nat" "${UPLINK_NAT_CHAIN}"
  ensure_iptables_jump "" "FORWARD" "${UPLINK_FILTER_CHAIN}"
  ensure_iptables_jump "nat" "POSTROUTING" "${UPLINK_NAT_CHAIN}"
}

# neutralize_create_ap_forward remove as duas regras ACCEPT largas que o
# create_ap injeta no FORWARD quando o AP sobe: o upload
# "-s <HOTSPOT_CIDR> -i <ap>" e o download "-d <HOTSPOT_CIDR> -i bn-uplink".
# Ele as insere com "-I FORWARD" (topo) depois de setup_bindnet_virtual_uplink
# ja ter posto o jump BINDNET-HOTSPOT no topo, entao acabam ACIMA do
# jump - e o upload de todo cliente e aceito ali, antes de
# BINDNET-HOTSPOT ser avaliado, furando o bloqueio por falta de credito
# e o bloqueio manual em modo "traffic" (cujos DROP vivem dentro dessa
# chain, ver traffic_block.go no controller). Essas regras sao inuteis
# aqui: o create_ap mascarada para o dummy bn-uplink, e o
# NAT/forward real e feito por apply_bindnet_uplink_rules
# (BINDNET-HOTSPOT + MASQUERADE para a interface fisica). Removendo-as,
# BINDNET-HOTSPOT volta a ser o unico gate de forwarding do hotspot, sem
# perder conectividade. Chamada assim que o AP sobe ("AP-ENABLED", ver
# watchdog.sh); o create_ap nao as recria em operacao e, num restart, o
# "AP-ENABLED" seguinte dispara a limpeza de novo.
neutralize_create_ap_forward() {
  local subnet="${HOTSPOT_CIDR}"
  [[ -n "${subnet}" ]] || return 0
  local rule
  iptables -w -S FORWARD 2>/dev/null | while IFS= read -r rule; do
    case "${rule}" in
      "-A FORWARD "*"${subnet}"*"-j ACCEPT")
        # "-A FORWARD <spec>" -> "-D FORWARD <spec>" (split proposital
        # do spec em argumentos para o iptables).
        if iptables -w -D FORWARD ${rule#-A FORWARD } >/dev/null 2>&1; then
          log "Removida regra ACCEPT larga do create_ap no FORWARD (${rule#-A FORWARD }); BINDNET-HOTSPOT volta a ser o gate de bloqueio."
        fi
        ;;
    esac
  done
}

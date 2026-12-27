#!/usr/bin/env bash
# uplink_monitor.sh - saude da fonte de internet e failover automatico
# do uplink, separado de uplink.sh (que tem so a mecanica de NAT/rotas)
# pra manter cada arquivo focado num unico dominio (ver CLAUDE.md).
# Sourced pelo entrypoint.sh depois de uplink.sh (usa
# apply_bindnet_uplink_rules/db_internet_strategy de la,
# ranked_internet_candidates/best_internet_interface de interfaces.sh e
# sta_link_probe de sta_link.sh).
#
# No modo INTERNET_INTERFACE=auto o monitor verifica a SAUDE da fonte
# atual a cada UPLINK_HEALTH_CHECK_INTERVAL segundos (link fisico via
# carrier + internet de verdade via ping pela propria interface): se a
# fonte cair ou perder internet - mesmo mantendo rota default e link -
# alterna imediatamente para a proxima candidata COM internet
# comprovada, sem reiniciar o hotspot. A reavaliacao de "apareceu uma
# candidata melhor?" e a leitura de mudanca pelo painel continuam na
# cadencia mais lenta de UPLINK_MONITOR_INTERVAL.

# UPLINK_HEALTH_CHECK_INTERVAL/_FAILURES_THRESHOLD: env do container,
# sem equivalente no painel (mesmo padrao de STA_LINK_CHECK_ATTEMPTS em
# sta_link.sh). O threshold exige N checagens de internet ruins
# SEGUIDAS antes de declarar a fonte morta - confirmado ao vivo que um
# unico ping perdido e normal na STA Wi-Fi (o radio e compartilhado
# com o proprio AP) e que failover em 1 falha causava ping-pong entre
# as fontes. Link fisico caido (carrier) nunca espera o threshold.
UPLINK_HEALTH_CHECK_INTERVAL="${UPLINK_HEALTH_CHECK_INTERVAL:-3}"
UPLINK_HEALTH_FAILURES_THRESHOLD="${UPLINK_HEALTH_FAILURES_THRESHOLD:-2}"

# uplink_probe_targets: alvos do teste de internet - reusa
# HOTSPOT_DNS_FALLBACKS (ja configuravel pelo painel e garantidamente
# IPs publicos que respondem ICMP, ex.: 1.1.1.1/8.8.8.8).
uplink_probe_targets() {
  local raw="${HOTSPOT_DNS_FALLBACKS:-1.1.1.1,8.8.8.8}"
  raw="${raw//;/,}"
  raw="${raw// /,}"
  tr ',' ' ' <<< "${raw}"
}

interface_link_up() {
  [[ "$(cat "/sys/class/net/$1/carrier" 2>/dev/null)" == "1" ]]
}

# interface_has_internet pinga os alvos PELA interface informada
# (ping -I, SO_BINDTODEVICE) - e o que detecta "tem link mas nao tem
# internet" (ex.: cabo ligado num roteador sem upstream). Timeout de
# 2s por alvo (1s dava falso-negativo na STA Wi-Fi, cujo radio e
# compartilhado com o AP e responde com latencia); primeiro alvo que
# responder aprova.
interface_has_internet() {
  local iface="$1"
  local target
  for target in $(uplink_probe_targets); do
    if ping -c 1 -W 2 -I "${iface}" "${target}" >/dev/null 2>&1; then
      return 0
    fi
  done
  return 1
}

uplink_healthy() {
  local iface="$1"
  interface_link_up "${iface}" && interface_has_internet "${iface}"
}

# best_uplink_with_internet percorre as candidatas do modo auto em
# ordem de preferencia e devolve a primeira com internet COMPROVADA -
# nada alem disso, de proposito: quando nenhuma comprova, trocar "no
# escuro" pra melhor por rota/velocidade causava ping-pong entre duas
# fontes igualmente sem internet (confirmado ao vivo); nesse caso o
# monitor mantem a fonte atual.
best_uplink_with_internet() {
  local candidate
  for candidate in $(ranked_internet_candidates); do
    if uplink_healthy "${candidate}"; then
      printf '%s\n' "${candidate}"
      return 0
    fi
  done
  return 0
}

# first_carrier_candidate_except: fallback duro pro caso "link fisico
# da fonte atual morreu e nenhuma candidata comprova internet" -
# qualquer interface com carrier e melhor que uma sem link nenhum.
first_carrier_candidate_except() {
  local skip="$1"
  local candidate
  for candidate in $(ranked_internet_candidates); do
    [[ "${candidate}" != "${skip}" ]] || continue
    if interface_link_up "${candidate}"; then
      printf '%s\n' "${candidate}"
      return 0
    fi
  done
  return 0
}

# uplink_target_for_strategy resolve uma estrategia FIXA (nome de
# interface) para a interface utilizavel agora, ou nada se nao houver:
# a propria placa Wi-Fi (Wi-Fi para Wi-Fi) so vale com a associacao
# STA de pe (sta_link_probe, que ja rejeita a placa em modo AP) - em
# --no-virt nao ha estacao pra servir de uplink e a troca ao vivo e
# impossivel (exige reiniciar o hotspot pra reassociar). O modo auto
# nao passa por aqui (ver best_uplink_with_internet).
uplink_target_for_strategy() {
  local strategy="$1"
  if [[ "${strategy}" == "${WIFI_INTERFACE}" ]] && ! sta_link_probe; then
    return 0
  fi
  if ! is_real_internet_interface "${strategy}"; then
    return 0
  fi
  printf '%s\n' "${strategy}"
}

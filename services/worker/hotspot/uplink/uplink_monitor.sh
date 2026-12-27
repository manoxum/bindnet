#!/usr/bin/env bash
# uplink_monitor.sh - ciclo que vigia a fonte de internet e alterna ao vivo.
# Sourced pelo entrypoint.sh depois de uplink_health.sh, onde esta a descricao
# completa do comportamento.

# start_uplink_monitor roda SEMPRE (qualquer estrategia): detecta
# mudanca de INTERNET_INTERFACE feita pelo painel (via banco) e, no
# modo auto, faz a checagem de saude/failover descrita no topo. Toda
# troca passa por apply_bindnet_uplink_rules (NAT + rota por politica
# + derrubada de conntrack) e loga "Fonte real de internet do
# hotspot: ..." - e dessa linha que GET /api/hotspot/status extrai a
# interface em uso pro painel (parseHotspotInternetInterface,
# services/backend/hotspot_status.go), entao a troca fisica e a visual
# andam sempre juntas. "warned" evita repetir o mesmo aviso a cada
# tick enquanto a situacao nao muda.
start_uplink_monitor() {
  (
    # Mata o "ip monitor link" (e qualquer outro filho) quando o
    # proprio monitor morre (cleanup_bindnet_uplink mata este subshell).
    trap 'kill $(jobs -p) >/dev/null 2>&1 || true' EXIT

    local strategy="${INTERNET_STRATEGY}"
    local current="${REAL_INTERNET_INTERFACE}"
    local desired detected interval warned=""
    local since_recheck="${UPLINK_MONITOR_INTERVAL}"
    local health_failures=0
    local event last_tick now remaining

    # Eventos de link do kernel (netlink, via "ip monitor link")
    # acordam o loop NO INSTANTE em que qualquer interface muda de
    # estado - sem isso, desligar a placa a mao so era percebido no
    # tick de polling seguinte (ate ~10s somando intervalo + sondas,
    # medido ao vivo). O "read -t" abaixo dorme o intervalo normal OU
    # retorna na hora quando um evento chega; eventos de interfaces
    # que nao sao a fonte atual (veth do Docker etc. mudam toda hora)
    # sao ignorados sem antecipar o tick, e "last_tick" garante que o
    # tick periodico nunca passa fome mesmo sob rajada de eventos.
    exec 3< <(ip monitor link 2>/dev/null || true)
    last_tick="$(date +%s)"

    while true; do
      interval="${UPLINK_MONITOR_INTERVAL}"
      [[ "${strategy}" == "auto" ]] && interval="${UPLINK_HEALTH_CHECK_INTERVAL}"

      now="$(date +%s)"
      remaining=$((interval - (now - last_tick)))
      if (( remaining > 0 )); then
        event=""
        if read -t "${remaining}" -r -u 3 event; then
          case "${event}" in
            *"${current}"*) ;;
            *) continue ;;
          esac
        fi
      fi
      now="$(date +%s)"
      since_recheck=$((since_recheck + now - last_tick))
      last_tick="${now}"

      desired="$(db_internet_strategy)"
      [[ -n "${desired}" ]] || desired="${strategy}"
      if [[ "${desired}" != "${strategy}" ]]; then
        log "Fonte de internet alterada pelo painel: ${strategy} -> ${desired}; alternando ao vivo, sem reiniciar o hotspot."
        strategy="${desired}"
        warned=""
        health_failures=0
        since_recheck="${UPLINK_MONITOR_INTERVAL}"
      fi

      if [[ "${strategy}" == "auto" ]]; then
        if ! interface_link_up "${current}"; then
          # Link fisico morto e definitivo - failover na hora, sem
          # esperar o threshold de falhas de internet.
          detected="$(best_uplink_with_internet)"
          [[ -n "${detected}" ]] || detected="$(first_carrier_candidate_except "${current}")"
          since_recheck=0
          health_failures=0
          if [[ -n "${detected}" && "${detected}" != "${current}" ]]; then
            log "AVISO: fonte de internet atual ${current} perdeu o link fisico; alternando imediatamente para ${detected}."
          elif [[ -z "${warned}" ]]; then
            log "AVISO: fonte de internet atual ${current} sem link fisico e nenhuma outra candidata utilizavel; mantendo ${current} e reavaliando a cada ${UPLINK_HEALTH_CHECK_INTERVAL}s."
            warned=1
          fi
        elif ! interface_has_internet "${current}"; then
          health_failures=$((health_failures + 1))
          if (( health_failures < UPLINK_HEALTH_FAILURES_THRESHOLD )); then
            continue
          fi
          detected="$(best_uplink_with_internet)"
          since_recheck=0
          if [[ -n "${detected}" && "${detected}" != "${current}" ]]; then
            log "AVISO: fonte de internet atual ${current} perdeu a internet (${health_failures} checagens seguidas); alternando imediatamente para ${detected}."
            health_failures=0
          elif [[ -z "${warned}" ]]; then
            log "AVISO: fonte de internet atual ${current} sem internet e nenhuma outra candidata com internet comprovada; mantendo ${current} e reavaliando a cada ${UPLINK_HEALTH_CHECK_INTERVAL}s."
            warned=1
          fi
        elif (( since_recheck >= UPLINK_MONITOR_INTERVAL )); then
          # Fonte atual saudavel: reavalia com calma se apareceu uma
          # candidata melhor (ex.: Ethernet mais rapida religada).
          detected="$(best_uplink_with_internet)"
          since_recheck=0
          health_failures=0
          warned=""
        else
          health_failures=0
          warned=""
          continue
        fi
      else
        detected="$(uplink_target_for_strategy "${strategy}")"
      fi

      if [[ -z "${detected}" ]]; then
        if [[ -z "${warned}" ]]; then
          log "AVISO: fonte de internet '${strategy}' sem interface utilizavel agora; mantendo ${current}."
          warned=1
        fi
        continue
      fi
      if [[ "${detected}" == "${current}" ]]; then
        continue
      fi
      if apply_bindnet_uplink_rules "${detected}"; then
        log "Uplink alternado de ${current} para ${detected} sem reiniciar o hotspot."
        current="${detected}"
        warned=""
      elif [[ -z "${warned}" ]]; then
        log "AVISO: nao foi possivel aplicar NAT/forward para ${detected}; mantendo ${current}."
        warned=1
      fi
    done
  ) &
  UPLINK_MONITOR_PID=$!
  log "Monitor de uplink ativo (estrategia: ${INTERNET_STRATEGY}; fonte atual: ${REAL_INTERNET_INTERFACE}; queda de link detectada por evento netlink na hora, saude a cada ${UPLINK_HEALTH_CHECK_INTERVAL}s no modo auto, painel/reavaliacao a cada ${UPLINK_MONITOR_INTERVAL}s)."
}

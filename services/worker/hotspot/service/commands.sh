#!/usr/bin/env bash
# commands.sh - comandos do servico (stop, start, status e manager). Sourced
# pelo entrypoint.sh depois de config.sh, process.sh e regulatory.sh.

stop_service() {
  mkdir -p "${CONTROL_DIR}"
  load_runtime_config_if_available || true

  local pid
  if pid="$(runtime_pid)"; then
    log "Desligando servico do hotspot sem parar o container."
    kill -TERM "${pid}" >/dev/null 2>&1 || true
    for _ in $(seq 1 30); do
      kill -0 "${pid}" >/dev/null 2>&1 || break
      sleep 1
    done
    if kill -0 "${pid}" >/dev/null 2>&1; then
      log "AVISO: servico do hotspot nao encerrou a tempo; forçando parada."
      kill -KILL "${pid}" >/dev/null 2>&1 || true
    fi
  fi

  stop_running_create_ap_instances
  rm -f "${RUNNER_PID_FILE}" || true
}

start_service() {
  mkdir -p "${CONTROL_DIR}"
  touch "${SERVICE_LOG}"
  chmod 0666 "${SERVICE_LOG}" || true

  if runtime_pid >/dev/null; then
    log "Servico do hotspot ja esta em execucao."
    return 0
  fi

  if ! load_runtime_config_from_db; then
    log "ERRO: configure o hotspot pelo painel antes de iniciar o servico."
    return 1
  fi
  ensure_wifi_radio_unblocked
  require_wifi_radio_ready || return 1

  log "Iniciando servico do hotspot dentro do container ja existente."
  nohup "$0" run >> "${SERVICE_LOG}" 2>&1 < /dev/null &
  echo "$!" > "${RUNNER_PID_FILE}"
}

status_service() {
  local running=false
  local running_instances=""
  local radio_blocked=false
  local status="stopped"
  if wifi_radio_blocked; then
    radio_blocked=true
  fi
  running_instances="$(create_ap --list-running 2>/dev/null || true)"
  if runtime_pid >/dev/null && grep -Eq '^[0-9]+[[:space:]]+' <<< "${running_instances}"; then
    running=true
    status="running"
  elif runtime_pid >/dev/null; then
    running=true
    status="starting"
  fi
  printf '{"running":%s,"status":"%s","startedAt":"","radioBlocked":%s}\n' \
    "${running}" "${status}" "${radio_blocked}"
}

manager() {
  mkdir -p "${CONTROL_DIR}"
  touch "${SERVICE_LOG}"
  chmod 0666 "${SERVICE_LOG}" || true
  log "Container do hotspot pronto; aguardando configuracao/start pelo painel administrativo."
  tail -n 0 -F "${SERVICE_LOG}" &
  local tail_pid=$!
  trap 'kill "${tail_pid}" >/dev/null 2>&1 || true; stop_service >/dev/null 2>&1 || true' EXIT
  # Sem o exit o ciclo abaixo continuava depois da limpeza e cada paragem
  # so acabava com o SIGKILL, ao fim dos 30s de tolerancia.
  trap 'exit 0' INT TERM
  while true; do
    sleep 3600 &
    wait $! || true
  done
}

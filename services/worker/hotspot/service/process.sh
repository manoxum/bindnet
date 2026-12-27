#!/usr/bin/env bash
# process.sh - PID do runner e paragem forcada do create_ap. Sourced pelo
# entrypoint.sh; usa RUNNER_PID_FILE.

runtime_pid() {
  [[ -f "${RUNNER_PID_FILE}" ]] || return 1
  local pid
  pid="$(cat "${RUNNER_PID_FILE}" 2>/dev/null || true)"
  [[ "${pid}" =~ ^[0-9]+$ ]] || return 1
  if kill -0 "${pid}" >/dev/null 2>&1; then
    printf '%s\n' "${pid}"
    return 0
  fi
  rm -f "${RUNNER_PID_FILE}" || true
  return 1
}

# force_stop_create_ap encerra de vez a instancia do create_ap numa
# interface, com timeout e escalonamento pra SIGKILL - usada tanto por
# stop_running_create_ap_instances (comando "stop", chamado pelo
# painel via POST /api/hotspot/stop e /api/hotspot/recover-wifi)
# quanto por cleanup() (saida normal do "run", mais abaixo). "create_ap
# --stop" sozinho pode nunca terminar: se o hostapd estiver preso
# (netlink/driver ja quebrado - mesma trava documentada em
# watchdog.sh), ele ignora o sinal de parada limpa e "create_ap --stop"
# fica esperando pra sempre, travando tambem quem o chamou (inclusive
# a propria requisicao HTTP do painel). Sem forcar a saida aqui, o
# hostapd/dnsmasq ficam orfaos segurando a interface fisica mesmo
# depois do "stop"/"recover-wifi" reportarem sucesso - devolver a
# placa pro NetworkManager em seguida (wifi-manage) so faria o
# NetworkManager brigar com um hostapd zumbi ainda vivo pela mesma
# placa. "pid" e opcional (pode nao ser conhecido pelo chamador); o
# pkill final varre por qualquer hostapd/dnsmasq que ainda referencie o
# diretorio de config dessa interface, cobrindo tambem processos ja
# orfaos/reparentados.
force_stop_create_ap() {
  local iface="$1"
  local pid="${2:-}"
  timeout -k 5 10 create_ap --stop "${iface}" >/dev/null 2>&1 || true
  if [[ -n "${pid}" ]] && kill -0 "${pid}" >/dev/null 2>&1; then
    kill -KILL "${pid}" >/dev/null 2>&1 || true
  fi
  pkill -KILL -f "create_ap[.]${iface}[.]conf" >/dev/null 2>&1 || true
}

stop_running_create_ap_instances() {
  local line
  local pid
  local iface
  if [[ -n "${WIFI_INTERFACE:-}" ]]; then
    force_stop_create_ap "${WIFI_INTERFACE}"
  fi
  while read -r line; do
    pid="$(awk '{print $1}' <<< "${line}")"
    iface="$(awk '{print $2}' <<< "${line}")"
    [[ -n "${iface}" ]] || continue
    force_stop_create_ap "${iface}" "${pid}"
  done < <(create_ap --list-running 2>/dev/null || true)
}

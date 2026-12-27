#!/usr/bin/env bash
# cleanup.sh - limpeza a saida do runner. Sourced pelo entrypoint.sh, que
# instala os traps.

cleanup() {
  # Idempotente: uma parada por sinal roda cleanup duas vezes (trap
  # INT/TERM chama direto e o trap EXIT chama de novo na saida) - sem a
  # guarda, todo o encerramento (create_ap --stop, pkill, iptables)
  # executava em dobro e o log mostrava dois "Encerrando" por parada.
  if [[ "${CLEANUP_DONE}" -eq 1 ]]; then
    return
  fi
  CLEANUP_DONE=1
  log "Encerrando hotspot em ${WIFI_INTERFACE}."
  stop_beacon_failure_watcher
  # force_stop_create_ap (definida no topo do script, perto de
  # stop_running_create_ap_instances) ja cobre o timeout de
  # "create_ap --stop" e o escalonamento pra SIGKILL - reusa aqui em
  # vez de duplicar essa logica. Garante que hostapd/dnsmasq realmente
  # morrem antes de devolver a placa pro NetworkManager (ver
  # recoverWifiAdapter em services/backend/hotspot_network.go): sem
  # isso, uma instancia presa (netlink/driver ja quebrado, ver
  # watchdog.sh) ficaria orfa segurando a interface fisica mesmo depois
  # do cleanup reportar concluido.
  force_stop_create_ap "${WIFI_INTERFACE}" "${CREATE_AP_PID}"
  # Devolve a placa fisica ao modo managed. O create_ap NAO restaura o
  # tipo da interface ao sair de um --no-virt, e deixa-la em "type AP"
  # tem duas consequencias graves na proxima subida: o modo virtual
  # falha para sempre com "Resource busy" (a placa so aceita uma
  # interface AP, e a fisica ja conta como uma) e sta_link_probe nunca
  # mais enxerga associacao nenhuma, porque exige "type managed". Ver
  # restore_physical_interface_type, que continua existindo como cura
  # para o estado deixado por um container morto por SIGKILL - este
  # ponto aqui e a prevencao, e e o que devolve a placa ao menu de rede
  # do sistema junto com o wifi-manage do backend.
  restore_physical_interface_type
  cleanup_bindnet_uplink
}

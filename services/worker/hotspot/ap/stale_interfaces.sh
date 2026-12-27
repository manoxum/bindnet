#!/usr/bin/env bash
# stale_interfaces.sh - repara as interfaces que uma execucao anterior deixou.
# Sourced pelo entrypoint.sh.

# remove_stale_virtual_interfaces apaga interfaces "apN" orfas de uma
# execucao anterior deste mesmo script. O create_ap sempre nomeia as
# interfaces virtuais que cria como "ap" + numero incremental
# (alloc_new_iface no create_ap) - nunca outro nome - entao o filtro
# "^ap[0-9]+$" so pega interfaces que o proprio create_ap criou, nunca
# WIFI_INTERFACE nem nada gerenciado pelo usuario/NetworkManager. Isso
# e necessario porque "network_mode: host" faz a interface virtual
# existir no host de verdade, nao só dentro do container - se o
# container anterior morrer por SIGKILL (ex.: timeout do "docker stop"),
# o trap acima nunca roda e a interface fica presa, fazendo a proxima
# tentativa falhar com "RTNETLINK answers: Resource busy" (a combinacao
# suportada pela placa so permite uma interface AP por vez).
remove_stale_virtual_interfaces() {
  local iface
  for iface in $(ip -o link show 2>/dev/null | awk -F': ' '{print $2}' | grep -E '^ap[0-9]+$' || true); do
    log "AVISO: interface virtual '${iface}' orfa de uma execucao anterior encontrada; removendo antes de tentar de novo."
    iw dev "${iface}" del >/dev/null 2>&1 || true
  done
}

# restore_physical_interface_type e o irmao de
# remove_stale_virtual_interfaces acima, pela MESMA razao e para a
# mesma armadilha - so que na interface FISICA em vez das apN.
#
# Depois de uma execucao em --no-virt (ou de um container morto por
# SIGKILL antes do cleanup), WIFI_INTERFACE fica presa em "type AP".
# A combinacao suportada por esta placa permite UMA unica interface AP
# ("#{ AP, P2P-client, P2P-GO } <= 1" em "iw phy info"), entao pedir a
# ap0 virtual - que tambem e AP - passa a pedir DUAS: o firmware recusa
# com "RTNETLINK answers: Resource busy" e o modo virtual falha PARA
# SEMPRE, em toda tentativa, porque nada devolvia a placa ao modo
# managed. Confirmado ao vivo nesta maquina (iwlwifi/AX211).
#
# Pior: sta_link_probe (sta_link.sh) exige "type managed" para
# reconhecer uma associacao. Com a placa presa em AP ela NUNCA parece
# associada, entao o hotspot conclui "sem associacao Wi-Fi cliente"
# mesmo com o usuario conectado a uma rede - um unico estado preso
# quebrava os dois caminhos ao mesmo tempo.
#
# Rodar isto tambem antes de um --no-virt e inofensivo: o create_ap
# coloca a placa em modo AP por conta propria logo em seguida, e sair
# de um estado sujo e sempre a base correta.
restore_physical_interface_type() {
  iw dev "${WIFI_INTERFACE}" info 2>/dev/null | grep -q 'type AP' || return 0
  log "AVISO: ${WIFI_INTERFACE} ficou em 'type AP' de uma execucao anterior; devolvendo ao modo managed antes de tentar de novo (a placa aceita uma unica interface AP por vez)."
  ip link set down dev "${WIFI_INTERFACE}" >/dev/null 2>&1 || true
  iw dev "${WIFI_INTERFACE}" set type managed >/dev/null 2>&1 || true
  ip link set up dev "${WIFI_INTERFACE}" >/dev/null 2>&1 || true
}

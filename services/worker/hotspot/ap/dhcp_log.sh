#!/usr/bin/env bash
# dhcp_log.sh - log de DHCP do dnsmasq, recriado ao ser sourced pelo
# entrypoint.sh.

# DNSMASQ_DHCP_LOG mora em /var/log e NAO em /tmp de proposito. O
# kernel do host tem "fs.protected_regular" ligado (=2 no Ubuntu atual),
# que recusa com EACCES abrir com O_CREAT um arquivo dentro de um
# diretorio sticky e world-writable (/tmp, modo 1777, dono root) quando
# o arquivo pertence a OUTRO usuario e quem abre nao e o dono dele.
#
# E exatamente o que acontecia aqui: o dnsmasq abre este log como root
# e em seguida faz fchown para o proprio usuario "dnsmasq". Resultado -
# a PRIMEIRA execucao funciona (arquivo ainda root, dono igual ao do
# diretorio) e toda execucao seguinte morre com
# "dnsmasq: cannot open log /tmp/... : Permission denied" antes de
# servir DHCP, derrubando o create_ap inteiro. Confirmado ao vivo
# reproduzindo os dois casos lado a lado no container: caminho antigo
# falha, caminho novo sobe.
#
# /var/log e root:root 0755, sem sticky bit - a protecao simplesmente
# nao se aplica. O caminho e fixo (nao o CONFDIR aleatorio do
# create_ap) porque o worker le este arquivo por "docker exec" para
# montar o fingerprint DHCP - ver dnsmasqDHCPLog em
# services/worker/controller/internal/hotspot/fingerprint.go, que TEM
# que apontar para o mesmo lugar.
DNSMASQ_DHCP_LOG="/var/log/bindnet-dnsmasq-dhcp.log"

prepare_dnsmasq_dhcp_log() {
  mkdir -p "$(dirname "${DNSMASQ_DHCP_LOG}")"
  rm -f "${DNSMASQ_DHCP_LOG}" || true
  touch "${DNSMASQ_DHCP_LOG}"
  chmod 0666 "${DNSMASQ_DHCP_LOG}"
}

prepare_dnsmasq_dhcp_log

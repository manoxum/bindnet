#!/usr/bin/env bash
set -euo pipefail

log() {
  printf '[hotspot] %s\n' "$*"
}

CONTROL_DIR="${HOTSPOT_CONTROL_DIR:-/run/bindnet-admin/hotspot}"
SERVICE_LOG="${HOTSPOT_SERVICE_LOG:-/tmp/bindnet-hotspot-service.log}"
RUNNER_PID_FILE="${CONTROL_DIR}/runner.pid"
COMMAND="${1:-manager}"
source "$(dirname "$0")/radio/regulatory.sh"
source "$(dirname "$0")/service/config.sh"
source "$(dirname "$0")/service/process.sh"
source "$(dirname "$0")/service/commands.sh"

case "${COMMAND}" in
  manager)
    manager
    exit 0
    ;;
  start)
    start_service
    exit $?
    ;;
  restart)
    stop_service
    start_service
    exit $?
    ;;
  stop)
    stop_service
    exit 0
    ;;
  status)
    status_service
    exit 0
    ;;
  run)
    require_wifi_radio_ready || exit 1
    load_runtime_config_from_db || exit 1
    ;;
  *)
    log "ERRO: comando desconhecido: ${COMMAND}"
    exit 2
    ;;
esac

source "$(dirname "$0")/service/settings.sh"

# Cada pasta e um dominio, sourced a partir do diretorio deste script (o
# Dockerfile copia as pastas inteiras para /usr/local/bin/):
#   service/ configuracao, processo e comandos do servico;
#   radio/   banda, canal, historico, associacao STA e dominio regulatorio;
#   uplink/  interface de internet, NAT/rotas do bn-uplink e failover ao vivo;
#   ap/      create_ap, DHCP, watchdog de beacon, limpeza e ciclo de tentativas.
# A ordem importa: history.sh e history_score.sh antes de channel.sh, que
# chama suas funcoes; sta_link.sh depois de channel.sh (usa
# freq_to_channel); uplink.sh depois de interfaces.sh e sta_link.sh (usa
# funcoes/variaveis dos dois); uplink_monitor.sh depois de uplink.sh.
source "$(dirname "$0")/radio/history.sh"
source "$(dirname "$0")/radio/history_score.sh"
source "$(dirname "$0")/radio/channel.sh"
source "$(dirname "$0")/radio/ranking.sh"
source "$(dirname "$0")/radio/sta_link.sh"
source "$(dirname "$0")/radio/radio_caps.sh"
source "$(dirname "$0")/radio/anchor.sh"
source "$(dirname "$0")/uplink/interfaces.sh"
source "$(dirname "$0")/uplink/iptables.sh"
source "$(dirname "$0")/uplink/routes.sh"
source "$(dirname "$0")/uplink/uplink.sh"
source "$(dirname "$0")/uplink/uplink_health.sh"
source "$(dirname "$0")/uplink/uplink_monitor.sh"
source "$(dirname "$0")/ap/watchdog.sh"

# Deixa visiveis restricoes regulatorias antes de escolher canal/banda.
log_wifi_regulatory_info

source "$(dirname "$0")/ap/dhcp.sh"

# Resolve valores "auto" antes de qualquer tentativa de create_ap:
# banda/canal (resolve_wifi_band, chamada mais abaixo) e a interface de
# internet (resolve_internet_interface). A internet real fica por tras
# de um uplink virtual estavel para que o hotspot nao precise reiniciar
# quando a fonte muda.
resolve_internet_interface
warn_if_concurrent_ap_sta_risky
# Vale pra qualquer cenario com estacao preservada (inclusive Ethernet
# para Wi-Fi), nao so Wi-Fi para Wi-Fi - por isso fora do
# warn_if_concurrent_ap_sta_risky acima, que so age quando as duas
# interfaces sao a mesma.
warn_ap_sta_channel_lock

source "$(dirname "$0")/ap/create_ap.sh"
source "$(dirname "$0")/ap/dhcp_log.sh"
source "$(dirname "$0")/ap/auto.sh"
source "$(dirname "$0")/ap/support.sh"

CREATE_AP_PID=
UPLINK_MONITOR_PID=""
STOPPING=0

# LAST_GOOD_BAND/LAST_GOOD_CHANNEL: ver comentario em try_create_ap.
LAST_GOOD_BAND=""
LAST_GOOD_CHANNEL=""

# Reconfere antes de instalar a limpeza e tocar no uplink: o radio pode
# ter sido bloqueado enquanto o runner carregava a configuracao.
require_wifi_radio_ready || exit 1
CLEANUP_DONE=0

source "$(dirname "$0")/ap/cleanup.sh"
trap cleanup EXIT
# STOPPING=1 aqui (alem de cleanup) e o que diferencia, no loop de
# retry mais abaixo, uma parada pedida de verdade (stop_service manda
# SIGTERM para o PID deste script) de uma queda que deve ser
# retentada no lugar (watchdog.sh mata so o CREATE_AP_PID diretamente,
# nunca este processo - STOPPING continua 0 nesse caso).
trap 'STOPPING=1; cleanup' INT TERM

# Guarda a escolha original do usuario antes de resolve_wifi_band
# sobrescrever WIFI_FREQ_BAND - so tenta a banda alternativa (fallback)
# quando o proprio usuario deixou banda E canal em "auto" (modo
# totalmente automatico); um canal ou banda fixados explicitamente sao
# respeitados como estao, sem fallback.
ORIGINAL_WIFI_FREQ_BAND="${WIFI_FREQ_BAND}"
resolve_wifi_band

source "$(dirname "$0")/ap/stale_interfaces.sh"

remove_stale_virtual_interfaces
restore_physical_interface_type

setup_bindnet_virtual_uplink || exit 1
start_uplink_monitor

source "$(dirname "$0")/ap/cycle.sh"
source "$(dirname "$0")/ap/retry.sh"

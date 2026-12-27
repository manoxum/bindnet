#!/usr/bin/env bash
# config.sh - ligacao ao Postgres e leitura da configuracao operacional do
# hotspot. Sourced pelo entrypoint.sh; usa "log".

db_host() {
  printf '%s\n' "${POSTGRES_HOST:-10.91.0.10}"
}

db_port() {
  printf '%s\n' "${POSTGRES_PORT:-5432}"
}

db_user() {
  printf '%s\n' "${POSTGRES_USER:-bindnet}"
}

db_name() {
  printf '%s\n' "${POSTGRES_DB:-bindnet}"
}

psql_hotspot() {
  PGPASSWORD="${POSTGRES_PASSWORD:-}" psql \
    -h "$(db_host)" \
    -p "$(db_port)" \
    -U "$(db_user)" \
    -d "$(db_name)" \
    "$@"
}

wait_for_hotspot_config_table() {
  local attempts="${HOTSPOT_DB_WAIT_ATTEMPTS:-90}"
  local ready
  for attempt in $(seq 1 "${attempts}"); do
    ready="$(psql_hotspot -Atqc "SELECT to_regclass('public.hotspot_config') IS NOT NULL" 2>/dev/null || true)"
    if [[ "${ready}" == "t" ]]; then
      return 0
    fi
    log "Aguardando banco de dados/migrations para carregar configuracao do hotspot (${attempt}/${attempts})."
    sleep 2
  done
  log "ERRO: banco de dados indisponivel ou tabela hotspot_config ausente."
  return 1
}

load_runtime_config_from_db() {
  wait_for_hotspot_config_table || return 1

  INTERNET_INTERFACE="auto"
  WIFI_OPEN="false"
  WIFI_COUNTRY="ST"
  WIFI_CHANNEL="auto"
  WIFI_FREQ_BAND="auto"
  HOTSPOT_GATEWAY="192.168.12.1"
  HOTSPOT_CIDR="192.168.12.0/24"
  HOTSPOT_DNS_FALLBACKS="1.1.1.1,8.8.8.8"
  BINDNET_UPLINK_INTERFACE="bn-uplink"
  UPLINK_MONITOR_INTERVAL="10"
  CLIENT_ISOLATION="false"
  WIFI_AP_MODE="auto"
  WIFI_ANCHOR_SSID=""
  WIFI_ANCHOR_CHANNEL=""

  local rows
  rows="$(psql_hotspot -At -F $'\t' -c "
    SELECT key, value
    FROM hotspot_config
    WHERE key IN (
      'WIFI_INTERFACE',
      'INTERNET_INTERFACE',
      'WIFI_SSID',
      'WIFI_PASSWORD',
      'WIFI_OPEN',
      'WIFI_COUNTRY',
      'WIFI_CHANNEL',
      'WIFI_FREQ_BAND',
      'WIFI_CHANNEL_CANDIDATES',
      'WIFI_AP_MODE',
      'WIFI_ANCHOR_SSID',
      'WIFI_ANCHOR_CHANNEL',
      'HOTSPOT_GATEWAY',
      'HOTSPOT_CIDR',
      'HOTSPOT_DNS_FALLBACKS',
      'BINDNET_UPLINK_INTERFACE',
      'UPLINK_MONITOR_INTERVAL',
      'CLIENT_ISOLATION'
    )
  " 2>/tmp/bindnet-hotspot-db-error.log)" || {
    log "ERRO: falha ao ler hotspot_config: $(cat /tmp/bindnet-hotspot-db-error.log 2>/dev/null || true)"
    return 1
  }

  local key
  local value
  while IFS=$'\t' read -r key value; do
    [[ -n "${key}" ]] || continue
    case "${key}" in
      WIFI_INTERFACE|INTERNET_INTERFACE|WIFI_SSID|WIFI_PASSWORD|WIFI_OPEN|WIFI_COUNTRY|WIFI_CHANNEL|WIFI_FREQ_BAND|WIFI_CHANNEL_CANDIDATES|WIFI_AP_MODE|WIFI_ANCHOR_SSID|WIFI_ANCHOR_CHANNEL|HOTSPOT_GATEWAY|HOTSPOT_CIDR|HOTSPOT_DNS_FALLBACKS|BINDNET_UPLINK_INTERFACE|UPLINK_MONITOR_INTERVAL|CLIENT_ISOLATION)
        printf -v "${key}" '%s' "${value}"
        export "${key}"
        ;;
    esac
  done <<< "${rows}"

  # DNS_LOCAL_TLDS tambem saiu do .env: agora e configuracao do painel na
  # tabela dns_config (a mesma que o dns-provider le). Aqui serve so para
  # os dominios de busca entregues por DHCP (ver normalize_search_domains).
  # Best-effort de proposito: se a tabela ainda nao existir ou a consulta
  # falhar, mantem o que veio do ambiente - dominio de busca e um extra,
  # nunca motivo para nao subir o AP.
  local dns_local_tlds
  dns_local_tlds="$(psql_hotspot -Atqc "SELECT value FROM dns_config WHERE key = 'DNS_LOCAL_TLDS'" 2>/dev/null || true)"
  if [[ -n "${dns_local_tlds}" ]]; then
    DNS_LOCAL_TLDS="${dns_local_tlds}"
    export DNS_LOCAL_TLDS
  fi

  log "Configuracao operacional do hotspot carregada diretamente do banco de dados."
}

load_runtime_config_if_available() {
  if ! wait_for_hotspot_config_table >/dev/null 2>&1; then
    return 1
  fi
  load_runtime_config_from_db >/dev/null 2>&1
}

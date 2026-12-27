#!/usr/bin/env bash
# settings.sh - valida as variaveis obrigatorias e aplica os valores padrao.
# Corre ao ser sourced pelo entrypoint.sh (tem codigo de topo que pode sair
# com erro): a posicao do source importa.

required() {
  local name="$1"
  if [[ -z "${!name:-}" ]]; then
    log "ERRO: variavel obrigatoria ausente: ${name} - configure isso pelo painel (Hotspot -> \"Alterar configuracao\") antes de iniciar o hotspot."
    exit 1
  fi
}

required WIFI_INTERFACE
required INTERNET_INTERFACE
required WIFI_SSID

# WIFI_OPEN=true cria um hotspot livre (sem autenticacao): create_ap so
# gera as diretivas wpa_* do hostapd quando recebe uma passphrase (ver
# try_create_ap mais abaixo) - nesse modo WIFI_PASSWORD nunca e
# obrigatoria nem repassada ao create_ap, mesmo que ja exista um valor
# salvo de uma configuracao anterior com senha.
WIFI_OPEN="${WIFI_OPEN:-false}"
if [[ "${WIFI_OPEN}" != "true" ]]; then
  required WIFI_PASSWORD
fi

HOTSPOT_GATEWAY="${HOTSPOT_GATEWAY:-192.168.12.1}"
HOTSPOT_CIDR="${HOTSPOT_CIDR:-${HOTSPOT_GATEWAY%.*}.0/24}"
WIFI_COUNTRY="${WIFI_COUNTRY:-ST}"
if [[ -z "${WIFI_CHANNEL:-}" && -n "${WIFI_CHANNE:-}" ]]; then
  WIFI_CHANNEL="${WIFI_CHANNE}"
  log "AVISO: usando WIFI_CHANNE como fallback; prefira WIFI_CHANNEL."
fi
WIFI_CHANNEL="${WIFI_CHANNEL:-auto}"
WIFI_FREQ_BAND="${WIFI_FREQ_BAND:-auto}"

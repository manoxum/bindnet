#!/usr/bin/env bash
# cycle.sh - uma rodada completa de tentativas de subir o hotspot. Sourced
# pelo entrypoint.sh depois de create_ap.sh e auto.sh.

# attempt_hotspot_cycle faz uma rodada completa de tentativa de subir
# o hotspot: primeiro tenta direto o ultimo canal/banda que funcionou
# nesta mesma execucao (LAST_GOOD_BAND/LAST_GOOD_CHANNEL - evita
# repetir toda a varredura, incluindo bandas/canais ja sabidamente
# ruins nesta placa, ex.: trava regulatoria de firmware que rejeita
# 5GHz inteiro); se isso falhar ou for a primeira tentativa, cai para
# o fluxo normal (canal fixo do usuario, ou varredura automatica com
# fallback de banda, tambem comecando pela banda ja conhecida como boa
# quando existir). Mesmo contrato de retorno de
# try_create_ap/start_hotspot_auto (0 sucesso/parada limpa, 1 falha
# retentavel, 2 falha definitiva).
attempt_hotspot_cycle() {
  local status=0

  # INTERNET_INTERFACE pode ter mudado pelo painel desde que este
  # processo carregou a configuracao (troca de uplink ao vivo, ver
  # uplink.sh) - re-le do banco antes de decidir o modo desta
  # tentativa, senao um retry pos-queda continuaria raciocinando com a
  # fonte antiga (ex.: esperando uma associacao STA que nao e mais o
  # uplink).
  refresh_internet_strategy_from_db

  # O radio pode ser bloqueado entre tentativas. O backend aguarda o desbloqueio.
  require_wifi_radio_ready || return 2

  # Tambem por tentativa, nao so na subida do script: um create_ap que
  # falhou no meio pode deixar a placa em "type AP", e a partir dai
  # TODAS as tentativas seguintes desta mesma execucao herdariam o
  # estado sujo (ver o comentario da funcao). Idempotente e sem custo
  # quando a placa ja esta managed.
  restore_physical_interface_type

  if [[ -n "${LAST_GOOD_BAND}" && -n "${LAST_GOOD_CHANNEL}" ]]; then
    log "Tentando primeiro o canal ${LAST_GOOD_CHANNEL} (${LAST_GOOD_BAND}GHz), que funcionou da ultima vez nesta execucao."
    try_create_ap "${LAST_GOOD_BAND}" "${LAST_GOOD_CHANNEL}" || status=$?
    if [[ "${status}" -eq 0 || "${status}" -eq 2 ]]; then
      return "${status}"
    fi
    log "AVISO: canal ${LAST_GOOD_CHANNEL} (${LAST_GOOD_BAND}GHz) nao funcionou desta vez; voltando a varredura completa."
  fi

  if [[ "${WIFI_CHANNEL}" != "auto" ]]; then
    if ! [[ "${WIFI_CHANNEL}" =~ ^[0-9]+$ ]]; then
      log "ERRO: WIFI_CHANNEL deve ser numerico ou auto."
      return 1
    fi
    status=0
    try_create_ap "${WIFI_FREQ_BAND}" "${WIFI_CHANNEL}" || status=$?
    return "${status}"
  fi

  # Placa ja associada como cliente agora (qualquer modo, nao so Wi-Fi
  # para Wi-Fi): trava direto no canal/banda dessa associacao e pula a
  # varredura de candidatos inteira. try_create_ap ja sobrescreve
  # banda/canal pra bater com a estacao de qualquer forma (ver
  # comentario ali) - rankear/escanear canais (rank_channels_for_band,
  # via start_hotspot_auto) so arrisca derrubar essa mesma conexao
  # Wi-Fi cliente com "iw dev ... scan" sem nenhum ganho, ja que o
  # resultado do ranking seria descartado mesmo. Isso vale igualmente
  # no modo Ethernet para Wi-Fi com a associacao preservada (ver
  # unmanageWifiInterfaceIfIdle em services/worker/controller/compose.go):
  # ali a associacao e o Wi-Fi cliente do usuario, que o hotspot
  # promete nao derrubar - e pular o scan tambem e o que faz a partida
  # ser rapida nesse modo.
  local sta_band_channel
  if sta_band_channel="$(sta_current_band_channel)"; then
    local sta_band="${sta_band_channel% *}"
    local sta_channel="${sta_band_channel#* }"
    log "${WIFI_INTERFACE} ja associado em ${sta_band}GHz canal ${sta_channel}; travando nesse canal direto, sem varredura, pra nao arriscar derrubar a conexao cliente."
    status=0
    try_create_ap "${sta_band}" "${sta_channel}" || status=$?
    if [[ "${WIFI_INTERFACE}" == "${REAL_INTERNET_INTERFACE}" || "${status}" -eq 0 || "${status}" -eq 2 ]]; then
      return "${status}"
    fi
    # Modo nao-W2W: a tentativa travada falhou (ex.: a estacao
    # desassociou bem no meio) - ainda ha o caminho --no-virt via
    # varredura normal abaixo, ja que o uplink nao depende desta
    # associacao.
    log "AVISO: tentativa travada no canal da estacao falhou; caindo pra varredura normal de canais."
  elif [[ "${WIFI_INTERFACE}" == "${REAL_INTERNET_INTERFACE}" ]]; then
    # Wi-Fi para Wi-Fi NUNCA cai pro caminho de varredura ativa abaixo
    # (start_hotspot_auto/rank_channels_for_band): "iw dev ... scan"
    # ativo e bem mais perturbador pra estacao associada do que a
    # varredura passiva de fundo do NetworkManager (confirmado - foi
    # exatamente essa varredura ativa, disparada apos
    # sta_current_band_channel falhar aqui uma vez, que manteve a placa
    # instavel nas tentativas seguintes) - sem ganho nenhum de qualquer
    # forma, ja que o canal do AP e sempre forcado pro canal da estacao
    # neste modo. Retorna falha retentavel e deixa o loop de retry
    # externo (backoff mais longo, sem nenhum scan no meio) esperar a
    # estacao estabilizar sozinha.
    log "ERRO: nao foi possivel confirmar o canal atual da associacao Wi-Fi cliente de ${WIFI_INTERFACE} mesmo apos aguardar - Wi-Fi para Wi-Fi nao varre canais nessa placa (a varredura ativa so pioraria a instabilidade da propria conexao cliente). Aguardando reconectar antes de tentar de novo."
    return 1
  fi

  # Rede ancora (anchor.sh): sobe no canal da rede a que o operador quer
  # continuar conectado, em vez do canal menos interferido. Vem DEPOIS
  # do bloco da estacao associada acima - se ja existe associacao, o
  # canal dela nao e preferencia, e fisica: o radio ja esta sintonizado
  # ali - e ANTES da varredura por interferencia, que e justamente o
  # criterio que a ancora existe para substituir.
  local anchor_band_channel_value
  if anchor_band_channel_value="$(anchor_band_channel)"; then
    local anchor_band="${anchor_band_channel_value% *}"
    local anchor_channel="${anchor_band_channel_value#* }"
    log "Rede ancora '${WIFI_ANCHOR_SSID}' (canal ${anchor_channel}, ${anchor_band}GHz): subindo o AP nesse canal para a maquina poder se associar a ela com o hotspot no ar."
    status=0
    try_create_ap "${anchor_band}" "${anchor_channel}" || status=$?
    if [[ "${status}" -eq 0 || "${status}" -eq 2 ]]; then
      return "${status}"
    fi
    log "AVISO: o canal ${anchor_channel} da rede ancora nao funcionou; caindo na selecao automatica por interferencia."
  fi

  local first_band="${LAST_GOOD_BAND:-${WIFI_FREQ_BAND}}"
  status=0
  start_hotspot_auto "${first_band}" || status=$?
  if [[ "${status}" -eq 0 || "${status}" -eq 2 ]]; then
    return "${status}"
  fi

  if [[ "${ORIGINAL_WIFI_FREQ_BAND}" == "auto" ]]; then
    local fallback_band="2.4"
    [[ "${first_band}" == "2.4" ]] && fallback_band="5"
    log "AVISO: nenhum canal funcionou em ${first_band}GHz; tentando banda alternativa ${fallback_band}GHz."
    status=0
    start_hotspot_auto "${fallback_band}" || status=$?
  fi
  return "${status}"
}

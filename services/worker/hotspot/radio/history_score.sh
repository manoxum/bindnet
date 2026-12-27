#!/usr/bin/env bash
# history_score.sh - pontuacao dos canais e bandas a partir do historico.
# Sourced pelo entrypoint.sh depois de history.sh (usa channel_history_mode).

# CHANNEL_HISTORY_SCORE (array associativo global, canal -> pontuacao)
# e preenchido por load_channel_history_scores antes de
# rank_channels_for_band (channel.sh) ordenar os candidatos de uma
# banda. Pontuacao = (falhas - sucessos) * 1000 - multiplicador alto de
# proposito, pra historico sempre pesar mais que a pontuacao de
# interferencia ao vivo; interferencia so decide empate entre canais
# com o mesmo historico (incluindo nenhum historico ainda, pontuacao 0).
declare -gA CHANNEL_HISTORY_SCORE=()
load_channel_history_scores() {
  local band="$1"
  local mode
  mode="$(channel_history_mode)"
  CHANNEL_HISTORY_SCORE=()

  local rows
  rows="$(psql_hotspot -At -F $'\t' -c "
    SELECT channel, (failure_count - success_count) * 1000
    FROM hotspot_channel_history
    WHERE wifi_interface = '${WIFI_INTERFACE}' AND mode = '${mode}' AND band = '${band}'
  " 2>/dev/null || true)"

  local channel score
  while IFS=$'\t' read -r channel score; do
    [[ -n "${channel}" ]] || continue
    CHANNEL_HISTORY_SCORE["${channel}"]="${score}"
  done <<< "${rows}"
  # "return 0" explicito: sem historico ainda (rows vazio, caso comum
  # antes da primeira tentativa), o "while read" acima nunca entra no
  # corpo do loop e devolve 1 (status do proprio "read" no EOF) como
  # saida do compound "while" - essa e a ULTIMA instrucao da funcao, e
  # chamamos essa funcao como comando solto (nao dentro de if/&&/||)
  # em rank_channels_for_band (channel.sh), entao um retorno 1 aqui
  # derrubaria o script inteiro em silencio pelo set -e do topo do
  # script (mesma classe de bug ja confirmada em
  # ensure_wifi_radio_unblocked, regulatory.sh).
  return 0
}

# channel_history_score imprime a pontuacao de historico de um canal
# (0 se nunca tentado) - somada a pontuacao de interferencia ao vivo em
# rank_channels_for_band.
channel_history_score() {
  local channel="$1"
  printf '%s\n' "${CHANNEL_HISTORY_SCORE[${channel}]:-0}"
}

# band_history_score imprime (sucessos - falhas) somado de todos os
# canais ja tentados numa banda, nesta placa e neste modo - usada por
# resolve_wifi_band (channel.sh) pra preferir a banda com historico de
# verdade melhor em vez de sempre comecar pela banda preferida por
# capacidade de hardware (5GHz), mesmo quando essa banda inteira ja
# falhou consistentemente antes.
band_history_score() {
  local band="$1"
  local mode
  mode="$(channel_history_mode)"

  psql_hotspot -Atqc "
    SELECT COALESCE(SUM(success_count) - SUM(failure_count), 0)
    FROM hotspot_channel_history
    WHERE wifi_interface = '${WIFI_INTERFACE}' AND mode = '${mode}' AND band = '${band}'
  " 2>/dev/null || printf '0\n'
}

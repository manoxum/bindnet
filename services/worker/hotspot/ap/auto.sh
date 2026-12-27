#!/usr/bin/env bash
# auto.sh - tenta os canais candidatos de uma banda. Sourced pelo entrypoint.sh
# depois de create_ap.sh e ranking.sh.

# start_hotspot_auto tenta, em ordem de menor interferencia, cada canal
# candidato da banda informada. Devolve 0 assim que um canal funcionar,
# 2 se try_create_ap detectar uma falha independente do canal (aborta a
# varredura imediatamente - continuar testando canais so repetiria o
# mesmo erro) ou 1 se todos os candidatos da banda forem rejeitados por
# outro motivo.
start_hotspot_auto() {
  local band="$1"
  local channel
  local status

  rank_channels_for_band "${band}"
  if [[ "${#RANKED_CHANNELS[@]}" -eq 0 ]]; then
    log "AVISO: nenhum canal candidato disponivel para ${band}GHz."
    return 1
  fi

  for channel in "${RANKED_CHANNELS[@]}"; do
    status=0
    try_create_ap "${band}" "${channel}" || status=$?
    if [[ "${status}" -eq 0 ]]; then
      return 0
    fi
    if [[ "${status}" -eq 2 ]]; then
      return 2
    fi
    log "AVISO: canal ${channel} (${band}GHz) rejeitado pelo adaptador; tentando proximo candidato."
  done
  return 1
}

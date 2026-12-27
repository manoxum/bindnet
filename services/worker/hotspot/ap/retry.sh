#!/usr/bin/env bash
# retry.sh - ciclo principal do runner: corre ao ser sourced, no fim do
# entrypoint.sh, e termina o processo.

# Loop de retry: qualquer queda do create_ap que nao seja uma parada
# pedida de verdade (STOPPING=1, ver trap acima) e retentada no lugar,
# com backoff crescente, ate HOTSPOT_MAX_RESTART_ATTEMPTS. So depois
# de esgotar essas tentativas locais o script sai de fato (STATUS=1),
# deixando a reconciliacao do backend religar via novo "start" (ver
# recoverHotspotIfDesired em services/backend/hotspot_reconcile.go) -
# rede de seguranca para quando o problema nao e mais o create_ap
# sozinho (ex.: o proprio container/host caiu). status 2 (falha
# definitiva, ver contrato de try_create_ap) sempre sai na hora, sem
# retentar - trocar de canal/banda ou tentar de novo nunca resolve
# esses casos.
HOTSPOT_MAX_RESTART_ATTEMPTS="${HOTSPOT_MAX_RESTART_ATTEMPTS:-5}"
HOTSPOT_RESTART_BACKOFF_SECONDS="${HOTSPOT_RESTART_BACKOFF_SECONDS:-3}"

attempt=0
while true; do
  # Confere STOPPING logo no topo tambem: se um SIGTERM/SIGINT chegou
  # durante o "sleep" do backoff abaixo, ele interrompe o sleep e volta
  # pro topo do loop - sem essa checagem aqui, uma parada pedida bem
  # nessa janela ainda dispararia mais uma tentativa completa de subir
  # o hotspot antes de sair.
  if [[ "${STOPPING}" -eq 1 ]]; then
    exit 0
  fi

  attempt=$((attempt + 1))
  STATUS=0
  attempt_hotspot_cycle || STATUS=$?

  if [[ "${STATUS}" -eq 2 ]]; then
    exit 1
  fi

  if [[ "${STOPPING}" -eq 1 ]]; then
    exit "${STATUS}"
  fi

  if [[ "${attempt}" -ge "${HOTSPOT_MAX_RESTART_ATTEMPTS}" ]]; then
    log "ERRO: hotspot caiu/falhou ${attempt} vezes seguidas nesta execucao; desistindo e deixando a reconciliacao do backend religar (em ate 15s)."
    exit 1
  fi

  backoff=$((HOTSPOT_RESTART_BACKOFF_SECONDS * attempt))
  log "Hotspot caiu (tentativa ${attempt}/${HOTSPOT_MAX_RESTART_ATTEMPTS}); tentando de novo em ${backoff}s."
  sleep "${backoff}"
done

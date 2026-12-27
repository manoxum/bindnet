#!/usr/bin/env bash
# support.sh - ao ser sourced pelo entrypoint.sh, sai com erro se o create_ap
# instalado nao tiver as opcoes necessarias.

CREATE_AP_HELP="$(create_ap --help 2>&1 || true)"

if ! grep -q -- '--no-dns' <<< "${CREATE_AP_HELP}"; then
  log "ERRO: a versao baixada do create_ap nao suporta --no-dns."
  exit 1
fi

if ! grep -q -- '--dhcp-dns' <<< "${CREATE_AP_HELP}"; then
  log "ERRO: a versao baixada do create_ap nao suporta --dhcp-dns."
  exit 1
fi

# So bloqueia quando o isolamento esta LIGADO no painel: subir o AP sem
# ap_isolate com o operador contando com clientes isolados seria uma
# falha de seguranca silenciosa - melhor falhar alto aqui.
if [[ "${CLIENT_ISOLATION:-false}" == "true" ]] && ! grep -q -- '--isolate-clients' <<< "${CREATE_AP_HELP}"; then
  log "ERRO: o isolamento de clientes esta ativado no painel, mas a versao baixada do create_ap nao suporta --isolate-clients."
  exit 1
fi

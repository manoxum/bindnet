#!/bin/sh
# Garante a estrutura de diretorios esperada pelo backend do Bindnet e
# avisa (sem alterar) quando o nginx.conf do volume nao carrega
# sites-enabled - ai os sites gerados nao teriam efeito.
set -eu

log() { echo "[nginx] $*"; }

for dir in sites-available sites-enabled streams-available streams-enabled ssl snippets conf.d; do
  mkdir -p "/etc/nginx/$dir"
done

if ! grep -Eq '^[[:space:]]*include[[:space:]]+/etc/nginx/sites-enabled/' /etc/nginx/nginx.conf; then
  log "aviso: /etc/nginx/nginx.conf nao inclui sites-enabled; os sites do Bindnet nao serao carregados"
fi

# nginx-ui deixava conf.d/default.conf do nginx oficial desativado; se a
# imagem oficial o recriar num volume novo, ele disputaria a porta 80.
if [ -f /etc/nginx/conf.d/default.conf ] && grep -q 'server_name  localhost;' /etc/nginx/conf.d/default.conf; then
  mv /etc/nginx/conf.d/default.conf /etc/nginx/conf.d/default.conf.disabled
  log "conf.d/default.conf do nginx oficial desativado"
fi

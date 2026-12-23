#!/bin/sh
# Migracao one-shot da configuracao do nginx de borda (servico
# nginx-migrate, corre antes do nginx em cada "up").
#
# A configuracao herdada do nginx-ui tem sites com "proxy_pass" para nomes
# fixos (ex.: https://chatgpt.com, http://servico:80). O nginx resolve esses
# nomes no ARRANQUE: se um so nao resolver (DNS do Bindnet ainda a subir,
# nome sem registo A, container parado), o nginx inteiro nao arranca e todo
# o HTTPS do servidor cai. Esta migracao, idempotente:
#   1. garante um resolver global (conf.d/00-bindnet-resolver.conf);
#   2. reescreve "proxy_pass <esquema>://<nome>[:porta];" (sem caminho) para
#      resolucao por pedido (set + variavel) - mesmo comportamento, mas um
#      nome que falhe so afeta o seu site (502);
#   0. pede ao worker para retirar o container orfao do antigo nginx-ui
#      (que continua a ocupar 80/443 depois do deploy da versao nova);
#   3. valida com "nginx -t" e, se ainda falhar por um site, desativa so
#      esse site (remove o link em sites-enabled, regista em
#      sites-quarantine.log) e tenta de novo.
# Copia de seguranca de cada arquivo alterado em .bindnet-migrate-backup/.
set -eu

ROOT=/etc/nginx
WORKER_SOCKET=${WORKER_SOCKET:-/run/bindnet-admin/worker.sock}
log() { echo "[nginx-migrate] $*"; }

# 0. Container orfao do nginx-ui: so o worker tem acesso ao Docker, por uma
# rota fixa que remove apenas esse servico deste projeto (volumes ficam).
retired=false
for _ in $(seq 1 30); do
  if [ -S "$WORKER_SOCKET" ] && result=$(curl -fsS --max-time 70 --unix-socket "$WORKER_SOCKET" -X POST http://worker/edge/retire-legacy 2>&1); then
    log "nginx-ui legado: $result"
    retired=true
    break
  fi
  sleep 2
done
if [ "$retired" != true ]; then
  log "aviso: worker indisponivel; se o antigo nginx-ui ainda ocupar 80/443 o nginx nao arranca (${result:-sem resposta})"
fi

for dir in sites-available sites-enabled streams-available streams-enabled ssl snippets conf.d; do
  mkdir -p "$ROOT/$dir"
done

resolver_conf="$ROOT/conf.d/00-bindnet-resolver.conf"
if [ ! -f "$resolver_conf" ]; then
  cat > "$resolver_conf" <<'CONF'
# Gerado pelo nginx-migrate do Bindnet: resolver usado pelos proxy_pass com
# variavel (resolucao por pedido). DNS interno do Docker.
resolver 127.0.0.11 valid=30s ipv6=off;
resolver_timeout 5s;
CONF
  log "resolver global criado em conf.d/00-bindnet-resolver.conf"
fi

backup="$ROOT/.bindnet-migrate-backup/$(date +%Y%m%d-%H%M%S)"
marker='# bindnet-migrate: resolucao por pedido'
# proxy_pass sem variavel, com nome (nao IP, nao localhost) e sem caminho.
pattern='^([[:space:]]*)proxy_pass[[:space:]]+(https?://[A-Za-z_][A-Za-z0-9_.-]*[A-Za-z0-9_](:[0-9]+)?)[[:space:]]*;[[:space:]]*$'

rewrite() {
  file=$1
  [ -f "$file" ] || return 0
  grep -Eq "$pattern" "$file" || return 0
  tmp=$(mktemp)
  sed -E "/proxy_pass[[:space:]]+https?:\/\/(localhost|[0-9.]+|\[)/b; s|$pattern|\1set \$bindnet_upstream \2; proxy_pass \$bindnet_upstream; $marker|" "$file" > "$tmp"
  if cmp -s "$tmp" "$file"; then
    rm -f "$tmp"
    return 0
  fi
  mkdir -p "$backup"
  cp -p "$file" "$backup/$(basename "$file")"
  cat "$tmp" > "$file"
  rm -f "$tmp"
  log "proxy_pass com nome fixo migrado: $file"
}

# Arquivos reais (os links de sites-enabled apontam para sites-available).
for file in "$ROOT"/sites-available/* "$ROOT"/conf.d/*.conf; do
  [ -L "$file" ] && continue
  rewrite "$file"
done

# 4. Cabecalho "Server": sem versao e com o nome "bnetweb". So o modulo
# headers-more (compilado na imagem) troca o nome; o nginx oficial so mostra
# "nginx" ou "nginx/versao". O load_module vai para o nginx.conf do volume (so
# aceita o contexto principal) e o resto para conf.d. Se o nginx -t recusar por
# causa disto, desfaz-se e o nginx arranca como antes.
HM_MODULE=/usr/lib/nginx/modules/ngx_http_headers_more_filter_module.so
server_conf="$ROOT/conf.d/01-bindnet-server.conf"
if [ -f "$HM_MODULE" ]; then
  added_load=false
  added_conf=false
  if ! grep -q 'ngx_http_headers_more_filter_module' "$ROOT/nginx.conf"; then
    mkdir -p "$backup"
    cp -p "$ROOT/nginx.conf" "$backup/nginx.conf"
    tmp=$(mktemp)
    { echo "load_module $HM_MODULE;"; cat "$ROOT/nginx.conf"; } > "$tmp"
    cat "$tmp" > "$ROOT/nginx.conf"
    rm -f "$tmp"
    added_load=true
  fi
  if [ ! -f "$server_conf" ]; then
    {
      echo '# Gerado pelo nginx-migrate do Bindnet: cabecalho Server sem versao.'
      if ! grep -Eqs '^[[:space:]]*server_tokens' "$ROOT/nginx.conf" "$ROOT"/conf.d/*.conf; then
        echo 'server_tokens off;'
      fi
      echo 'more_set_headers "Server: bnetweb";'
    } > "$server_conf"
    added_conf=true
  fi
  if { $added_load || $added_conf; } && ! out=$(nginx -t 2>&1) && printf '%s' "$out" | grep -Eq 'headers_more|more_set_headers|01-bindnet-server|load_module'; then
    log "aviso: o cabecalho Server nao foi aplicado (nginx -t recusou); revertido: $(printf '%s' "$out" | grep emerg | head -n 1)"
    $added_conf && rm -f "$server_conf"
    $added_load && cat "$backup/nginx.conf" > "$ROOT/nginx.conf"
  elif $added_load || $added_conf; then
    log "cabecalho Server configurado (bnetweb, sem versao)"
  fi
fi

attempt=0
while :; do
  if output=$(nginx -t 2>&1); then
    log "configuracao valida"
    exit 0
  fi
  attempt=$((attempt + 1))
  site=$(printf '%s\n' "$output" | sed -nE 's#.* in /etc/nginx/sites-enabled/([^:]+):[0-9]+.*#\1#p' | head -n 1)
  if [ -z "$site" ] || [ "$attempt" -gt 20 ] || { [ ! -e "$ROOT/sites-enabled/$site" ] && [ ! -L "$ROOT/sites-enabled/$site" ]; }; then
    log "erro fora dos sites (ou sem progresso); o nginx nao vai arrancar:"
    printf '%s\n' "$output"
    exit 1
  fi
  rm -f "$ROOT/sites-enabled/$site"
  printf '%s\t%s\t%s\n' "$(date -Iseconds)" "$site" "$(printf '%s' "$output" | grep emerg | head -n 1)" >> "$ROOT/sites-quarantine.log"
  log "site $site desativado (quarentena, ver sites-quarantine.log): $(printf '%s' "$output" | grep emerg | head -n 1)"
done

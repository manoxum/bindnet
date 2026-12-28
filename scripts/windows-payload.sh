#!/usr/bin/env bash
set -euo pipefail

# Junta o que o instalador de Windows leva dentro (services/bindnet-desktop/cmd/bindnet-native):
# os servicos compilados para Windows, o painel, as migracoes e o PostgreSQL, o nginx e o
# runtime da Microsoft, das fontes oficiais e com o SHA-256 fixado. Nao mexe no stack em uso.

cd "$(dirname "$0")/.."
log() { printf '[windows-payload] %s\n' "$*"; }
cache="${XDG_CACHE_HOME:-$HOME/.cache}/bindnet-windows"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
mkdir -p "$cache"

PG_VERSION=16.10.0
PG_URL="https://repo1.maven.org/maven2/io/zonky/test/postgres/embedded-postgres-binaries-windows-amd64/${PG_VERSION}/embedded-postgres-binaries-windows-amd64-${PG_VERSION}.jar"
PG_SHA=8fbb986005ed7cfe486d6626a7859235a9713fadd164aff0b0a37ce1b65857d4
NGINX_URL=https://nginx.org/download/nginx-1.28.0.zip
NGINX_SHA=db8c7a529f84c819702bd1c50926b27d961a48b4f72fc7c46b30314fc2bbfd7c
# O endereco da Microsoft muda com as atualizacoes: se o SHA falhar, confira a versao nova e atualize.
VC_URL=https://aka.ms/vs/17/release/vc_redist.x64.exe
VC_SHA=cc0ff0eb1dc3f5188ae6300faef32bf5beeba4bdd6e8e445a9184072096b713b

fetch() { # fetch <nome> <url> <sha256>
  local file="$cache/$1"
  if ! echo "$3  $file" | sha256sum --check --status 2>/dev/null; then
    log "a descarregar $1"
    curl -fsSL --retry 3 -o "$file.part" "$2"
    echo "$3  $file.part" | sha256sum --check --status || { log "SHA-256 inesperado em $1"; exit 1; }
    mv "$file.part" "$file"
  fi
}

fetch postgres.jar "$PG_URL" "$PG_SHA"
fetch nginx.zip "$NGINX_URL" "$NGINX_SHA"
fetch vc_redist.x64.exe "$VC_URL" "$VC_SHA"

VERSION="$(tr -d '[:space:]' < VERSION)"
MIN_COMPATIBLE="$(sed -n 's/.*BINDNET_MIN_COMPATIBLE: ${MIN_COMPATIBLE:-\(v[0-9.]*\)}.*/\1/p' docker-compose.services.yml | head -1)"
[ -n "$MIN_COMPATIBLE" ] || { log "MIN_COMPATIBLE nao encontrado"; exit 1; }

log "a preparar o PostgreSQL e o nginx"
mkdir -p "$stage/app/postgres" "$stage/app/nginx/conf" "$stage/jar"
unzip -q "$cache/postgres.jar" -d "$stage/jar"
tar -xJf "$stage"/jar/*.txz -C "$stage/app/postgres"
unzip -q "$cache/nginx.zip" -d "$stage/nginx"
cp "$stage"/nginx/nginx-*/nginx.exe "$stage/app/nginx/"
cp "$stage"/nginx/nginx-*/conf/mime.types "$stage/app/nginx/conf/"
cp "$cache/vc_redist.x64.exe" "$stage/app/"
# O OpenSSL do nginx le este, vazio, em vez do caminho de C:\ com que foi compilado.
echo "# Bindnet" > "$stage/app/nginx/conf/openssl.cnf"

build() { # build <modulo> <pacote> <saida>
  log "a compilar $3"
  (cd "$1" && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 GOWORK=off go build -trimpath -ldflags '-s -w' -o "$stage/app/bin/$3" "$2")
}
build services/bindnet-backend ./cmd/backend backend.exe
build services/bindnet-worker/dns ./cmd/dns-provider dns-provider.exe

log "a compilar o programa de computador (icone e janela)"
# Os mesmos passos do alvo «desktop» do kaxf: o agente remoto e a janela WPF vao dentro dele.
(cd services/bindnet-desktop &&
  docker build -q --output internal/remote/bin ../bindnet-remote >/dev/null &&
  docker build -q --output internal/window/bin native-window/windows >/dev/null &&
  GOOS=windows GOARCH=amd64 CGO_ENABLED=0 GOWORK=off go build -trimpath \
    -ldflags "-H windowsgui -s -w -X main.version=$VERSION" \
    -o "$stage/app/desktop/bindnet-desktop.exe" ./cmd/bindnet-desktop)
# A janela da instalacao e a mesma do painel, noutro modo.
cp services/bindnet-desktop/internal/window/bin/windows/bindnet-window.exe "$stage/app/setup-window.exe"

log "a compilar o painel"
# Numa copia limpa: a node_modules de quem programa pode estar atrasada e nao se mexe nela.
rm -rf "$cache/panel"
mkdir -p "$cache/panel"
tar -C services/bindnet-frontend --exclude=node_modules --exclude=dist -cf - . | tar -C "$cache/panel" -xf -
(cd "$cache/panel" && npm ci --no-audit --no-fund >/dev/null && npm run build >/dev/null)
cp -r "$cache/panel/dist" "$stage/app/panel"

mkdir -p "$stage/app/templates" "$stage/app/share"
cp services/bindnet-frontend/nginx.conf.template "$stage/app/templates/frontend.conf.template"
cp services/bindnet-gateway/nginx.conf.template "$stage/app/templates/gateway.conf.template"
cp services/bindnet-gateway/bindnet-proxy.conf "$stage/app/templates/"
cp -r services/bindnet-migration/prisma/migrations "$stage/app/migrations"
curl -fsSL --retry 3 -o "$stage/app/share/oui.csv" https://standards-oui.ieee.org/oui/oui.csv ||
  log "aviso: sem a lista de fabricantes (oui.csv)"
if [ -f services/bindnet-backend/mobileapp/bindnet.apk ]; then
  cp -r services/bindnet-backend/mobileapp "$stage/app/mobileapp"
else
  log "aviso: sem o app Android (services/bindnet-android/release.sh)"
fi
printf '{"version":"%s","minCompatible":"%s"}\n' "$VERSION" "$MIN_COMPATIBLE" > "$stage/app/manifest.json"

output="$PWD/services/bindnet-desktop/cmd/bindnet-native/payload-windows/bindnet.zip"
rm -f "$output"
(cd "$stage/app" && chmod -R u+rwX,go+rX . && zip -qr -9 "$output" .)
log "pronto: $(du -h "$output" | cut -f1)"

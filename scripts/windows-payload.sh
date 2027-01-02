#!/usr/bin/env bash
set -euo pipefail

# Junta o que o instalador de Windows leva dentro (services/bindnet-desktop/cmd/bindnet-native):
# os servicos compilados para Windows, o painel, as migracoes e o PostgreSQL, o nginx e o
# runtime da Microsoft, das fontes oficiais e com o SHA-256 fixado. Nao mexe no stack em uso.

cd "$(dirname "$0")/.."
log() { printf '[windows-payload] %s\n' "$*"; }
# shellcheck source=payload-common.sh
source scripts/payload-common.sh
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

fetch "$cache/postgres.jar" "$PG_URL" "$PG_SHA"
fetch "$cache/nginx.zip" "$NGINX_URL" "$NGINX_SHA"
fetch "$cache/vc_redist.x64.exe" "$VC_URL" "$VC_SHA"

# O WinFsp vai no pacote, para as pastas se montarem sem mais nada. BINDNET_BUNDLE_WINFSP=0 deixa-o de fora.
# Antes de distribuir a terceiros, ver a licenca em docs/SoT/folders.md.
WINFSP_URL=https://github.com/winfsp/winfsp/releases/download/v2.2/winfsp-2.2.26323.msi
WINFSP_SHA=36ce01f9eedbbe6842b7fb4bedc79d7d4f71983e8aceb6877b46a07b331c7e19
if [ "${BINDNET_BUNDLE_WINFSP:-1}" != 0 ]; then
  fetch "$cache/winfsp.msi" "$WINFSP_URL" "$WINFSP_SHA"
fi

log "a preparar o PostgreSQL e o nginx"
mkdir -p "$stage/app/postgres" "$stage/app/nginx/conf" "$stage/jar"
unzip -q "$cache/postgres.jar" -d "$stage/jar"
tar -xJf "$stage"/jar/*.txz -C "$stage/app/postgres"
# Sem uso: as bibliotecas graficas do StackBuilder, que nada importa, e as traducoes das mensagens
# (a base cria-se com --no-locale, que as fixa em ingles).
(cd "$stage/app/postgres" && rm -rf share/locale bin/wx*.dll bin/testplug.dll bin/libcurl.dll bin/icuio*.dll bin/icutu*.dll &&
  # Nem as bibliotecas para compilar contra o PostgreSQL (.lib) e os modulos dos testes dele.
  rm -f lib/*.lib lib/test_*.dll lib/dummy_*.dll lib/regress.dll lib/worker_spi.dll lib/plsample.dll lib/delay_execution.dll)
unzip -q "$cache/nginx.zip" -d "$stage/nginx"
cp "$stage"/nginx/nginx-*/nginx.exe "$stage/app/nginx/"
cp "$stage"/nginx/nginx-*/conf/mime.types "$stage/app/nginx/conf/"
# So os tres ficheiros que o PostgreSQL usa, ao lado dele: o instalador da Microsoft inteiro eram mais 25 MB.
docker run --rm -v "$PWD/scripts/build:/scripts:ro" -v "$cache:/cache" node:22-alpine sh -c "apk add -q --no-cache libarchive-tools &&
  node /scripts/vc-runtime.mjs /cache/vc_redist.x64.exe /cache/vc-runtime && chown -R $(id -u):$(id -g) /cache/vc-runtime"
cp "$cache"/vc-runtime/*.dll "$stage/app/postgres/bin/"
[ "${BINDNET_BUNDLE_WINFSP:-1}" = 0 ] || cp "$cache/winfsp.msi" "$stage/app/"
# O OpenSSL do nginx le este, vazio, em vez do caminho de C:\ com que foi compilado.
echo "# Bindnet" > "$stage/app/nginx/conf/openssl.cnf"

go_build windows amd64 services/bindnet-backend ./cmd/backend "$stage/app/bin/backend.exe"
go_build windows amd64 services/bindnet-worker/dns ./cmd/dns-provider "$stage/app/bin/dns-provider.exe"

build_panel "$cache"
minify_pages "$cache" "$stage/pages"

log "a compilar o programa de computador (icone e janela)"
# Os mesmos passos do alvo «desktop» do kaxf: o agente remoto e a janela WPF vao dentro dele.
(cd services/bindnet-desktop &&
  ../../scripts/build/remote-agent.sh windows-amd64 &&
  docker build -q --output internal/window/bin native-window/windows >/dev/null &&
  GOOS=windows GOARCH=amd64 CGO_ENABLED=0 GOWORK=off go build -trimpath -overlay "$stage/pages/overlay.json" \
    -ldflags "-H windowsgui -s -w -X main.version=$VERSION" \
    -o "$stage/app/desktop/bindnet-desktop.exe" ./cmd/bindnet-desktop)
# O ajudante dos ecrãs de UAC (desligado até «bindnet-uac enable»), em Program Files\Bindnet\app\bin.
cp services/bindnet-desktop/internal/remote/binaries/bin/windows/bindnet-uac.exe "$stage/app/bin/"
platform_tools win "$cache" "$stage/app/desktop"
# A janela da instalacao e a mesma do painel, noutro modo.
cp services/bindnet-desktop/internal/window/bin/windows/bindnet-window.exe "$stage/app/setup-window.exe"

payload_files "$stage/app" "$cache"

output="$PWD/services/bindnet-desktop/cmd/bindnet-native/payload-windows/bindnet.tar.zst"
# Tudo o que la estiver vai dentro do programa: nem o zip das versoes anteriores pode ficar.
rm -f "${output%/*}"/bindnet.*
(cd services/bindnet-desktop && GOWORK=off go run ./cmd/windows-pack -folder "$stage/app" -output "$output")
log "pronto: $(du -h "$output" | cut -f1)"

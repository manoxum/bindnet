#!/usr/bin/env bash
set -euo pipefail

# Junta o que o instalador de macOS leva dentro (services/bindnet-desktop/internal/installer/mac),
# por arquitetura: os servicos compilados para macOS, o painel, as migracoes, o PostgreSQL
# (zonky, Maven Central) e o nginx (conda-forge: a nginx.org nao publica binarios de macOS), com
# o SHA-256 fixado. Nao mexe no stack em uso.

cd "$(dirname "$0")/.."
log() { printf '[darwin-payload] %s\n' "$*"; }
# shellcheck source=payload-common.sh
source scripts/payload-common.sh
command -v zstd >/dev/null || { log "falta o zstd (os pacotes do conda-forge usam-no)"; exit 1; }
cache="${XDG_CACHE_HOME:-$HOME/.cache}/bindnet-darwin"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
mkdir -p "$cache"

# Sem nenhuma plataforma de macOS pedida (peca corrida a mao), prepara as duas.
platforms=",${KXF_PLATFORMS:-},"
case "$platforms" in *,darwin-*) ;; *) platforms=",darwin-amd64,darwin-arm64," ;; esac

PG=https://repo1.maven.org/maven2/io/zonky/test/postgres
CONDA=https://conda.anaconda.org/conda-forge
pinned() { # pinned <amd64|arm64>: preenche PG_NAME, PG_SHA, SUBDIR e PACKAGES ("ficheiro:sha256")
  case "$1" in
    amd64) PG_NAME=darwin-amd64; SUBDIR=osx-64
      PG_SHA=1814e19b24cff2171515dd8d173e35ec4e9ce8f9b68784d3a5471764a47311dd
      PACKAGES=(nginx-1.31.11-h01bb705_0:6ada94bd85fe41af3894f52091534472960fdfe51e2d280b77ff25998c07d784
        openssl-3.5.10-hcf23c39_0:b97cefd33152d7d6b5444a7a2fd0a35f9199168cbf5a81fed21bffdd18e24ec2
        pcre2-10.49-h31793e3_0:2937e932b0de85d38990dd10fa163a8b9c0ae552310c89f27252afcd34115d63
        libzlib-1.3.2-ha1762fc_4:6251fd09aed83011533d5ad3aa5ea3734a4f6bf930284129bc95c7963cb45e05
        libiconv-1.18-h4ae439b_3:2389e03a58ed0f5e8f2469eb4d4ba80d0af378b38854ae5eee65e5b641244082) ;;
    arm64) PG_NAME=darwin-arm64v8; SUBDIR=osx-arm64
      PG_SHA=8b1933ae6912399902ac901f2633f22c5e92ca81585297ba0e2b835e25208459
      PACKAGES=(nginx-1.31.11-h25bcf59_0:caf75c76348548892b900f5392c71fb08c52a5eedbf5b36bb2214dc2ce0fc2a5
        openssl-3.5.10-hbc83236_0:f0505bc05209132b50f7256f3c8a379748fcbe5b0d22bf5c7b08825adca28322
        pcre2-10.49-he63d830_0:f43b18fac9436fbd6c34e7d37cbf9db5c689beb90488d54326032ceb59e8905a
        libzlib-1.3.2-hd9a3630_4:0e4f1c06ab6a229b88e87ae0bb0359303cd6ee0d61e26bdeb93fd63e4c321d6e
        libiconv-1.18-he4c29f2_3:689a14968267f2f97c07112fca5636e7d756036b9aee969911267c20bd3eea1f) ;;
  esac
}

build_panel "$cache"
minify_pages "$cache" "$stage/pages"
log "a compilar o agente de controle remoto"
wanted=()
for arch in amd64 arm64; do
  case "$platforms" in *,darwin-$arch,*) wanted+=("darwin-$arch") ;; esac
done
./scripts/build/remote-agent.sh "${wanted[@]}"

# runtime <arch> <app>: o PostgreSQL e o nginx, so com o que usam.
runtime() {
  local app="$2" jar="$cache/postgres-$1-16.10.0.jar" root="$stage/$1-conda" entry name
  pinned "$1"
  fetch "$jar" "$PG/embedded-postgres-binaries-$PG_NAME/16.10.0/embedded-postgres-binaries-$PG_NAME-16.10.0.jar" "$PG_SHA"
  mkdir -p "$app/postgres" "$app/nginx/sbin" "$app/nginx/conf" "$app/nginx/lib/nginx/modules" "$app/licenses" "$stage/$1-jar" "$root"
  unzip -q "$jar" -d "$stage/$1-jar"
  tar -xJf "$stage/$1-jar"/*.txz -C "$app/postgres"
  for entry in "${PACKAGES[@]}"; do
    name="${entry%%:*}"
    fetch "$cache/$SUBDIR-$name.conda" "$CONDA/$SUBDIR/$name.conda" "${entry#*:}"
    mkdir -p "$root/$name"
    unzip -q "$cache/$SUBDIR-$name.conda" -d "$root/$name"
    tar --zstd -xf "$root/$name"/pkg-*.tar.zst -C "$root"
    mkdir -p "$app/licenses/${name%%-*}"
    tar --zstd -xf "$root/$name"/info-*.tar.zst -C "$root/$name"
    cp -r "$root/$name/info/licenses/." "$app/licenses/${name%%-*}/" 2>/dev/null || true
  done
  cp "$root/sbin/nginx" "$app/nginx/sbin/"
  cp "$root/lib/nginx/modules/ngx_stream_module.so" "$app/nginx/lib/nginx/modules/"
  for name in libssl.3 libcrypto.3 libpcre2-8.0 libz.1 libiconv.2; do
    cp -L "$root/lib/$name.dylib" "$app/nginx/lib/"
  done
  cp "$root/etc/nginx/mime.types" "$app/nginx/conf/"
  # O OpenSSL do nginx le este, vazio, em vez do caminho com que foi compilado.
  echo "# Bindnet" > "$app/nginx/conf/openssl.cnf"
  # So a arquitetura deste instalador, e um ficheiro por cada nome de biblioteca pedido.
  (cd services/bindnet-desktop && GOWORK=off go run ./cmd/native-payload -thin "$app/postgres" -arch "$1")
}

for arch in amd64 arm64; do
  case "$platforms" in *,darwin-$arch,*) ;; *) continue ;; esac
  app="$stage/$arch"
  mkdir -p "$app/bin" "$app/desktop"
  runtime "$arch" "$app"
  go_build darwin "$arch" services/bindnet-backend ./cmd/backend "$app/bin/backend"
  go_build darwin "$arch" services/bindnet-worker/dns ./cmd/dns-provider "$app/bin/dns-provider"
  go_build darwin "$arch" services/bindnet-desktop ./cmd/bindnet-desktop "$app/desktop/bindnet-desktop" \
    "-s -w -X main.version=$VERSION" notray "$stage/pages/overlay.json"
  platform_tools darwin "$cache" "$app/desktop"
  payload_files "$app" "$cache"
  output="$PWD/services/bindnet-desktop/internal/installer/mac/payload/$arch/bindnet.zip"
  rm -f "$output"
  (cd "$app" && chmod -R u+rwX,go+rX . && zip -qr -6 "$output" .)
  log "pronto ($arch): $(du -h "$output" | cut -f1)"
done

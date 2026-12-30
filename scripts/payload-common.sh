#!/usr/bin/env bash
# Partes comuns aos pacotes sem Docker do Windows e do macOS. Le-se com «source», depois de
# definir log(), com a pasta do repositorio como pasta atual.

# fetch <ficheiro na cache> <url> <sha256>
fetch() {
  if ! echo "$3  $1" | sha256sum --check --status 2>/dev/null; then
    log "a descarregar $(basename "$1")"
    curl -fsSL --retry 3 -o "$1.part" "$2"
    echo "$3  $1.part" | sha256sum --check --status || { log "SHA-256 inesperado em $(basename "$1")"; exit 1; }
    mv "$1.part" "$1"
  fi
}

VERSION="$(tr -d '[:space:]' < VERSION)"
MIN_COMPATIBLE="$(sed -n 's/.*BINDNET_MIN_COMPATIBLE: ${MIN_COMPATIBLE:-\(v[0-9.]*\)}.*/\1/p' docker-compose.services.yml | head -1)"
[ -n "$MIN_COMPATIBLE" ] || { log "MIN_COMPATIBLE nao encontrado"; exit 1; }

# platform_tools <win|linux|darwin> <cache> <pasta do programa de computador>: o adb vai dentro do
# instalador, ao lado do programa. BINDNET_BUNDLE_ADB=0 deixa-o de fora. Antes de distribuir a
# terceiros, ver a licenca do Android SDK (docs/SoT/native.md).
ADB_VERSION=37.0.4
# O SHA-256 do zip de macOS ainda nao foi fixado: sem ele o adb nao vai no pacote de macOS.
ADB_DARWIN_SHA=""
platform_tools() {
  [ "${BINDNET_BUNDLE_ADB:-1}" != 0 ] || return 0
  local sha zip="platform-tools_r$ADB_VERSION-$1.zip" from="$2/platform-tools-$1" to="$3/platform-tools"
  case "$1" in
    win) sha=03970b47fa3fa4115287c1ed1a47226bbee4d7af467abf42b31ddcdbac02722a ;;
    linux) sha=dc3b78d8707b2163a510bc6a4715315e7735df71282d5112544fceeb96ad9ec8 ;;
    darwin) sha="$ADB_DARWIN_SHA" ;;
  esac
  [ -n "$sha" ] || { log "aviso: sem o adb ($1): falta fixar o SHA-256 de $zip"; return 0; }
  fetch "$2/$zip" "https://dl.google.com/android/repository/$zip" "$sha"
  rm -rf "$from"
  unzip -q "$2/$zip" -d "$from"
  mkdir -p "$to"
  cp "$from/platform-tools/NOTICE.txt" "$from/platform-tools/source.properties" "$to/"
  case "$1" in
    win) cp "$from"/platform-tools/adb.exe "$from"/platform-tools/*.dll "$to/" ;;
    linux|darwin) cp -r "$from"/platform-tools/adb "$from"/platform-tools/lib64 "$to/" ;;
  esac
  rm -rf "$from"
}

# go_build <os> <arch> <modulo> <pacote> <saida> [ldflags] [tags]
go_build() {
  log "a compilar $(basename "$5") ($1-$2)"
  (cd "$3" && GOOS="$1" GOARCH="$2" CGO_ENABLED=0 GOWORK=off go build -trimpath -tags "${7:-}" -ldflags "${6:--s -w}" -o "$5" "$4")
}

# build_panel <cache>: numa copia limpa, a node_modules de quem programa pode estar atrasada e
# nao se mexe nela. O resultado fica em <cache>/panel/dist.
build_panel() {
  log "a compilar o painel"
  rm -rf "$1/panel"
  mkdir -p "$1/panel"
  tar -C services/bindnet-frontend --exclude=node_modules --exclude=dist -cf - . | tar -C "$1/panel" -xf -
  (cd "$1/panel" && npm ci --no-audit --no-fund >/dev/null && npm run build >/dev/null)
}

# payload_files <pasta da aplicacao> <cache>: painel (ja compilado), modelos do nginx,
# migracoes, lista de fabricantes, app Android e manifesto.
payload_files() {
  cp -r "$2/panel/dist" "$1/panel"
  mkdir -p "$1/templates" "$1/share"
  cp services/bindnet-frontend/nginx.conf.template "$1/templates/frontend.conf.template"
  cp services/bindnet-gateway/nginx.conf.template "$1/templates/gateway.conf.template"
  cp services/bindnet-gateway/bindnet-proxy.conf "$1/templates/"
  cp -r services/bindnet-migration/prisma/migrations "$1/migrations"
  curl -fsSL --retry 3 -o "$1/share/oui.csv" https://standards-oui.ieee.org/oui/oui.csv ||
    log "aviso: sem a lista de fabricantes (oui.csv)"
  if [ -f services/bindnet-backend/mobileapp/bindnet.apk ]; then
    cp -r services/bindnet-backend/mobileapp "$1/mobileapp"
  else
    log "aviso: sem o app Android (services/bindnet-android/release.sh)"
  fi
  printf '{"version":"%s","minCompatible":"%s"}\n' "$VERSION" "$MIN_COMPATIBLE" > "$1/manifest.json"
}

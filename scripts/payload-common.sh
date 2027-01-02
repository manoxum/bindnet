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

# go_build <os> <arch> <modulo> <pacote> <saida> [ldflags] [tags] [overlay]
go_build() {
  log "a compilar $(basename "$5") ($1-$2)"
  (cd "$3" && GOOS="$1" GOARCH="$2" CGO_ENABLED=0 GOWORK=off go build -trimpath ${8:+-overlay "$8"} -tags "${7:-}" -ldflags "${6:--s -w}" -o "$5" "$4")
}

# build_panel <cache>: numa copia limpa, a node_modules de quem programa pode estar atrasada e
# nao se mexe nela. O resultado fica em <cache>/panel/dist. Sem nada mudado no painel reutiliza-se
# o ultimo; com as mesmas dependencias nao se repete o «npm ci».
build_panel() {
  local src=services/bindnet-frontend panel="$1/panel" key deps maps
  deps="$( (node --version; cat "$src/package.json" "$src/package-lock.json") | sha256sum)"
  key="$( (node --version; env | grep '^VITE_' | sort || true
    cd "$src" && find . \( -name node_modules -o -name dist \) -prune -o -type f ! -name .git -print0 |
      LC_ALL=C sort -z | xargs -0 sha256sum) | sha256sum)"
  if [ -f "$panel/dist/index.html" ] && [ -d "$panel/node_modules/esbuild" ] && [ "$(cat "$1/panel.key" 2>/dev/null)" = "$key" ]; then
    log "painel sem alteracoes: reutiliza-se o ja compilado"
    return 0
  fi
  log "a compilar o painel"
  rm -f "$1/panel.key"
  if [ "$(cat "$1/panel.deps" 2>/dev/null)" = "$deps" ] && [ -d "$panel/node_modules" ]; then
    find "$panel" -mindepth 1 -maxdepth 1 ! -name node_modules -exec rm -rf {} +
  else
    rm -rf "$panel" "$1/panel.deps"
  fi
  mkdir -p "$panel"
  tar -C "$src" --exclude=node_modules --exclude=dist -cf - . | tar -C "$panel" -xf -
  if [ ! -d "$panel/node_modules" ]; then
    (cd "$panel" && npm ci --no-audit --no-fund >/dev/null)
    echo "$deps" > "$1/panel.deps"
  fi
  (cd "$panel" && npm run build >/dev/null)
  # Os mapas do codigo nao se entregam; guardam-se os das ultimas 5 compilacoes, para traduzir um erro visto no navegador.
  maps="$1/panel-maps/$(date +%Y%m%d-%H%M%S)"
  mkdir -p "$maps"
  mv "$panel"/dist/assets/*.map "$maps/"
  find "$1/panel-maps" -mindepth 1 -maxdepth 1 -type d | sort -r | tail -n +6 | while IFS= read -r old; do rm -rf "$old"; done
  echo "$key" > "$1/panel.key"
}

# minify_pages <cache> <saida>: o JavaScript e o CSS das paginas do programa de computador, para ele os levar
# mais pequenos. Depois do build_panel, que traz o esbuild. Deixa <saida>/overlay.json, para o go build.
minify_pages() {
  node scripts/build/minify-pages.mjs "$1/panel/node_modules" services/bindnet-desktop/internal/panel/static "$2"
}

# vendor_list <cache> <destino>: a lista de fabricantes da IEEE, guardada por 7 dias (descarrega-la
# leva uns 10 s). Sem rede usa-se a ultima.
vendor_list() {
  if [ -z "$(find "$1/oui.csv" -mtime -7 -size +0 2>/dev/null)" ]; then
    if curl -fsSL --retry 3 -o "$1/oui.csv.part" https://standards-oui.ieee.org/oui/oui.csv; then
      mv "$1/oui.csv.part" "$1/oui.csv"
    fi
  fi
  if [ -s "$1/oui.csv" ]; then cp "$1/oui.csv" "$2"; else log "aviso: sem a lista de fabricantes (oui.csv)"; fi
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
  vendor_list "$2" "$1/share/oui.csv"
  if [ -f services/bindnet-backend/mobileapp/bindnet.apk ]; then
    cp -r services/bindnet-backend/mobileapp "$1/mobileapp"
  else
    log "aviso: sem o app Android (services/bindnet-android/release.sh)"
  fi
  printf '{"version":"%s","minCompatible":"%s"}\n' "$VERSION" "$MIN_COMPATIBLE" > "$1/manifest.json"
}

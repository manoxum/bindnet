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

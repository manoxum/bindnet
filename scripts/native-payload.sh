#!/usr/bin/env bash
set -euo pipefail

# Junta os servicos do Bindnet e o programa de computador no ficheiro que o instalador de Linux
# leva dentro (services/bindnet-desktop/internal/installer/linux). O Docker so e preciso aqui, na
# maquina que compila. As imagens tem etiqueta propria ("bindnet-native/..."):
# nada do stack em uso e reconstruido, reiniciado ou substituido, e os valores
# vem do .env.example, nunca do ambiente real.

cd "$(dirname "$0")/.."
export DOCKERHUB=bindnet-native STAGE=native DOCKERFILE=Dockerfile BINDNET_ENV_FILE=.env.example
VERSION="$(tr -d '[:space:]' < VERSION)"
export VERSION

log() { printf '[native-payload] %s\n' "$*"; }
# shellcheck source=payload-common.sh
source scripts/payload-common.sh
cache="${XDG_CACHE_HOME:-$HOME/.cache}/bindnet-linux"
mkdir -p "$cache"
compose() { docker compose --project-name bindnet-native-build --env-file .env.example -f docker-compose.assets.build.yml "$@"; }

log "a construir as imagens da versao ${VERSION}"
compose build
for image in postgres:16-alpine fosrl/newt:1.19.0; do
  docker image inspect "${image}" >/dev/null 2>&1 || docker pull "${image}"
done

config="$(mktemp)"
work="$(mktemp -d)"
trap 'rm -rf "${config}" "${work}"' EXIT
compose config --no-interpolate --format json > "${config}"
cd services/bindnet-desktop
# O programa de computador (icone e janela), com o agente remoto dentro, como no alvo «desktop».
log "a compilar o programa de computador"
../../scripts/build/remote-agent.sh linux-amd64
# As paginas dele, minificadas com o esbuild da imagem que acabou de compilar o painel.
tools="$(docker build -q --target build ../bindnet-frontend)"
docker run --rm --user "$(id -u):$(id -g)" -v "$(cd ../.. && pwd):$(cd ../.. && pwd):ro" -v "${work}:${work}" \
  -w "$(cd ../.. && pwd)" --entrypoint node "${tools}" scripts/build/minify-pages.mjs /src/node_modules \
  services/bindnet-desktop/internal/panel/static "${work}/pages"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOWORK=off go build -trimpath -overlay "${work}/pages/overlay.json" \
  -ldflags "-s -w -X main.version=${VERSION}" -o "${work}/bindnet-desktop" ./cmd/bindnet-desktop
mkdir -p "${work}/platform-tools"
(cd ../.. && platform_tools linux "$cache" "$work")
output=internal/installer/linux/payload/bindnet.tar.zst
go run ./cmd/native-payload -compose "${config}" -desktop "${work}/bindnet-desktop" \
  -tools "${work}/platform-tools" -output "${output}"
log "pronto: $(du -h "${output}" | cut -f1)"

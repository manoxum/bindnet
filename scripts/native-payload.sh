#!/usr/bin/env bash
set -euo pipefail

# Junta os servicos do Bindnet no ficheiro que o instalador sem Docker leva
# dentro (services/bindnet-desktop/cmd/bindnet-native). O Docker so e preciso aqui, na
# maquina que compila. As imagens tem etiqueta propria ("bindnet-native/..."):
# nada do stack em uso e reconstruido, reiniciado ou substituido, e os valores
# vem do .env.example, nunca do ambiente real.

cd "$(dirname "$0")/.."
export DOCKERHUB=bindnet-native STAGE=native DOCKERFILE=Dockerfile BINDNET_ENV_FILE=.env.example
VERSION="$(tr -d '[:space:]' < VERSION)"
export VERSION

log() { printf '[native-payload] %s\n' "$*"; }
compose() { docker compose --project-name bindnet-native-build --env-file .env.example -f docker-compose.assets.build.yml "$@"; }

log "a construir as imagens da versao ${VERSION}"
compose build
for image in postgres:16-alpine redis:7-alpine fosrl/newt:1.19.0; do
  docker image inspect "${image}" >/dev/null 2>&1 || docker pull "${image}"
done

config="$(mktemp)"
trap 'rm -f "${config}"' EXIT
compose config --no-interpolate --format json > "${config}"
cd services/bindnet-desktop
go run ./cmd/native-payload -compose "${config}" -output cmd/bindnet-native/payload/bindnet.tar.zst
log "pronto: $(du -h cmd/bindnet-native/payload/bindnet.tar.zst | cut -f1)"

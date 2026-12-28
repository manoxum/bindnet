#!/usr/bin/env bash
set -euo pipefail

# Preparacao do target "native" do kaxf.yml (Bindnet sem Docker): o kaxf corre isto antes de
# compilar e diz em KXF_PLATFORMS que plataformas vai gerar. So se junta o que cada uma leva.

cd "$(dirname "$0")/.."
platforms=",${KXF_PLATFORMS:?[native-prepare] KXF_PLATFORMS em falta: corra por \"kaxf bin build native\" (kaxf atualizado)},"

case "$platforms" in *,linux-arm64,*)
  echo "[native-prepare] o pacote de Linux so se gera para amd64: as imagens arm64 precisam de emulacao" >&2
  exit 1
esac
case "$platforms" in *,linux-*)
  ./scripts/native-payload.sh
esac
case "$platforms" in *,windows-*)
  ./scripts/windows-payload.sh
esac
case "$platforms" in *,darwin-*)
  ./scripts/darwin-payload.sh
esac

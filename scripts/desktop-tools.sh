#!/usr/bin/env bash
set -euo pipefail

# Poe o adb dentro do programa de computador que se instala sozinho (alvo «desktop» do kaxf.yml,
# etiqueta «bundleadb»). Os instaladores completos levam-no ao lado do programa (ver *-payload).
# BINDNET_BUNDLE_ADB=0 deixa-o de fora. Antes de distribuir, ver a licenca em docs/SoT/native.md.

cd "$(dirname "$0")/.."
log() { printf '[desktop-tools] %s\n' "$*"; }
# shellcheck source=payload-common.sh
source scripts/payload-common.sh
cache="${XDG_CACHE_HOME:-$HOME/.cache}/bindnet-desktop"
payload=services/bindnet-desktop/internal/remote/child/adb/payload
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
mkdir -p "$cache"
# Sem nada do que la ficou de outra vez.
find "$payload" -mindepth 2 ! -name .gitkeep -delete

# Sem plataformas pedidas (corrido a mao), prepara as tres. A Google so da o de Linux para amd64.
platforms=",${KXF_PLATFORMS:-linux-amd64,windows-amd64,darwin-amd64},"
for entry in linux-amd64:linux:linux windows-:win:windows darwin-:darwin:darwin; do
  IFS=: read -r wanted zip target <<<"$entry"
  case "$platforms" in *",$wanted"*) ;; *) continue ;; esac
  platform_tools "$zip" "$cache" "$stage/$target"
  [ ! -d "$stage/$target/platform-tools" ] || cp -r "$stage/$target/platform-tools/." "$payload/$target/"
done

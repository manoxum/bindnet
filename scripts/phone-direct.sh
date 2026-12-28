#!/usr/bin/env bash
set -euo pipefail

# Biblioteca da internet direta (Rust) para o app Android; traz o NDK, de varios GB.
# Corre pelo "kaxf bin build phone-direct", antes de services/bindnet-android/release.sh.

cd "$(dirname "$0")/.."
docker build -t bindnet-p2p-android services/bindnet-remote/p2p/android
mkdir -p services/bindnet-android/app/src/main/jniLibs
docker run --rm --user "$(id -u):$(id -g)" -e CARGO_HOME=/tmp/cargo -e CARGO_TARGET_DIR=/tmp/target \
  -v "$PWD/services/bindnet-remote:/src:ro" -v "$PWD/services/bindnet-android/app/src/main/jniLibs:/out" \
  bindnet-p2p-android sh p2p/android/build.sh /out

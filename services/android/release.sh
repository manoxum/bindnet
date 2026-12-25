#!/bin/sh
# Gera o APK de release e coloca-o em services/backend/mobileapp, de onde
# segue na imagem do backend para o painel o oferecer por QR.
#
# Assinatura: BINDNET_KEYSTORE, BINDNET_KEYSTORE_PASSWORD, BINDNET_KEY_ALIAS e
# BINDNET_KEY_PASSWORD; sem elas usa a chave de desenvolvimento desta maquina.
# O Android so atualiza um app assinado com a mesma chave: guarde-a.
set -eu
cd "$(dirname "$0")"
./gradlew :core:test :app:assembleRelease --console=plain -q
target=../backend/mobileapp
mkdir -p "$target"
install -m 0644 app/build/outputs/apk/release/app-release.apk "$target/bindnet.apk"
sed 's/^v//' ../../VERSION > "$target/version"
echo "[android] APK $(cat "$target/version") em $target ($(wc -c < "$target/bindnet.apk") bytes)"

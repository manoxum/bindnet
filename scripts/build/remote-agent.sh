#!/usr/bin/env bash
set -euo pipefail

# Compila em Docker o agente de controle remoto so para as plataformas pedidas e deixa-o em
# services/bindnet-desktop/internal/remote/binaries/bin, onde o programa de computador o vai
# buscar. Uso: remote-agent.sh [plataforma...]; sem argumentos valem as de KXF_PLATFORMS e, sem
# estas, todas (o Dockerfile do agente). Os das outras plataformas ficam como estavam.

cd "$(dirname "$0")/../../services/bindnet-desktop"
requested="${*:-${KXF_PLATFORMS:-}}"
args=()
[ -z "$requested" ] || args=(--build-arg "TARGETS=${requested//,/ }")
docker build -q "${args[@]}" --output internal/remote/binaries/bin ../bindnet-remote >/dev/null

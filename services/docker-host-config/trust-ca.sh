#!/bin/sh
# Instala a CA e o wrapper bindnet-runc no host e define TRUST_ENABLED.
# Incluido (".") pelo configure.sh: usa o seu log() e as suas variaveis.

# ---------------------------------------------------------------- CA / wrapper
TRUST_ENABLED=false
if [ "${DOCKER_TRUST_CA:-true}" = "true" ] && [ -d "${BIN_DIR}" ]; then
  tmp_ca="${BIN_DIR}/.ca.crt.$$"
  if curl -fsS --retry 30 --retry-delay 2 --retry-connrefused --max-time 5 \
        -o "${tmp_ca}" "${CA_URL}" 2>/dev/null \
     && openssl x509 -in "${tmp_ca}" -noout >/dev/null 2>&1; then
    chmod 644 "${tmp_ca}"
    if ! cmp -s "${tmp_ca}" "${BIN_DIR}/ca.crt" 2>/dev/null; then
      mv "${tmp_ca}" "${BIN_DIR}/ca.crt"
      log "CA do Bindnet instalada em ${HOST_BIN_DIR}/ca.crt."
    else
      rm -f "${tmp_ca}"
    fi
    cp /opt/bindnet-runc "${BIN_DIR}/.bindnet-runc.$$"
    chmod 755 "${BIN_DIR}/.bindnet-runc.$$"
    mv "${BIN_DIR}/.bindnet-runc.$$" "${BIN_DIR}/${RUNTIME_NAME}"
    # Autoteste NO HOST antes de registrar como runtime padrao: o wrapper
    # precisa executar (python3) e repassar a chamada ao runc.
    if nsenter -t 1 -m -- env BINDNET_RUNC_REAL=/bin/true \
         "${HOST_BIN_DIR}/${RUNTIME_NAME}" selftest >/dev/null 2>&1; then
      TRUST_ENABLED=true
    else
      log "AVISO: o wrapper nao executa no host (python3 ausente?); confianca na CA NAO habilitada."
    fi
  else
    rm -f "${tmp_ca}"
    log "AVISO: nao foi possivel obter a CA em ${CA_URL}; confianca na CA NAO habilitada nesta execucao."
  fi
elif [ "${DOCKER_TRUST_CA:-true}" = "true" ]; then
  log "AVISO: ${BIN_DIR} nao esta montado; confianca na CA NAO habilitada."
fi

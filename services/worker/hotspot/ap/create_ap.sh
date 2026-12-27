#!/usr/bin/env bash
# create_ap.sh - uma tentativa de subir o AP num canal. Sourced pelo
# entrypoint.sh. Fica acima das 150 linhas: e uma so funcao.

# try_create_ap tenta subir o hotspot num canal/banda especificos.
# Devolve 0 em sucesso (create_ap encerrado com exit code 0 - parada
# limpa via sinal, ver cleanup/trap mais abaixo), 2 para uma falha que
# trocar de canal/banda nunca resolve (conflito AP+estacao ou EBUSY ao
# configurar uma interface virtual), ou 1 para qualquer outra falha
# (ex.: "adapter can not transmit" nesse canal especifico).
CREATE_AP_LOG="/tmp/bindnet-hotspot-create_ap.log"

try_create_ap() {
  local band="$1"
  local channel="$2"
  local status=0
  local country="${WIFI_COUNTRY}"
  local -a virtual_interface_args=()

  # Algumas falhas de create_ap executam limpeza propria antes de
  # devolver erro. Como tentamos varios canais/bandas no mesmo processo,
  # garante novamente o uplink virtual antes de cada tentativa para que
  # o fallback seguinte nao quebre com "bn-uplink is not an interface".
  setup_bindnet_virtual_uplink || return 2

  # Uma interface AP virtual so e util quando ha uma associacao Wi-Fi
  # cliente que precisa ser preservada. Em alguns kernels/drivers (observado
  # com iwlwifi/AX211 no kernel 7.0), o driver aceita criar ap0 mas devolve
  # EBUSY quando o create_ap tenta trocar o MAC duplicado dessa interface.
  # Com a placa desconectada, usar diretamente a interface fisica evita essa
  # operacao sem perder funcionalidade; o uplink continua sendo bn-uplink.
  if sta_link_connected; then
    log "Wi-Fi cliente ativo em ${WIFI_INTERFACE}; preservando-o com uma interface AP virtual."
    # Um unico radio so transmite numa frequencia por vez: se
    # WIFI_INTERFACE (AP) e INTERNET_INTERFACE (STA) sao a mesma placa,
    # o AP fisicamente so pode subir no mesmo canal/banda que a
    # associacao Wi-Fi cliente ja esta usando agora - sobrescreve
    # band/channel desta tentativa (que podem vir de WIFI_CHANNEL fixo,
    # de rank_channels_for_band ou do ultimo canal bom) por esse
    # motivo, e nao por preferencia do usuario.
    local sta_band_channel
    if sta_band_channel="$(sta_current_band_channel)"; then
      local sta_band="${sta_band_channel% *}"
      local sta_channel="${sta_band_channel#* }"
      if [[ "${sta_band}" != "${band}" || "${sta_channel}" != "${channel}" ]]; then
        log "AVISO: ${WIFI_INTERFACE} esta associado em ${sta_band}GHz canal ${sta_channel} agora; um unico radio nao pode manter o AP em ${band}GHz canal ${channel} ao mesmo tempo - travando o hotspot no canal da estacao."
        band="${sta_band}"
        channel="${sta_channel}"
      fi
    else
      # Nunca sobe o AP com banda/canal nao confirmados contra a
      # estacao: um radio unico so transmite numa frequencia por vez,
      # entao banda/canal errados aqui (ex.: vindos de um candidato de
      # rank_channels_for_band) produzem um hostapd inconsistente com
      # a associacao real - confirmado ao vivo (create_ap forca o
      # canal certo nos bastidores, mas a banda/capacidades do hostapd
      # ficam erradas) resultando em clientes reais que nunca
      # completam a autenticacao ("did not acknowledge authentication
      # response"), mesmo com o AP aparecendo "ENABLED" no log.
      log "ERRO: nao foi possivel confirmar o canal atual da associacao Wi-Fi cliente de ${WIFI_INTERFACE} mesmo apos aguardar - subir o AP em ${band}GHz/canal ${channel} sem confirmar contra a estacao arrisca um hostapd com banda/canal incompativeis (clientes reais nao completam a autenticacao). Aguardando e tentando de novo."
      return 1
    fi
    # O canal acima ja e, por definicao, um canal que o firmware aceitou
    # transmitir para a associacao STA em curso - inclusive quando o phy
    # e self-managed e ignora WIFI_COUNTRY (ver regulatory.sh). Repassar
    # WIFI_COUNTRY pro hostapd nesse caso so arrisca a tabela de
    # canais/potencia propria do hostapd (independente do firmware)
    # rejeitar um canal que na pratica ja funciona - usa o pais que o
    # firmware self-managed realmente aplica, quando existir.
    local self_managed_country
    self_managed_country="$(self_managed_regulatory_country)"
    if [[ -n "${self_managed_country}" && "${self_managed_country}" != "${country}" ]]; then
      log "AVISO: usando pais regulatorio '${self_managed_country}' (imposto pelo firmware self-managed) no hostapd em vez de WIFI_COUNTRY='${WIFI_COUNTRY}', para nao rejeitar o canal ${channel} que a associacao Wi-Fi cliente ja usa de fato."
      country="${self_managed_country}"
    fi
  else
    # Wi-Fi para Wi-Fi (WIFI_INTERFACE == INTERNET_INTERFACE) sem
    # associacao agora: --no-virt sobe o AP usando a placa inteira,
    # sem nenhuma conexao cliente sobrando - o hotspot ficaria
    # "rodando" pro painel, mas sem internet nenhuma pra compartilhar,
    # ja que a mesma placa nao pode ser AP puro e estacao ao mesmo
    # tempo. Falha aqui (retentavel, ver loop de retry no fim do
    # script) em vez de aceitar um AP sem internet como sucesso.
    if [[ "${WIFI_INTERFACE}" == "${REAL_INTERNET_INTERFACE}" ]]; then
      log "ERRO: ${WIFI_INTERFACE} e INTERNET_INTERFACE sao a mesma placa (Wi-Fi para Wi-Fi), mas ela nao esta associada como cliente Wi-Fi agora - subir em --no-virt deixaria o hotspot 'rodando' sem internet nenhuma pra compartilhar. Aguardando a placa reconectar como cliente antes de tentar de novo."
      return 1
    fi
    # WIFI_AP_MODE=virtual sobe o AP numa ap0 mesmo SEM associacao a
    # preservar. O ganho nao e preservar conexao nenhuma (nao ha): e que
    # a placa fisica continua em modo "managed" e gerenciada pelo
    # NetworkManager, entao ela segue visivel no menu de rede do sistema
    # e da pra conectar a maquina a uma rede Wi-Fi DEPOIS, com o hotspot
    # ja no ar. Em --no-virt a placa inteira vira AP e simplesmente some
    # do sistema ate o hotspot parar.
    #
    # Isso so passou a ser viavel com o patch de patch-create-ap.sh: o
    # motivo historico de preferir --no-virt com a placa ociosa era o
    # create_ap morrer com "RTNETLINK ... Resource busy" ao trocar a MAC
    # da ap0 recem-criada (ver RULE.md). Com a troca movida para depois
    # do "ip link set down", esse impedimento deixou de existir.
    #
    # Continua valendo o limite fisico de "#channels <= 1"
    # (warn_ap_sta_channel_lock em radio_caps.sh): a rede Wi-Fi a que a
    # maquina se conectar depois tem que estar no mesmo canal do AP.
    if [[ "${WIFI_AP_MODE:-auto}" == "virtual" ]]; then
      log "${WIFI_INTERFACE} sem associacao Wi-Fi cliente, mas WIFI_AP_MODE=virtual: subindo o AP numa interface virtual mesmo assim, para a placa fisica continuar gerenciada pelo NetworkManager e disponivel para conectar a uma rede Wi-Fi depois."
    else
      virtual_interface_args=(--no-virt)
      log "${WIFI_INTERFACE} sem associacao Wi-Fi cliente; usando a interface fisica diretamente em modo AP (--no-virt). Para manter a placa disponivel no sistema, mude WIFI_AP_MODE para 'virtual' no painel."
    fi
  fi

  local band_display="${band}GHz"
  [[ "${ORIGINAL_WIFI_FREQ_BAND}" == "auto" ]] && band_display="auto (${band}GHz)"
  local channel_display="${channel}"
  [[ "${WIFI_CHANNEL}" == "auto" ]] && channel_display="auto (${channel})"

  log "Preparando hotspot '${WIFI_SSID}' em ${WIFI_INTERFACE}, internet via ${CREATE_AP_INTERNET_INTERFACE} (alimentado por ${REAL_INTERNET_INTERFACE})."
  log "Regiao Wi-Fi: ${country}; banda: ${band_display}; canal: ${channel_display}."
  log "Gateway do hotspot: ${HOTSPOT_GATEWAY}; DNS entregues por DHCP: ${DHCP_DNS_SERVERS}."
  log "Dominios de busca entregues por DHCP: ${DHCP_SEARCH_DOMAINS}."

  # ap_credential_args monta o SSID (+ passphrase, quando nao livre) como
  # os ultimos argumentos posicionais do create_ap. Passphrase OMITIDA
  # (nao vazia - ausente mesmo) e a forma suportada pelo proprio
  # create_ap de pedir rede aberta: ele so escreve as diretivas wpa_* no
  # hostapd.conf quando recebe uma passphrase (`if [[ -n "$PASSPHRASE"
  # ]]`, oblique/create_ap) - sem isso, hostapd sobe sem autenticacao
  # nenhuma. WIFI_OPEN=true nunca reusa uma WIFI_PASSWORD ja salva de uma
  # configuracao anterior com senha.
  local -a ap_credential_args=("${WIFI_SSID}")
  local security_display="WPA2 (com senha)"
  if [[ "${WIFI_OPEN}" == "true" ]]; then
    security_display="livre (sem senha, rede aberta)"
  else
    ap_credential_args+=("${WIFI_PASSWORD}")
  fi
  log "Seguranca: ${security_display}."

  # CLIENT_ISOLATION=true liga o ap_isolate do hostapd
  # (--isolate-clients): o AP para de retransmitir frames entre as
  # proprias estacoes em L2, e todo trafego cliente<->cliente passa a
  # depender do hairpin L3 controlado pelo worker (proxy_arp_pvlan +
  # chain BINDNET-ISOLATION, ver internal/shaping/isolation_rules.go) -
  # e la que as regras de comunicacao do painel sao aplicadas.
  local -a isolation_args=()
  if [[ "${CLIENT_ISOLATION:-false}" == "true" ]]; then
    isolation_args=(--isolate-clients)
    log "Isolamento de clientes: ATIVADO (ap_isolate; comunicacao entre clientes controlada pelas regras do painel)."
  else
    log "Isolamento de clientes: desativado (clientes comunicam livremente entre si)."
  fi

  # Roda em segundo plano e usa "wait $PID" (em vez de um pipe em
  # primeiro plano) de proposito: o bash so garante que um trap (ver
  # "trap cleanup EXIT" / "trap ... INT TERM" mais abaixo) interrompe e
  # roda durante um "wait" explicito - bloqueado dentro de um pipe em
  # primeiro plano, o SIGTERM do "docker compose stop"/painel fica pendente ate
  # o create_ap terminar sozinho (nunca termina, ele serve o hotspot
  # indefinidamente), e o Docker acaba forcando SIGKILL apos o prazo,
  # sem o cleanup rodar - deixando a interface virtual orfa (ver
  # remove_stale_virtual_interfaces acima).
  create_ap \
    "${virtual_interface_args[@]}" \
    "${isolation_args[@]}" \
    --no-dns \
    --dhcp-dns "${DHCP_DNS_SERVERS}" \
    --country "${country}" \
    --freq-band "${band}" \
    -c "${channel}" \
    -g "${HOTSPOT_GATEWAY}" \
    "${WIFI_INTERFACE}" \
    "${CREATE_AP_INTERNET_INTERFACE}" \
    "${ap_credential_args[@]}" > >(tee "${CREATE_AP_LOG}") 2>&1 &
  CREATE_AP_PID=$!
  start_beacon_failure_watcher "${CREATE_AP_LOG}" "${CREATE_AP_PID}" "${band}" "${channel}"
  wait "${CREATE_AP_PID}" || status=$?
  stop_beacon_failure_watcher
  CREATE_AP_PID=

  # Registra falha no historico persistente (history.sh) se o AP nunca
  # chegou a subir nesse banda/canal. O SUCESSO ja foi registrado ao
  # vivo por start_beacon_failure_watcher (watchdog.sh) no instante em
  # que "AP-ENABLED" apareceu - nao registrar de novo aqui: "wait" so
  # retorna quando o create_ap eventualmente sai (parada pedida,
  # possivelmente dias depois, ou uma queda por outro motivo), nunca no
  # momento do sucesso de verdade, entao nunca sobrescreve/duplica o que
  # ja foi contado.
  #
  # "AP-ENABLED ausente" NAO basta pra culpar o canal: qualquer coisa
  # que mate o create_ap antes do AP subir produz o mesmo sintoma. Por
  # isso channel_failure_is_attributable (history.sh) filtra as causas
  # conhecidamente alheias ao canal antes de contar a falha.
  if ! grep -q 'AP-ENABLED' "${CREATE_AP_LOG}" 2>/dev/null; then
    if channel_failure_is_attributable "${CREATE_AP_LOG}"; then
      record_channel_result "${band}" "${channel}" 0
    else
      log "Falha nesta tentativa nao e atribuivel ao canal ${channel} (${band}GHz) - nao contando contra ele no historico."
    fi
  fi

  # LAST_GOOD_BAND/LAST_GOOD_CHANNEL (globais, declaradas mais abaixo)
  # guardam o ultimo canal que realmente conseguiu subir o AP nesta
  # execucao - o loop de retry no fim do script tenta esse canal
  # direto antes de repetir a varredura completa.
  if [[ "${status}" -eq 0 ]]; then
    LAST_GOOD_BAND="${band}"
    LAST_GOOD_CHANNEL="${channel}"
  fi

  if [[ "${status}" -ne 0 ]] && grep -qi 'can not be a station.*and an AP at the same time' "${CREATE_AP_LOG}"; then
    log "ERRO: ${WIFI_INTERFACE} ainda esta associado como estacao (cliente Wi-Fi) - o driver desta placa nao suporta AP+estacao simultaneos, e trocar de canal/banda nao muda isso. Use outra placa para o hotspot ou outra interface Wi-Fi compatível com AP+STA."
    return 2
  fi

  if [[ "${status}" -ne 0 ]] && grep -qi 'RTNETLINK answers: Resource busy' "${CREATE_AP_LOG}"; then
    log "ERRO: o driver deixou criar a interface AP virtual, mas recusou configura-la (RTNETLINK: Resource busy). Desconecte ${WIFI_INTERFACE} da rede Wi-Fi cliente para o Bindnet usar automaticamente --no-virt, ou atualize/reverta o kernel/firmware do adaptador. Trocar de canal nao resolve esta causa."
    return 2
  fi

  return "${status}"
}

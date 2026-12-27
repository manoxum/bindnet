#!/usr/bin/env bash
# dhcp.sh - dominios de busca e servidores DNS entregues por DHCP. Ao ser
# sourced pelo entrypoint.sh calcula e exporta as variaveis DHCP_*.

normalize_search_domains() {
  local raw="${DNS_SEARCH_DOMAINS:-${DNS_LOCAL_TLDS:-local,test,example}}"
  local domain
  local -a domains=()

  raw="${raw//;/,}"
  raw="${raw// /,}"
  IFS=',' read -r -a domains <<< "${raw}"

  for i in "${!domains[@]}"; do
    domain="${domains[$i],,}"
    # Descarta prefixos wildcard ("*.", "**.", ".") e ponto final, igual
    # ao normalizeZone do dns-provider - DNS_LOCAL_TLDS aceita sufixos
    # com varios labels ("local.com", "a.b.local") como TLD local.
    while [[ "${domain}" == .* || "${domain}" == \** ]]; do
      domain="${domain#.}"
      domain="${domain#\*}"
    done
    domain="${domain%.}"
    [[ -n "${domain}" ]] || continue
    if ! [[ "${domain}" =~ ^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$ ]]; then
      log "ERRO: DNS_SEARCH_DOMAINS/DNS_LOCAL_TLDS contem dominio invalido para DHCP: ${domain}"
      exit 1
    fi
    printf '%s\n' "${domain}"
  done | awk '!seen[$0]++' | paste -sd, -
}

normalize_dns_fallbacks() {
  local raw
  local server
  local -a servers=()

  if [[ -v HOTSPOT_DNS_FALLBACKS ]]; then
    raw="${HOTSPOT_DNS_FALLBACKS}"
  else
    raw="1.1.1.1,8.8.8.8"
  fi
  raw="${raw//;/,}"
  raw="${raw// /,}"
  IFS=',' read -r -a servers <<< "${raw}"

  for i in "${!servers[@]}"; do
    server="${servers[$i]}"
    [[ -n "${server}" ]] || continue
    if ! [[ "${server}" =~ ^[0-9]{1,3}(\.[0-9]{1,3}){3}$ ]]; then
      log "ERRO: HOTSPOT_DNS_FALLBACKS contem DNS IPv4 invalido para DHCP: ${server}"
      exit 1
    fi
    printf '%s\n' "${server}"
  done | awk '!seen[$0]++' | paste -sd, -
}

DHCP_SEARCH_DOMAINS="$(normalize_search_domains)"
DHCP_DOMAIN="${DHCP_SEARCH_DOMAINS%%,*}"
DHCP_DNS_FALLBACKS="$(normalize_dns_fallbacks)"
DHCP_DNS_SERVERS="${HOTSPOT_GATEWAY}"
if [[ -n "${DHCP_DNS_FALLBACKS}" ]]; then
  DHCP_DNS_SERVERS="${DHCP_DNS_SERVERS},${DHCP_DNS_FALLBACKS}"
fi
export DHCP_SEARCH_DOMAINS DHCP_DOMAIN DHCP_DNS_SERVERS

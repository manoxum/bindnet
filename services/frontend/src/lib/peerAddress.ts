// Helpers de endereço de peers Bindnet: "host:porta" (canal direto na rede)
// ou a URL do gateway Pangolin do outro Bindnet (https://dominio).
import type { BindnetNode, DiscoveredPeer } from "./meshTypes";

export function splitPeers(raw?: string) {
  return (raw ?? "")
    .split(/[,\s;]+/)
    .map((peer) => peer.trim())
    .filter(Boolean);
}

export function joinPeers(peers: string[]) {
  return peers.join(",");
}

/** Endereço do gateway Pangolin de um Bindnet (https://...). */
export function isGatewayAddress(value: string) {
  return /^https:\/\//i.test(value.trim());
}

export function normalizePeerAddress(value: string) {
  const trimmed = value.trim().replace(/\/+$/, "");
  if (isGatewayAddress(trimmed)) return trimmed.toLowerCase().replace(/:443$/, "");
  return trimmed.replace(/^https?:\/\//, "");
}

/** host:porta, ou https://dominio[:porta] sem caminho (gateway Pangolin). */
export function isValidPeerAddress(value: string) {
  const address = normalizePeerAddress(value);
  if (isGatewayAddress(address)) {
    return /^https:\/\/[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+(:\d{1,5})?$/.test(address) &&
      !/^https:\/\/[\d.]+(:\d+)?$/.test(address);
  }
  return /^[^\s/:?#@]+:\d{1,5}$/.test(address);
}

function gatewayUrl(address: string) {
  try {
    return new URL(address);
  } catch {
    return undefined;
  }
}

export function peerHost(address: string) {
  if (isGatewayAddress(address)) return gatewayUrl(address)?.hostname ?? address;
  return address.includes(":") ? address.split(":")[0] : address;
}

export function peerPort(address: string) {
  if (isGatewayAddress(address)) return gatewayUrl(address)?.port || "443";
  const parts = address.split(":");
  return parts.length > 1 ? parts[parts.length - 1] : "";
}

/** Todos os endereços conhecidos de um servidor descoberto ou de um nó. */
export function allAddresses(item: Pick<DiscoveredPeer | BindnetNode, "address" | "addresses"> & { gateway?: string }) {
  const values = [...(item.addresses?.length ? item.addresses : [item.address]), ...(item.gateway ? [item.gateway] : [])];
  return [...new Set(values.map(normalizePeerAddress).filter(Boolean))];
}

/** Verdadeiro se `address` (host:porta) aponta para um dos IPs do nó. */
export function nodeHasHost(node: BindnetNode, address: string) {
  const host = peerHost(address);
  return allAddresses(node).some((candidate) => peerHost(candidate) === host);
}

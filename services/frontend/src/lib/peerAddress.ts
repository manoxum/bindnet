// Helpers de endereço "host:porta" de peers Bindnet.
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

export function normalizePeerAddress(value: string) {
  return value.trim().replace(/^https?:\/\//, "").replace(/\/+$/, "");
}

export function peerHost(address: string) {
  return address.includes(":") ? address.split(":")[0] : address;
}

export function peerPort(address: string) {
  const parts = address.split(":");
  return parts.length > 1 ? parts[parts.length - 1] : "";
}

/** Todos os endereços conhecidos de um servidor descoberto ou de um nó. */
export function allAddresses(item: Pick<DiscoveredPeer | BindnetNode, "address" | "addresses">) {
  const values = item.addresses?.length ? item.addresses : [item.address];
  return [...new Set(values.map(normalizePeerAddress).filter(Boolean))];
}

/** Verdadeiro se `address` (host:porta) aponta para um dos IPs do nó. */
export function nodeHasHost(node: BindnetNode, address: string) {
  const host = peerHost(address);
  return allAddresses(node).some((candidate) => peerHost(candidate) === host);
}

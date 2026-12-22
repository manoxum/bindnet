// Decide quais servidores da busca ainda podem ser adicionados. A comparação
// é por servidor (fingerprint), não por IP: se qualquer endereço do servidor
// já é peer direto, ele inteiro já está na malha.
import type { BindnetNode, DiscoveredPeer } from "./meshTypes";
import { allAddresses, normalizePeerAddress, splitPeers } from "./peerAddress";

function knownFingerprints(nodes: BindnetNode[]) {
  return new Set(
    nodes
      .filter((node) => node.kind === "local" || node.kind === "direct")
      .map((node) => node.fingerprint)
      .filter(Boolean) as string[],
  );
}

export function isConfiguredServer(peer: DiscoveredPeer, config: Record<string, string> | undefined, nodes: BindnetNode[]) {
  const configured = new Set(splitPeers(config?.DISCOVER_CONFIGURED_PEERS).map(normalizePeerAddress));
  if (allAddresses(peer).some((address) => configured.has(address))) return true;
  return !!peer.fingerprint && knownFingerprints(nodes).has(peer.fingerprint);
}

export function discoveryCandidates(
  discovered: DiscoveredPeer[] | undefined,
  config: Record<string, string> | undefined,
  nodes: BindnetNode[],
) {
  return (discovered ?? []).filter((peer) => !isConfiguredServer(peer, config, nodes));
}

/** Servidor da busca que responde em `address`, se houver. */
export function discoveredServerAt(discovered: DiscoveredPeer[] | undefined, address: string) {
  const target = normalizePeerAddress(address);
  return (discovered ?? []).find((peer) => allAddresses(peer).includes(target));
}

/** Nomes usados por mais de um servidor (fingerprints diferentes). */
export function duplicatedNames(peers: DiscoveredPeer[]) {
  const counts = new Map<string, number>();
  for (const peer of peers) counts.set(peer.nodeName, (counts.get(peer.nodeName) ?? 0) + 1);
  return new Set([...counts].filter(([, count]) => count > 1).map(([name]) => name));
}

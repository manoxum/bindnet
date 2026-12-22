// Decide o que a busca oferece. A comparação é por servidor (fingerprint),
// não por IP: um servidor já vinculado continua na lista só se tiver IPs que
// ainda não são canais configurados (o nó local escolhe o canal a usar).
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

function configuredAddresses(config: Record<string, string> | undefined) {
  return new Set(splitPeers(config?.DISCOVER_CONFIGURED_PEERS).map(normalizePeerAddress));
}

/** O servidor já faz parte da malha (por algum IP ou pelo fingerprint). */
export function isConfiguredServer(peer: DiscoveredPeer, config: Record<string, string> | undefined, nodes: BindnetNode[]) {
  const configured = configuredAddresses(config);
  if (allAddresses(peer).some((address) => configured.has(address))) return true;
  return !!peer.fingerprint && knownFingerprints(nodes).has(peer.fingerprint);
}

/** IPs do servidor que ainda não são canais configurados. */
export function missingChannels(peer: DiscoveredPeer, config: Record<string, string> | undefined) {
  const configured = configuredAddresses(config);
  return allAddresses(peer).filter((address) => !configured.has(address));
}

export interface DiscoveryCandidate {
  peer: DiscoveredPeer;
  /** Já vinculado: a busca só oferece os canais (IPs) que faltam. */
  linked: boolean;
  missing: string[];
}

export function discoveryCandidates(
  discovered: DiscoveredPeer[] | undefined,
  config: Record<string, string> | undefined,
  nodes: BindnetNode[],
): DiscoveryCandidate[] {
  return (discovered ?? [])
    .map((peer) => ({ peer, linked: isConfiguredServer(peer, config, nodes), missing: missingChannels(peer, config) }))
    .filter((candidate) => !candidate.linked || candidate.missing.length > 0);
}

/** Nomes usados por mais de um servidor (fingerprints diferentes). */
export function duplicatedNames(peers: DiscoveredPeer[]) {
  const counts = new Map<string, number>();
  for (const peer of peers) counts.set(peer.nodeName, (counts.get(peer.nodeName) ?? 0) + 1);
  return new Set([...counts].filter(([, count]) => count > 1).map(([name]) => name));
}

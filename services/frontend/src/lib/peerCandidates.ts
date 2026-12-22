// Decide o que a busca oferece. A comparação é por servidor (fingerprint):
// quem já tem um emparelhamento aberto (ativo ou pendente) aparece marcado
// e não pode receber outro pedido até esse terminar.
import type { DiscoveredPeer } from "./meshTypes";
import { isOpenPairing, type Pairing } from "./pairing";

export interface DiscoveryCandidate {
  peer: DiscoveredPeer;
  /** Emparelhamento aberto com este servidor, se existir. */
  pairing?: Pairing;
}

export function discoveryCandidates(discovered: DiscoveredPeer[] | undefined, pairings: Pairing[]): DiscoveryCandidate[] {
  const open = new Map(pairings.filter(isOpenPairing).map((pairing) => [pairing.peerFingerprint, pairing]));
  return (discovered ?? []).map((peer) => ({ peer, pairing: peer.fingerprint ? open.get(peer.fingerprint) : undefined }));
}

/** Nomes usados por mais de um servidor (fingerprints diferentes). */
export function duplicatedNames(peers: DiscoveredPeer[]) {
  const counts = new Map<string, number>();
  for (const peer of peers) counts.set(peer.nodeName, (counts.get(peer.nodeName) ?? 0) + 1);
  return new Set([...counts].filter(([, count]) => count > 1).map(([name]) => name));
}

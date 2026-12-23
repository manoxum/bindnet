// Tipos da malha Bindnet como o backend os devolve (/api/dns/*).

export interface DiscoveredPeer {
  /** Endereço principal do servidor (o primeiro de `addresses`). */
  address: string;
  /** Todos os endereços em que o mesmo servidor (mesmo fingerprint) respondeu. */
  addresses?: string[];
  nodeName: string;
  fingerprint?: string;
  source: string;
  lastSeenAt: string;
  domains?: string[];
  /** Entrada pública (gateway Pangolin) anunciada pelo servidor. */
  gateway?: string;
  /** Versão do Bindnet (só aparecem versões compatíveis com a deste). */
  version?: string;
}

export interface DiscoverRoute {
  domain: string;
  owner: string;
  ownerFingerprint?: string;
  nextHop: string;
  /** Gateway Pangolin do dono da rota (caminho alternativo do túnel local). */
  ownerGateway?: string;
  /** Todos os canais do vizinho por onde a rota chega (IPs e/ou URL do gateway). */
  nextHops?: string[];
  distance: number;
  source: string;
  state: string;
  lastSeenAt: string;
}

export interface DiscoveredServer {
  name: string;
  zone: string;
  source: string;
  kind: string;
  file?: string;
}

export interface LocalBindnetNode {
  nodeName: string;
  fingerprint?: string;
  domains: string[];
  port: string;
}

import type { Pairing } from "./pairing";

export type BindnetNodeKind = "local" | "direct" | "inferred";

export interface BindnetNode {
  id: string;
  name: string;
  address: string;
  /** Peers diretos: todos os endereços configurados do mesmo servidor. */
  addresses?: string[];
  host?: string;
  port?: string;
  fingerprint?: string;
  domains?: string[];
  kind: BindnetNodeKind;
  source: string;
  lastSeenAt?: string;
  /** Emparelhamento com este servidor (nós diretos). */
  pairing?: Pairing;
}

export interface MeshData {
  config: Record<string, string>;
  localNode: LocalBindnetNode;
  peers: DiscoveredPeer[];
  pairings: Pairing[];
  routes: DiscoverRoute[];
  localServices: DiscoveredServer[];
  nodes: BindnetNode[];
}

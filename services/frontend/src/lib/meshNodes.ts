// Monta a lista de nós da malha: o local, os peers diretos configurados e os
// nós aprendidos por rota. Um servidor é identificado pelo fingerprint, não
// pelo IP: vários endereços configurados do mesmo servidor viram um só nó.
import type { BindnetNode, DiscoveredPeer, DiscoveredServer, DiscoverRoute, LocalBindnetNode } from "./meshTypes";
import { normalizePeerAddress, peerHost, peerPort, splitPeers } from "./peerAddress";

export function unique(values: Array<string | undefined>) {
  return [...new Set(values.map((value) => value?.trim()).filter(Boolean) as string[])];
}

export function isLocalRoute(route: DiscoverRoute, localName: string, localFingerprint?: string) {
  if (localFingerprint && route.ownerFingerprint === localFingerprint) return true;
  return route.owner === localName || route.source === "self";
}

function directNodes(config: Record<string, string>, peers: DiscoveredPeer[]) {
  const peerByAddress = new Map<string, DiscoveredPeer>();
  for (const peer of peers) {
    for (const address of [...(peer.addresses?.length ? peer.addresses : [peer.address]), ...(peer.gateway ? [peer.gateway] : [])]) {
      peerByAddress.set(normalizePeerAddress(address), peer);
    }
  }
  return splitPeers(config.DISCOVER_CONFIGURED_PEERS).map((address): BindnetNode => {
    const meta = peerByAddress.get(normalizePeerAddress(address));
    return {
      id: `peer:${address}`,
      name: meta?.nodeName && meta.nodeName !== meta.address ? meta.nodeName : address,
      address,
      addresses: [address],
      host: peerHost(address),
      port: peerPort(address),
      fingerprint: meta?.fingerprint,
      domains: meta?.domains,
      kind: "direct",
      source: "manual",
      lastSeenAt: meta?.lastSeenAt,
    };
  });
}

// Completa nome/fingerprint/domínios dos peers diretos com as rotas que cada
// um anuncia como dono (distância 1 vinda do seu IP).
function enrichFromRoutes(nodes: BindnetNode[], routes: DiscoverRoute[], localName: string, localFingerprint?: string) {
  const byHost = new Map(nodes.map((node) => [peerHost(node.address), node]));
  for (const route of routes) {
    if (isLocalRoute(route, localName, localFingerprint) || route.distance !== 1) continue;
    // O canal em uso pode ser outro endereço do mesmo servidor (IP ou URL do
    // gateway Pangolin): todos os canais da rota identificam o nó.
    for (const channel of unique([route.source, ...(route.nextHops ?? [])])) {
      const direct = byHost.get(peerHost(channel));
      if (direct) enrichNode(direct, route);
    }
  }
}

function enrichNode(direct: BindnetNode, route: DiscoverRoute) {
  if (direct.name === direct.address && route.owner) direct.name = route.owner;
  if (!direct.fingerprint && route.ownerFingerprint) direct.fingerprint = route.ownerFingerprint;
  direct.domains = unique([...(direct.domains ?? []), route.domain]);
  direct.lastSeenAt = direct.lastSeenAt || route.lastSeenAt;
}

// Funde peers diretos com o mesmo fingerprint (o mesmo servidor configurado
// por mais de um IP). O primeiro endereço configurado dá o id do nó.
function mergeSameServer(nodes: BindnetNode[]) {
  const merged: BindnetNode[] = [];
  const byFingerprint = new Map<string, BindnetNode>();
  for (const node of nodes) {
    const existing = node.fingerprint ? byFingerprint.get(node.fingerprint) : undefined;
    if (!existing) {
      merged.push(node);
      if (node.fingerprint) byFingerprint.set(node.fingerprint, node);
      continue;
    }
    existing.addresses = unique([...(existing.addresses ?? []), ...(node.addresses ?? [])]);
    existing.domains = unique([...(existing.domains ?? []), ...(node.domains ?? [])]);
    if (existing.name === existing.address && node.name !== node.address) existing.name = node.name;
    existing.lastSeenAt = existing.lastSeenAt || node.lastSeenAt;
  }
  return merged;
}

export function buildNodes(
  config: Record<string, string>,
  peers: DiscoveredPeer[],
  routes: DiscoverRoute[],
  localServices: DiscoveredServer[],
  localNode: LocalBindnetNode,
): BindnetNode[] {
  const localName = localNode.nodeName?.trim() || config.DISCOVER_NODE_NAME?.trim() || "este-servidor";
  const port = localNode.port || config.DISCOVER_PORT || "8531";
  const nodes = new Map<string, BindnetNode>();

  nodes.set("local", {
    id: "local",
    name: localName,
    address: `127.0.0.1:${port}`,
    host: "127.0.0.1",
    port,
    fingerprint: localNode.fingerprint,
    domains: unique([...(localNode.domains ?? []), ...localServices.map((service) => service.name)]),
    kind: "local",
    source: "self",
  });

  const direct = directNodes(config, peers);
  enrichFromRoutes(direct, routes, localName, localNode.fingerprint);
  const directs = mergeSameServer(direct);
  for (const node of directs) nodes.set(node.id, node);

  const directFingerprints = new Set(directs.map((node) => node.fingerprint).filter(Boolean) as string[]);
  const directNames = new Set(directs.map((node) => node.name).filter(Boolean));

  for (const route of routes) {
    if (!route.owner || isLocalRoute(route, localName, localNode.fingerprint)) continue;
    if (route.ownerFingerprint && directFingerprints.has(route.ownerFingerprint)) continue;
    if (directNames.has(route.owner)) continue;
    const id = route.ownerFingerprint ? `owner:${route.ownerFingerprint}` : `owner:${route.owner}`;
    const existing = nodes.get(id);
    if (existing) {
      existing.domains = unique([...(existing.domains ?? []), route.domain]);
      continue;
    }
    nodes.set(id, {
      id,
      name: route.owner,
      address: route.nextHop ? `via ${route.nextHop}` : "rota aprendida",
      host: route.nextHop || peerHost(route.source),
      fingerprint: route.ownerFingerprint,
      domains: [route.domain],
      kind: "inferred",
      source: route.distance <= 1 ? "rota direta" : "rota indireta",
      lastSeenAt: route.lastSeenAt,
    });
  }

  return [...nodes.values()].sort((a, b) => {
    const order = { local: 0, direct: 1, inferred: 2 };
    return order[a.kind] - order[b.kind] || a.name.localeCompare(b.name);
  });
}

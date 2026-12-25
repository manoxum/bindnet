// Monta a lista de nós da malha: o local, um por emparelhamento e os nós
// aprendidos por rota. Só emparelhamentos ativos trocam rotas e serviços.
import type { BindnetNode, DiscoveredServer, DiscoverRoute, LocalBindnetNode } from "./meshTypes";
import type { Pairing } from "./pairing";
import { peerHost, peerPort } from "./peerAddress";

export function unique(values: Array<string | undefined>) {
  return [...new Set(values.map((value) => value?.trim()).filter(Boolean) as string[])];
}

export function isLocalRoute(route: DiscoverRoute, localName: string, localFingerprint?: string) {
  if (localFingerprint && route.ownerFingerprint === localFingerprint) return true;
  return route.owner === localName || route.source === "self";
}

// Um nó por emparelhamento (ativo, pendente ou terminado): o cartão mostra
// o estado real e permite revogar ou remover o registo.
function pairingNodes(pairings: Pairing[]): BindnetNode[] {
  return pairings.map((pairing): BindnetNode => {
    const addresses = unique([...pairing.channels, pairing.peerGateway]);
    const address = addresses[0] ?? (pairing.mobile ? "celular Android" : pairing.peerFingerprint);
    return {
      id: `pairing:${pairing.id}`,
      name: pairing.peerName || address,
      address,
      addresses,
      host: peerHost(address),
      port: peerPort(address),
      fingerprint: pairing.peerFingerprint,
      domains: [...pairing.peerOfferServices],
      kind: "direct",
      source: "emparelhamento",
      lastSeenAt: pairing.lastContactAt,
      pairing,
    };
  });
}

// Junta aos nós as rotas que cada dono anuncia (mesmo fingerprint).
function enrichFromRoutes(nodes: BindnetNode[], routes: DiscoverRoute[]) {
  for (const route of routes) {
    for (const node of nodes) {
      if (!route.ownerFingerprint || route.ownerFingerprint !== node.fingerprint || node.pairing?.status !== "active") continue;
      node.domains = unique([...(node.domains ?? []), route.domain]);
      node.lastSeenAt = node.lastSeenAt || route.lastSeenAt;
    }
  }
}

export function buildNodes(
  config: Record<string, string>,
  pairings: Pairing[],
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

  const directs = pairingNodes(pairings);
  enrichFromRoutes(directs, routes);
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

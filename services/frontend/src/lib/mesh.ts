import { useQuery } from "@tanstack/react-query";
import { Globe2, Network, Route } from "lucide-react";
import { api } from "@/lib/api";
import type { BindnetNode, BindnetNodeKind, DiscoveredPeer, DiscoveredServer, DiscoverRoute, LocalBindnetNode, MeshData } from "./meshTypes";
import { buildNodes, isLocalRoute } from "./meshNodes";
import { joinPeers, nodeHasHost, normalizePeerAddress, splitPeers } from "./peerAddress";

export type * from "./meshTypes";
export { buildNodes } from "./meshNodes";
export {
  allAddresses,
  isGatewayAddress,
  isValidPeerAddress,
  joinPeers,
  nodeHasHost,
  normalizePeerAddress,
  peerHost,
  peerPort,
  splitPeers,
} from "./peerAddress";

/** Remove dos peers diretos todos os endereços do servidor (mesmo fingerprint). */
export async function unlinkPeerAddress(config: Record<string, string> | undefined, address: string | string[]) {
  const targets = new Set((Array.isArray(address) ? address : [address]).map(normalizePeerAddress).filter(Boolean));
  const peers = splitPeers(config?.DISCOVER_CONFIGURED_PEERS);
  const remaining = peers.filter((peer) => !targets.has(normalizePeerAddress(peer)));

  if (targets.size === 0 || remaining.length === peers.length) {
    throw new Error("Este Bindnet não está vinculado manualmente.");
  }

  await api.patch("/dns/config", { DISCOVER_CONFIGURED_PEERS: joinPeers(remaining) });
  await api.post("/dns/apply");
}

export function remoteRouteMode(config?: Record<string, string>) {
  return config?.DISCOVER_REMOTE_ROUTES === "manual" ? "manual" : "auto";
}

export function nodePath(id: string) {
  return `/bindnets/${encodeURIComponent(id)}`;
}

export function remoteRoutes(data: MeshData) {
  const localName = data.localNode.nodeName || data.config.DISCOVER_NODE_NAME || "este-servidor";
  return data.routes.filter((route) => !isLocalRoute(route, localName, data.localNode.fingerprint));
}

export function useMeshData() {
  return useQuery<MeshData>({
    queryKey: ["bindnets", "mesh"],
    queryFn: async () => {
      const [config, peers, routes, localServices, localNode] = await Promise.all([
        api.get<Record<string, string>>("/dns/config"),
        api.get<DiscoveredPeer[]>("/dns/peers"),
        api.get<DiscoverRoute[]>("/dns/routes"),
        api.get<DiscoveredServer[]>("/dns/discovered-servers"),
        api.get<LocalBindnetNode>("/dns/node"),
      ]);
      // Os sites gerados pela exposição na malha não são serviços próprios.
      const services = localServices.filter((service) => !service.file?.includes("bindnet-expose-"));
      return { config, localNode, peers, routes, localServices: services, nodes: buildNodes(config, peers, routes, services, localNode) };
    },
    refetchInterval: 10000,
  });
}

export function nodeTone(kind: BindnetNodeKind) {
  if (kind === "local") return "border-emerald-500/40 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300";
  if (kind === "direct") return "border-sky-500/40 bg-sky-500/10 text-sky-700 dark:text-sky-300";
  return "border-amber-500/40 bg-amber-500/10 text-amber-700 dark:text-amber-300";
}

export function nodeLabel(kind: BindnetNodeKind) {
  if (kind === "local") return "local";
  if (kind === "direct") return "direto";
  return "indireto";
}

export function formatSeen(value?: string) {
  if (!value) return "sem leitura";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString();
}

export function serviceRowsForNode(node: BindnetNode, data: MeshData) {
  if (node.kind === "local") {
    return data.localServices.map((service) => ({
      name: service.name,
      detail: service.kind,
      state: "local",
      via: "nginx-ui",
    }));
  }

  const routes = data.routes.filter((route) => {
    if (node.fingerprint && route.ownerFingerprint === node.fingerprint) return true;
    if (!node.fingerprint && route.owner === node.name) return true;
    return node.kind === "direct" && nodeHasHost(node, route.source) && route.distance === 1;
  });

  return routes.map((route) => ({
    name: route.domain,
    detail: `${route.distance} salto${route.distance === 1 ? "" : "s"}`,
    state: route.state,
    via: route.nextHop || route.source,
  }));
}

/** Canal (IP) que o dns-provider local escolheu para falar com o peer direto. */
export function activeChannel(node: BindnetNode, routes: DiscoverRoute[]) {
  if (node.kind !== "direct") return undefined;
  const own = routes.find(
    (route) => route.distance === 1 && route.state === "ok" && nodeHasHost(node, route.source) &&
      (!node.fingerprint || route.ownerFingerprint === node.fingerprint),
  );
  return own?.source;
}

export function routesViaNode(node: BindnetNode, routes: DiscoverRoute[]) {
  if (node.kind !== "direct") return [];
  return routes.filter((route) => {
    if (!nodeHasHost(node, route.source)) return false;
    if (node.fingerprint && route.ownerFingerprint === node.fingerprint) return false;
    return route.owner !== node.name;
  });
}

export function neighborRows(node: BindnetNode, data: MeshData) {
  if (node.kind === "local") {
    return data.nodes.filter((candidate) => candidate.kind === "direct");
  }

  const indirectNames = new Set(routesViaNode(node, data.routes).map((route) => route.owner).filter(Boolean));
  return data.nodes.filter((candidate) => candidate.id === "local" || indirectNames.has(candidate.name));
}

export function metricCards(node: BindnetNode, data: MeshData) {
  const services = serviceRowsForNode(node, data).length;
  const neighbors = neighborRows(node, data).length;
  const routed = node.kind === "direct" ? routesViaNode(node, data.routes).length : remoteRoutes(data).length;
  return [
    { label: "Serviços", value: services, icon: Globe2 },
    { label: "Vizinhos", value: neighbors, icon: Network },
    { label: "Rotas", value: routed, icon: Route },
  ];
}

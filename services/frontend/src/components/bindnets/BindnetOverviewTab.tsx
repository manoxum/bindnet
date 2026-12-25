import { Cable, Clock, DoorOpen, Fingerprint, Globe2, Network, Radar, Tag, type LucideIcon } from "lucide-react";
import { MeshGatewayCard } from "@/components/bindnets/MeshGatewayCard";
import { activeChannel, allAddresses, formatSeen, nodeLabel, type BindnetNode, type DiscoverRoute, type metricCards } from "@/lib/mesh";

interface BindnetOverviewTabProps {
  node: BindnetNode;
  metrics: ReturnType<typeof metricCards>;
  routes?: DiscoverRoute[];
}

function OverviewItem({ icon: Icon, label, value }: { icon: LucideIcon; label: string; value: string }) {
  return (
    <div className="flex items-center gap-3 min-w-0 rounded-lg border bg-card px-3 py-2.5">
      <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground">
        <Icon className="h-4 w-4" />
      </div>
      <div className="min-w-0">
        <p className="text-xs text-muted-foreground">{label}</p>
        <p className="truncate text-sm font-medium" title={value}>{value}</p>
      </div>
    </div>
  );
}

export function BindnetOverviewTab({ node, metrics, routes = [] }: BindnetOverviewTabProps) {
  const channel = activeChannel(node, routes);
  const domains = node.domains?.length ? node.domains.join(", ") : "sem domínio anunciado";
  const fingerprint = node.fingerprint || "ainda não informado";
  // Gateway Pangolin anunciado pelo dono com as rotas dele.
  const gateway = routes.find(
    (route) => route.ownerGateway && (node.fingerprint ? route.ownerFingerprint === node.fingerprint : route.owner === node.name),
  )?.ownerGateway;
  const endpoint =
    node.kind === "direct"
      ? allAddresses(node).join(", ")
      : node.port
        ? `${node.host ?? node.address}:${node.port}`
        : node.host || node.address;

  return (
    <div className="space-y-4">
      <div className="grid grid-cols-3 gap-2 sm:gap-3">
        {metrics.map(({ label, value, icon: Icon }) => (
          <div key={label} className="rounded-lg border bg-card px-3 py-3 sm:px-4">
            <Icon className="mb-2 h-4 w-4 text-muted-foreground" />
            <div className="text-xl font-semibold leading-none">{value}</div>
            <div className="mt-1 text-xs text-muted-foreground">{label}</div>
          </div>
        ))}
      </div>

      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
        <OverviewItem icon={Tag} label="Tipo" value={nodeLabel(node.kind)} />
        <OverviewItem icon={Radar} label="Origem" value={node.source} />
        <OverviewItem icon={Clock} label="Última leitura" value={formatSeen(node.lastSeenAt)} />
        <OverviewItem icon={Network} label={node.kind === "direct" ? "Canais (IP / porta)" : "IP / porta"} value={endpoint} />
        {node.kind === "direct" && (
          <OverviewItem icon={Cable} label="Canal em uso" value={channel ?? "nenhum canal a responder"} />
        )}
        <OverviewItem icon={Fingerprint} label="Fingerprint" value={fingerprint} />
        <OverviewItem icon={Globe2} label="Domínios" value={domains} />
        {node.kind !== "local" && (
          <OverviewItem icon={DoorOpen} label="Gateway Pangolin" value={gateway ?? "não anunciado"} />
        )}
      </div>
      {node.kind === "local" && <MeshGatewayCard />}
    </div>
  );
}

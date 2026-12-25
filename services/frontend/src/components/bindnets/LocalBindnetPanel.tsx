import { Link } from "react-router-dom";
import { ChevronRight, ServerCog } from "lucide-react";
import { LocationToggle } from "@/components/bindnets/LocationToggle";
import { MeshModeControl } from "@/components/bindnets/MeshModeControl";
import { nodePath, serviceRowsForNode, type BindnetNode, type MeshData } from "@/lib/mesh";

// Este servidor: quem é e como participa na malha.
export function LocalBindnetPanel({ node, data }: { node?: BindnetNode; data?: MeshData }) {
  if (!node || !data) return <div className="h-52 animate-pulse rounded-lg border bg-muted/30" />;
  const services = serviceRowsForNode(node, data).length;
  return (
    <section className="overflow-hidden rounded-lg border bg-card">
      <Link to={nodePath(node.id)} className="group flex items-center gap-4 p-5 transition-colors hover:bg-muted/40">
        <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
          <ServerCog className="h-5 w-5" />
        </div>
        <div className="min-w-0 flex-1">
          <p className="text-xs font-medium text-muted-foreground">Este servidor</p>
          <p className="truncate text-lg font-semibold leading-tight">{node.name}</p>
        </div>
        <dl className="hidden items-center gap-8 pr-2 text-sm sm:flex">
          <div>
            <dt className="text-xs text-muted-foreground">Serviços</dt>
            <dd className="font-medium tabular-nums">{services}</dd>
          </div>
          <div>
            <dt className="text-xs text-muted-foreground">Identidade</dt>
            <dd className="font-mono text-[0.8rem]">{node.fingerprint?.slice(0, 12) ?? "—"}</dd>
          </div>
        </dl>
        <ChevronRight className="h-4 w-4 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5" />
      </Link>
      <div className="grid divide-y border-t lg:grid-cols-[1.35fr_1fr] lg:divide-x lg:divide-y-0">
        <MeshModeControl />
        <LocationToggle />
      </div>
    </section>
  );
}

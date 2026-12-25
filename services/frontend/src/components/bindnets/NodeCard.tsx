import type { ReactNode } from "react";
import type { LucideIcon } from "lucide-react";
import { Link } from "react-router-dom";
import { Unplug } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { PairingStatusBadge } from "@/components/bindnets/PairingStatusBadge";
import { nodeLabel, nodePath, nodeTone, type BindnetNode } from "@/lib/mesh";
import { isOpenPairing } from "@/lib/pairing";
import { formatAgo } from "@/lib/relativeTime";
import { cn } from "@/lib/utils";

interface NodeCardProps {
  node: BindnetNode;
  icon: LucideIcon;
  subtitle: string;
  children: ReactNode;
  onUnlink: (node: BindnetNode) => void;
}

// Moldura comum dos nós da malha: o cartão inteiro abre os detalhes.
export function NodeCard({ node, icon: Icon, subtitle, children, onUnlink }: NodeCardProps) {
  const seen = formatAgo(node.lastSeenAt);
  return (
    <article className="relative flex min-w-0 flex-col rounded-lg border bg-card transition-colors hover:border-foreground/25">
      <div className="flex items-center gap-3 p-4 pb-3">
        <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground">
          <Icon className="h-5 w-5" />
        </div>
        <div className="min-w-0 flex-1">
          <Link to={nodePath(node.id)} title={node.name} className="block truncate font-semibold after:absolute after:inset-0 after:rounded-lg">
            {node.name}
          </Link>
          <p className="truncate text-xs text-muted-foreground">{subtitle}</p>
        </div>
        {node.pairing && isOpenPairing(node.pairing) && (
          <Button
            variant="ghost"
            size="icon"
            className="relative z-10 h-8 w-8 shrink-0 text-muted-foreground hover:text-destructive"
            onClick={() => onUnlink(node)}
            aria-label={`Terminar emparelhamento com ${node.name}`}
            title="Terminar emparelhamento"
          >
            <Unplug className="h-4 w-4" />
          </Button>
        )}
      </div>
      <div className="flex-1 px-4 pb-4 text-sm">{children}</div>
      <div className="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 border-t px-4 py-2.5">
        {node.pairing ? (
          <PairingStatusBadge pairing={node.pairing} />
        ) : (
          <Badge variant="outline" className={cn("border", nodeTone(node.kind))}>
            {nodeLabel(node.kind)}
          </Badge>
        )}
        <span className="shrink-0 text-xs text-muted-foreground">{seen || "sem contacto"}</span>
      </div>
    </article>
  );
}

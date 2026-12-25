import { Trash2 } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { EmptyState } from "@/components/bindnets/EmptyState";
import type { DiscoverRoute } from "@/lib/mesh";

interface BindnetRoutesTabProps {
  routes: DiscoverRoute[];
  forgetPending: boolean;
  onForget: (domain: string) => void;
}

export function BindnetRoutesTab({ routes, forgetPending, onForget }: BindnetRoutesTabProps) {
  if (routes.length === 0) {
    return <EmptyState label="Nenhuma rota remota passando por este contexto." />;
  }

  return (
    <div className="grid grid-cols-1 gap-2 md:grid-cols-2">
      {routes.slice(0, 10).map((route) => (
        <div key={`${route.domain}:${route.owner}`} className="min-w-0 rounded-lg border bg-card px-3 py-3">
          <div className="flex items-center justify-between gap-3">
            <p className="min-w-0 truncate font-medium" title={route.domain}>{route.domain}</p>
            <div className="flex shrink-0 items-center gap-1">
              <Badge variant={route.state === "ok" ? "success" : "secondary"}>{route.state}</Badge>
              <Button
                variant="ghost"
                size="icon"
                className="h-9 w-9 text-muted-foreground"
                disabled={forgetPending}
                onClick={() => onForget(route.domain)}
                aria-label={`Remover rota ${route.domain}`}
              >
                <Trash2 className="h-4 w-4" />
              </Button>
            </div>
          </div>
          <div className="mt-2 flex items-center justify-between gap-3 text-xs text-muted-foreground">
            <span className="truncate">dono: {route.owner}</span>
            <span className="shrink-0">{route.distance} salto{route.distance === 1 ? "" : "s"}</span>
          </div>
          <div className="mt-2 grid gap-1 text-xs text-muted-foreground">
            <span className="truncate">next hop: {route.nextHop || "sem next hop"}</span>
            <span className="truncate">source: {route.source}</span>
            <span className="truncate">fingerprint: {route.ownerFingerprint || "não informado"}</span>
          </div>
        </div>
      ))}
    </div>
  );
}

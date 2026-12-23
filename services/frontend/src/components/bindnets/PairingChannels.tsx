import { CheckCircle2, CircleOff, Loader2 } from "lucide-react";
import { cn } from "@/lib/utils";
import { useChannelStatus, type Pairing } from "@/lib/pairing";

// Canais do emparelhamento com o funcional em destaque: cada canal é testado
// (o outro Bindnet tem de responder com a chave do emparelhamento) e os que
// funcionam sobem para o topo.
export function PairingChannels({ pairing }: { pairing: Pairing }) {
  const probe = useChannelStatus(pairing);
  const known = [...pairing.channels, ...pairing.manualChannels, pairing.peerGateway].filter((item): item is string => !!item);

  if (pairing.status !== "active") {
    return <span className="break-words text-sm">{known.join(", ") || "nenhum conhecido"}</span>;
  }
  if (probe.isLoading) {
    return (
      <span className="flex items-center gap-2 text-sm text-muted-foreground">
        <Loader2 className="h-3.5 w-3.5 animate-spin" />A testar os canais...
      </span>
    );
  }
  if (!probe.data) return <span className="break-words text-sm">{known.join(", ") || "nenhum conhecido"}</span>;

  const sorted = [...probe.data].sort((a, b) => Number(b.working) - Number(a.working) || a.latencyMs - b.latencyMs);
  const working = sorted.filter((item) => item.working).length;
  return (
    <div className="space-y-2">
      <p className={cn("text-xs", working > 0 ? "text-emerald-500" : "text-destructive")}>
        {working > 0 ? `${working} de ${sorted.length} canais funcionais` : "Nenhum canal responde neste momento"}
      </p>
      <ul className="space-y-1">
        {sorted.map((item) => (
          <li
            key={item.channel}
            className={cn(
              "flex flex-wrap items-center gap-x-2 rounded-md border px-2 py-1.5 text-sm",
              item.working ? "border-emerald-500/40 bg-emerald-500/10" : "text-muted-foreground",
            )}
          >
            {item.working ? <CheckCircle2 className="h-4 w-4 shrink-0 text-emerald-500" /> : <CircleOff className="h-4 w-4 shrink-0" />}
            <span className="break-all font-mono text-xs">{item.channel}</span>
            <span className="text-xs">
              {item.working ? `funcional · ${item.latencyMs} ms` : `sem resposta${item.error ? ` (${item.error})` : ""}`}
              {item.gateway ? " · gateway" : ""}
              {item.manual ? " · manual" : ""}
            </span>
          </li>
        ))}
      </ul>
    </div>
  );
}

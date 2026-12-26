import { Bluetooth, Network, Usb, type LucideIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import type { AgentLink } from "@/lib/remoteControl";

const icons: Record<NonNullable<AgentLink["kind"]>, LucideIcon> = { network: Network, bluetooth: Bluetooth, usb: Usb };

function latencyText(latency?: number) {
  if (latency === undefined) return "—";
  return latency < 1 ? "<1 ms" : `${Math.round(latency)} ms`;
}

// Ligações abertas com um nó: tempo de resposta e para que serve cada uma.
export function ControlLinks({ links }: { links?: AgentLink[] | null }) {
  if (!links?.length) return null;
  return (
    <ul aria-label="Ligações" className="space-y-1 rounded-md bg-muted/40 px-3 py-2 text-xs">
      {links.map((link, index) => {
        const Icon = icons[link.kind ?? "network"] ?? Network;
        return (
          <li key={`${link.name}-${index}`} className="flex min-h-6 items-center gap-2">
            <Icon className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
            <span className="min-w-0 flex-1 truncate" title={link.name}>{link.name || "Ligação"}</span>
            {link.use === "control" && <Badge>controle</Badge>}
            {link.use === "files" && <Badge variant="secondary">ficheiros</Badge>}
            <span className="w-12 shrink-0 text-right tabular-nums text-muted-foreground">{latencyText(link.latencyMs)}</span>
          </li>
        );
      })}
    </ul>
  );
}

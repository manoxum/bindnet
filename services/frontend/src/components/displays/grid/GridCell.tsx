import type { DragEvent } from "react";
import { Monitor, MonitorUp, Plus, Smartphone } from "lucide-react";
import { DisplayShape } from "@/components/displays/DisplayShape";
import { cellKey, cellName, slotName, type Cell, type Slot } from "@/lib/displayGrid";
import { liveStatus, type ControlTone } from "@/lib/controlText";
import type { AgentStatus } from "@/lib/remoteControl";
import { cn } from "@/lib/utils";

const tones: Record<ControlTone, string> = {
  off: "border-muted-foreground/30",
  waiting: "border-muted-foreground/50",
  on: "border-success bg-success/10",
  active: "border-primary bg-primary/15",
  problem: "border-warning bg-warning/10",
};

export function slotStatus({ kind, node }: Slot, agent: AgentStatus | null): { text: string; tone: ControlTone } {
  if (!node) return { text: "deste computador", tone: "on" };
  if (node.state !== "active") return { text: "à espera de aceitação", tone: "waiting" };
  if (kind === "control") return liveStatus(node, agent);
  return agent ? { text: "pronto a projetar", tone: "on" } : { text: "programa fechado", tone: "waiting" };
}

interface GridCellProps {
  cell: Cell;
  slot?: Slot;
  agent: AgentStatus | null;
  onOpen: () => void;
  onDrop: (fromKey: string) => void;
}

export const dragType = "text/x-bindnet-cell";

// Uma célula à volta deste computador: livre (mais) ou com um nó.
export function GridCell({ cell, slot, agent, onOpen, onDrop }: GridCellProps) {
  const status = slot && slotStatus(slot, agent);
  const Icon = slot?.kind === "display" ? MonitorUp : slot?.node?.mobile ? Smartphone : Monitor;
  const live = slot?.monitor ?? (slot?.node && agent?.nodes?.[slot.node.id]);
  return (
    <button
      type="button"
      draggable={!!slot}
      onClick={onOpen}
      onDragStart={(event: DragEvent) => event.dataTransfer.setData(dragType, cellKey(cell))}
      onDragOver={(event) => event.dataTransfer.types.includes(dragType) && event.preventDefault()}
      onDrop={(event) => {
        event.preventDefault();
        onDrop(event.dataTransfer.getData(dragType));
      }}
      aria-label={slot ? `${slotName(slot)}, ${cellName(cell)}, ${status!.text}` : `Célula livre, ${cellName(cell)}`}
      className={cn(
        "group flex h-32 min-w-0 flex-col items-center justify-center gap-0.5 rounded-xl border p-2 text-center transition-colors [--tile:2.5rem] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
        status ? cn("border-2 shadow-sm hover:brightness-110", tones[status.tone]) : "border-dashed border-border hover:border-primary/60 hover:bg-primary/5",
      )}
    >
      {slot ? (
        <>
          <DisplayShape width={live?.width} height={live?.height} mobile={slot.node?.mobile} className="border-foreground/40 bg-background">
            <Icon aria-hidden className="h-3.5 w-3.5 text-foreground/70" />
          </DisplayShape>
          <span className="w-full truncate text-sm font-medium">{slotName(slot)}</span>
          <span className="w-full truncate text-[0.6875rem] leading-tight text-muted-foreground">
            {slot.kind === "home" ? "Monitor" : slot.kind === "control" ? "Controle remoto" : "Ecrã virtual"}
          </span>
          <span className="w-full truncate text-[0.6875rem] leading-tight text-muted-foreground">{status!.text}</span>
        </>
      ) : (
        <Plus aria-hidden className="h-5 w-5 text-muted-foreground/50 group-hover:text-primary" />
      )}
    </button>
  );
}

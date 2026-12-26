import type { KeyboardEvent, PointerEvent } from "react";
import { Monitor, Smartphone } from "lucide-react";
import { DisplayShape } from "@/components/displays/DisplayShape";
import { edgeLabels, liveStatus, type ControlTone } from "@/lib/controlText";
import type { AgentStatus, ControlNode } from "@/lib/remoteControl";
import { cn } from "@/lib/utils";

const shapeTone: Record<ControlTone, string> = {
  off: "border-dashed border-muted-foreground/40 bg-muted/40",
  waiting: "border-muted-foreground/50 bg-muted",
  on: "border-success bg-success/10",
  active: "border-primary bg-primary/25",
  problem: "border-warning bg-warning/10",
};

interface DisplayTileProps {
  node: ControlNode;
  agent: AgentStatus | null;
  compact?: boolean;
  /** Lugar onde vai cair enquanto se arrasta. */
  placeholder?: boolean;
  onPress?: (event: PointerEvent) => void;
  onKeyDown?: (event: KeyboardEvent) => void;
}

// O ecrã de um nó: arrasta-se, ou move-se com as setas quando tem o foco.
export function DisplayTile({ node, agent, compact, placeholder, onPress, onKeyDown }: DisplayTileProps) {
  const { text, tone } = liveStatus(node, agent);
  const live = agent?.nodes?.[node.id];
  const Icon = node.mobile ? Smartphone : Monitor;
  return (
    <button
      type="button"
      data-tile={node.id}
      aria-label={`${node.name}, ${edgeLabels[node.side].toLowerCase()}, ${text}`}
      aria-describedby="display-keys"
      title={`${node.name}: ${text}`}
      onPointerDown={onPress}
      onKeyDown={onKeyDown}
      className={cn(
        "flex w-full max-w-32 cursor-grab touch-none flex-col items-center rounded-md p-1 leading-tight transition-colors hover:bg-muted/60 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
        placeholder && "opacity-35",
      )}
    >
      <DisplayShape width={live?.width} height={live?.height} mobile={node.mobile} className={shapeTone[tone]}>
        <Icon aria-hidden className="h-3.5 w-3.5 shrink-0 text-foreground/70" />
      </DisplayShape>
      <span className={cn("mt-1 w-full truncate text-center text-xs font-medium", !node.enabled && "text-muted-foreground")}>{node.name}</span>
      {/* o estado também em texto: a cor sozinha não chega */}
      {!compact && <span className="w-full truncate text-center text-[0.6875rem] text-muted-foreground">{text}</span>}
    </button>
  );
}

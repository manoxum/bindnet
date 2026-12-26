import type { KeyboardEvent, PointerEvent } from "react";
import { DisplayTile } from "@/components/displays/DisplayTile";
import { edgeLabels } from "@/lib/controlText";
import type { AgentStatus, ControlNode, Edge } from "@/lib/remoteControl";
import { cn } from "@/lib/utils";

interface ArrangementZoneProps {
  edge: Edge;
  nodes: ControlNode[];
  agent: AgentStatus | null;
  draggedId?: string;
  dragging: boolean;
  /** É aqui que o ecrã arrastado vai cair. */
  target: boolean;
  /** A bandeja «Sem borda» só cresce quando tem ou pode receber ecrãs. */
  roomy?: boolean;
  onPress: (id: string, event: PointerEvent) => void;
  onKeyDown: (node: ControlNode, event: KeyboardEvent) => void;
}

// Tamanhos fixos nas bordas: o quadro não mexe debaixo do ponteiro.
const zoneClass: Record<Edge, string> = {
  left: "col-start-1 row-start-2 flex-col",
  right: "col-start-3 row-start-2 flex-col",
  top: "col-start-2 row-start-1 h-24 sm:h-[6.75rem]",
  bottom: "col-start-2 row-start-3 h-24 sm:h-[6.75rem]",
  "": "flex-1 flex-wrap items-center gap-2",
};

// Cada ecrã encosta ao lado que toca neste computador.
const slotClass: Record<Edge, string> = {
  left: "w-full flex-1 justify-end",
  right: "w-full flex-1 justify-start",
  top: "flex-1 items-end justify-center",
  bottom: "flex-1 items-start justify-center",
  "": "w-28",
};

// Uma borda deste computador (ou a bandeja sem borda) com os ecrãs que lá estão.
export function ArrangementZone({ edge, nodes, agent, draggedId, dragging, target, roomy, onPress, onKeyDown }: ArrangementZoneProps) {
  // Dois ou mais empilhados num lado: ecrãs menores, com o estado só no rótulo.
  const compact = (edge === "left" || edge === "right") && nodes.length > 1;

  return (
    <div
      data-edge={edge}
      role="group"
      aria-label={edgeLabels[edge]}
      className={cn(
        "flex min-w-0 rounded-lg border border-dashed transition-colors",
        zoneClass[edge],
        edge === "" && (roomy ? "min-h-24" : "min-h-10"),
        nodes.length === 0 || dragging ? "border-muted-foreground/30" : "border-transparent",
        target && "border-solid border-primary bg-primary/10",
      )}
    >
      {nodes.map((node) => (
        <div key={node.id} className={cn("flex min-w-0 items-center", slotClass[edge], compact && "[--tile:2.4rem]")}>
          <DisplayTile
            node={node}
            agent={agent}
            compact={compact}
            placeholder={draggedId === node.id}
            onPress={(event) => onPress(node.id, event)}
            onKeyDown={(event) => onKeyDown(node, event)}
          />
        </div>
      ))}
      {nodes.length === 0 && (
        <span className={cn("m-auto px-1 text-center text-xs", target ? "font-medium text-foreground" : "text-muted-foreground")}>
          {edge ? edgeLabels[edge] : "Arraste para aqui para tirar da borda"}
        </span>
      )}
    </div>
  );
}

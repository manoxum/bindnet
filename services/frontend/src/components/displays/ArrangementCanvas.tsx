import { useEffect, useRef, useState, type KeyboardEvent } from "react";
import { ArrangementZone } from "@/components/displays/ArrangementZone";
import { DisplayTile } from "@/components/displays/DisplayTile";
import { ThisComputer } from "@/components/displays/ThisComputer";
import { useTileDrag } from "@/components/displays/useTileDrag";
import { edgeLabels } from "@/lib/controlText";
import { keyboardSpot, nodesOn, placeNode, type Spot } from "@/lib/displayLayout";
import type { AgentStatus, ControlNode, Edge } from "@/lib/remoteControl";
import { cn } from "@/lib/utils";

interface ArrangementCanvasProps {
  nodes: ControlNode[];
  agent: AgentStatus | null;
  onPlace: (id: string, spot: Spot) => void;
}

// Este computador ao centro e os nós que controla à volta: passar o cursor por
// uma borda leva-o ao ecrã que lá está.
export function ArrangementCanvas({ nodes, agent, onPlace }: ArrangementCanvasProps) {
  const { root, drag, press, handlers } = useTileDrag(nodes, onPlace);
  const [spoken, setSpoken] = useState("");
  const refocus = useRef<string | null>(null);
  const shown = drag ? placeNode(nodes, drag.id, drag) : nodes;
  const dragged = drag && nodes.find((node) => node.id === drag.id);
  // Conta só o que está gravado, não a pré-visualização: assim o quadro não muda
  // de tamanho debaixo do ponteiro (dois ecrãs compactos já cabem na altura base).
  const rows = Math.max(nodesOn(nodes, "left").length, nodesOn(nodes, "right").length);

  // Ao mudar de borda o ecrã é outro elemento: devolve-lhe o foco do teclado.
  useEffect(() => {
    if (!refocus.current) return;
    root.current?.querySelector<HTMLElement>(`[data-tile="${CSS.escape(refocus.current)}"]`)?.focus();
    refocus.current = null;
  }, [nodes, root]);

  const onKeyDown = (node: ControlNode, event: KeyboardEvent) => {
    const spot = keyboardSpot(nodes, node, event.key);
    if (!spot) return;
    event.preventDefault();
    refocus.current = node.id;
    onPlace(node.id, spot);
    setSpoken(`${node.name}: ${edgeLabels[spot.edge].toLowerCase()}${spot.edge ? `, posição ${spot.index + 1}` : ""}`);
  };

  const zone = (edge: Edge) => (
    <ArrangementZone
      edge={edge}
      nodes={nodesOn(shown, edge)}
      agent={agent}
      draggedId={drag?.id}
      dragging={!!drag}
      target={drag?.edge === edge}
      roomy={!!drag || nodesOn(nodes, "").length > 0}
      onPress={press}
      onKeyDown={onKeyDown}
    />
  );

  return (
    <div
      ref={root}
      {...handlers}
      className={cn(
        "relative select-none rounded-lg border bg-card [--tile:2.6rem] sm:[--tile:3.5rem]",
        drag && "cursor-grabbing [&_*]:cursor-grabbing",
      )}
    >
      <div className="grid grid-cols-[4.75rem_minmax(0,17rem)_4.75rem] justify-center gap-1.5 p-3 sm:grid-cols-[7.5rem_minmax(0,17rem)_7.5rem] sm:gap-2 sm:p-4">
        {zone("top")}
        {zone("left")}
        <div className="col-start-2 row-start-2 flex min-w-0 items-center justify-center" style={{ minHeight: `${Math.max(9.5, rows * 4.75)}rem` }}>
          <ThisComputer nodes={shown} agent={agent} />
        </div>
        {zone("right")}
        {zone("bottom")}
      </div>
      <div className="flex flex-col gap-2 border-t bg-muted/20 p-3 sm:flex-row sm:items-center">
        <p className="shrink-0 text-xs font-medium text-muted-foreground">Sem borda</p>
        {zone("")}
      </div>
      <p id="display-keys" className="border-t px-3 py-2 text-xs text-muted-foreground">
        Arraste um ecrã ou, com ele selecionado, use as setas para mudar de borda ou de ordem e Delete para o tirar da borda.
      </p>
      <p aria-live="polite" className="sr-only">
        {spoken}
      </p>
      {drag && dragged && (
        <div aria-hidden className="pointer-events-none absolute z-30 w-28 -translate-x-1/2 -translate-y-1/2 rounded-md bg-card/90 shadow-elevated" style={{ left: drag.x, top: drag.y }}>
          <DisplayTile node={dragged} agent={agent} />
        </div>
      )}
    </div>
  );
}

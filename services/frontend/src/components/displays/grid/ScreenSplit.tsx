import { Columns2, Rows2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { useGridActions } from "@/components/displays/grid/useGridActions";
import type { Slot } from "@/lib/displayGrid";
import { layoutAt } from "@/lib/displays/moves";
import { monitorCells } from "@/lib/displays/screens";
import { layoutOf, type AgentStatus } from "@/lib/remoteControl";

interface ScreenSplitProps {
  slot: Slot;
  agent: AgentStatus | null;
  actions: ReturnType<typeof useGridActions>;
  onDone: () => void;
}

// Um nó com vários monitores pode pôr cada um na sua célula, ou juntá-los de novo.
export function ScreenSplit({ slot, agent, actions, onDone }: ScreenSplitProps) {
  const node = slot.node!;
  const monitors = agent?.nodes?.[node.id]?.screens ?? [];
  if (slot.kind !== "control" || (!slot.monitor && monitors.length < 2)) return null;
  const toggle = () => {
    // Juntos ficam na célula deste ladrilho; separados partem dela.
    const layout = slot.monitor
      ? layoutAt(node, slot, node.enabled)
      : { ...layoutOf(node), screens: monitorCells(monitors, {}, { x: slot.x, y: slot.y }) };
    actions.apply({ control: [{ id: node.id, layout }], display: [], home: null });
    onDone();
  };
  return (
    <Button variant="outline" onClick={toggle}>
      {slot.monitor ? <Rows2 className="h-4 w-4" /> : <Columns2 className="h-4 w-4" />}
      {slot.monitor ? "Juntar os ecrãs deste nó" : `Posicionar cada um dos ${monitors.length} ecrãs`}
    </Button>
  );
}

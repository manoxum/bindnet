import { useEffect, useRef } from "react";
import { Monitor } from "lucide-react";
import { GridCell } from "@/components/displays/grid/GridCell";
import { bounds, cellKey, type Cell, type Slot } from "@/lib/displayGrid";
import type { AgentStatus } from "@/lib/remoteControl";

interface DisplayGridProps {
  slots: Slot[];
  agent: AgentStatus | null;
  onOpen: (cell: Cell) => void;
  onMove: (from: Slot, to: Cell) => void;
}

// Este computador ao centro; o cursor anda de célula em célula a partir dele.
export function DisplayGrid({ slots, agent, onOpen, onMove }: DisplayGridProps) {
  const { columns, rows } = bounds(slots);
  const scroller = useRef<HTMLDivElement>(null);
  // Num ecrã estreito a grelha abre centrada neste computador.
  useEffect(() => {
    scroller.current?.querySelector("[data-home]")?.scrollIntoView({ block: "nearest", inline: "center" });
  }, [columns.length]);

  return (
    <div className="rounded-xl border bg-card">
      <div ref={scroller} className="overflow-x-auto p-3 sm:p-4">
        <div className="grid justify-center gap-2" style={{ gridTemplateColumns: `repeat(${columns.length}, minmax(6.5rem, 11rem))` }}>
          {rows.flatMap((y) =>
            columns.map((x) => {
              const cell = { x, y };
              if (x === 0 && y === 0) {
                return (
                  <div key="home" data-home className="flex h-32 min-w-0 flex-col items-center justify-center gap-1 rounded-xl border-2 border-primary bg-primary/10 p-2 text-center">
                    <Monitor aria-hidden className="h-6 w-6 text-primary" />
                    <span className="w-full truncate text-sm font-semibold">{agent?.host || "Este computador"}</span>
                    <span className="text-[0.6875rem] text-muted-foreground">Este nó</span>
                  </div>
                );
              }
              return (
                <GridCell
                  key={cellKey(cell)}
                  cell={cell}
                  slot={slots.find((slot) => cellKey(slot) === cellKey(cell))}
                  agent={agent}
                  onOpen={() => onOpen(cell)}
                  onDrop={(key) => {
                    const from = slots.find((slot) => cellKey(slot) === key);
                    if (from) onMove(from, cell);
                  }}
                />
              );
            }),
          )}
        </div>
      </div>
      <p className="border-t px-4 py-2.5 text-xs text-muted-foreground">
        Clique numa célula para escolher o nó; arraste para o mudar de sítio. O cursor passa na horizontal, na vertical e, pelos cantos, em diagonal; os nós desligados são saltados.
      </p>
    </div>
  );
}

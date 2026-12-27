// O que há a gravar quando um ladrilho muda de célula ou sai da grelha.
import { cellKey, type Cell, type Home, type Slot } from "@/lib/displayGrid";
import { monitorCells } from "@/lib/displays/screens";
import type { ControlNode, LayoutChange, ScreenCells, SessionKind } from "@/lib/displays/types";
import { layoutOf } from "@/lib/remoteControl";

export interface Changes {
  control: LayoutChange[];
  display: LayoutChange[];
  /** null = os monitores daqui não mudam. */
  home: ScreenCells | null;
}

const sideOf = ({ x, y }: Cell) => (Math.abs(x) >= Math.abs(y) ? (x < 0 ? "left" : "right") : y < 0 ? "top" : "bottom");

/** O nó inteiro nessa célula. */
export function layoutAt(node: ControlNode, cell: Cell, enabled: boolean) {
  const distance = Math.max(Math.abs(cell.x), Math.abs(cell.y)) - 1;
  return { ...layoutOf(node), ...cell, side: sideOf(cell), position: Math.max(distance, 0), enabled, screens: {} } as const;
}

export const layoutAway = (node: ControlNode) => ({ ...layoutOf(node), x: 0, y: 0, side: "" as const, position: 0, enabled: false, screens: {} });

/** Junta as mudanças de vários ladrilhos numa gravação por nó. */
export function changesFor(moves: Array<[Slot, Cell]>, home: Home): Changes {
  const changes: Changes = { control: [], display: [], home: null };
  for (const [slot, cell] of moves) {
    const { kind, node, monitor } = slot;
    if (kind === "home") {
      changes.home ??= { ...monitorCells(home.monitors, home.cells) };
      changes.home[monitor!.name] = { x: cell.x, y: cell.y };
      continue;
    }
    const list = changes[kind as SessionKind];
    let change = list.find((item) => item.id === node!.id);
    if (!change) list.push((change = { id: node!.id, layout: monitor ? { ...layoutOf(node!) } : layoutAt(node!, cell, node!.enabled) }));
    if (monitor) change.layout.screens = { ...change.layout.screens, [monitor.name]: { x: cell.x, y: cell.y } };
  }
  return changes;
}

/** Arrastar: se o destino estiver ocupado, os dois trocam. */
export function swap(slots: Slot[], from: Slot, to: Cell, home: Home): Changes {
  const other = slots.find((slot) => cellKey(slot) === cellKey(to));
  const moves: Array<[Slot, Cell]> = [[from, to]];
  if (other) moves.push([other, { x: from.x, y: from.y }]);
  return changesFor(moves, home);
}

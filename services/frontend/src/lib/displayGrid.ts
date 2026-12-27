// A grelha de ecrãs: cada ladrilho é um nó, um monitor de um nó ou um monitor
// daqui, numa célula à volta do monitor principal deste computador (0, 0).
import { isHome, monitorCells } from "@/lib/displays/screens";
import type { Cell, Monitor, ScreenCells } from "@/lib/displays/types";
import type { ControlNode, SessionKind } from "@/lib/remoteControl";

export type { Cell } from "@/lib/displays/types";

export interface Slot extends Cell {
  /** "home" = um monitor deste computador, além do principal. */
  kind: SessionKind | "home";
  node?: ControlNode;
  monitor?: Monitor;
}

export type Sessions = Record<SessionKind, ControlNode[]>;

export interface Home {
  monitors: Monitor[];
  cells: ScreenCells;
}

export const cellKey = ({ x, y }: Cell) => `${x}:${y}`;

export const slotName = ({ node, monitor }: Slot) => [node?.name, monitor?.name].filter(Boolean).join(" · ");

/** Há (ou está pedida) uma sessão em que este computador é o principal. */
export const holds = (node?: ControlNode) => !!node && ["active", "pending_out", "planned"].includes(node.state) && node.mode !== "receive";

const separate = (node?: ControlNode) => Object.keys(node?.screens ?? {}).length > 0;
const placed = (node?: ControlNode) => holds(node) && (node!.x !== 0 || node!.y !== 0 || separate(node));

function nodeSlots(own: ControlNode | undefined, shown: ControlNode | undefined, monitors: Monitor[]): Slot[] {
  if (placed(own) && (own!.enabled || !placed(shown))) {
    const split = monitors.filter((monitor) => own!.screens?.[monitor.name]);
    if (split.length > 0) return split.map((monitor) => ({ ...own!.screens![monitor.name], kind: "control", node: own, monitor }));
    return [{ x: own!.x, y: own!.y, kind: "control", node: own }];
  }
  return placed(shown) ? [{ x: shown!.x, y: shown!.y, kind: "display", node: shown }] : [];
}

export function slotsOf({ control, display }: Sessions, home: Home, seen: (id: string) => Monitor[]): Slot[] {
  const slots: Slot[] = [];
  const taken = new Set<string>([cellKey({ x: 0, y: 0 })]);
  const add = (slot: Slot) => {
    let { x, y } = slot;
    // Dois gravados na mesma célula: o segundo segue para fora.
    while (taken.has(cellKey({ x, y }))) {
      if (Math.abs(x) >= Math.abs(y) && x !== 0) x += Math.sign(x);
      else y += Math.sign(y) || 1;
    }
    taken.add(cellKey({ x, y }));
    slots.push({ ...slot, x, y });
  };
  const cells = monitorCells(home.monitors, home.cells);
  home.monitors.filter((monitor) => !isHome(home.monitors, monitor)).forEach((monitor) => add({ ...cells[monitor.name], kind: "home", monitor }));
  for (const id of [...new Set([...control, ...display].map((node) => node.id))].sort()) {
    nodeSlots(control.find((node) => node.id === id), display.find((node) => node.id === id), seen(id)).forEach(add);
  }
  return slots;
}

/** Sempre uma volta de células livres para lá do que está ocupado. */
export function bounds(slots: Slot[]) {
  const around = (values: number[]) => {
    const from = Math.min(0, ...values) - 1;
    const to = Math.max(0, ...values) + 1;
    return Array.from({ length: to - from + 1 }, (_, index) => from + index);
  };
  return { columns: around(slots.map((slot) => slot.x)), rows: around(slots.map((slot) => slot.y)) };
}

export function cellName({ x, y }: Cell) {
  const part = (value: number, before: string, after: string) => (value ? `${Math.abs(value)} ${value < 0 ? before : after}` : "");
  return [part(x, "à esquerda", "à direita"), part(y, "acima", "abaixo")].filter(Boolean).join(", ");
}

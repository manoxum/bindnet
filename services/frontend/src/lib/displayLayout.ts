// Disposição dos ecrãs à volta deste computador: contas puras, sem React.
import { layoutOf, type ControlNode, type Edge, type LayoutChange } from "@/lib/remoteControl";

export const edges: Edge[] = ["left", "right", "top", "bottom", ""];
const maxPosition = 100; // limite do backend

export interface Spot {
  edge: Edge;
  index: number;
}

export const isVertical = (edge: Edge) => edge === "left" || edge === "right";

/** Nós de uma borda, pela ordem em que a dividem. */
export function nodesOn(nodes: ControlNode[], edge: Edge) {
  return nodes
    .filter((node) => node.side === edge)
    .sort((a, b) => a.position - b.position || a.name.localeCompare(b.name) || a.id.localeCompare(b.id));
}

/** Todos os nós com id no sítio novo e as posições renumeradas. */
export function placeNode(nodes: ControlNode[], id: string, spot: Spot): ControlNode[] {
  const moved = nodes.find((node) => node.id === id);
  if (!moved) return nodes;
  const others = nodes.filter((node) => node.id !== id);
  return edges.flatMap((edge) => {
    const list = nodesOn(others, edge);
    if (edge === spot.edge) list.splice(spot.index, 0, { ...moved, side: edge });
    return list.map((node, index) => ({ ...node, position: edge ? Math.min(index, maxPosition) : 0 }));
  });
}

export function layoutChanges(before: ControlNode[], after: ControlNode[]): LayoutChange[] {
  return after
    .filter((node) => before.some((old) => old.id === node.id && (old.side !== node.side || old.position !== node.position)))
    .map((node) => ({ id: node.id, layout: layoutOf(node) }));
}

const arrows: Record<string, Edge> = { ArrowLeft: "left", ArrowRight: "right", ArrowUp: "top", ArrowDown: "bottom" };

/** Para onde uma tecla leva o nó: ao longo da borda e, no fim dela, para a borda dessa seta. */
export function keyboardSpot(nodes: ControlNode[], node: ControlNode, key: string): Spot | null {
  if (key === "Delete" || key === "Backspace") return node.side ? { edge: "", index: 0 } : null;
  const edge = arrows[key];
  if (!edge || edge === node.side) return null;
  const along = node.side !== "" && isVertical(edge) !== isVertical(node.side);
  if (along) {
    const list = nodesOn(nodes, node.side);
    const next = list.findIndex((item) => item.id === node.id) + (key === "ArrowUp" || key === "ArrowLeft" ? -1 : 1);
    if (next >= 0 && next < list.length) return { edge: node.side, index: next };
  }
  return { edge, index: nodesOn(nodes, edge).length };
}

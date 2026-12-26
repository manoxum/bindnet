import { useEffect, useRef, useState, type PointerEvent } from "react";
import { isVertical, nodesOn, type Spot } from "@/lib/displayLayout";
import type { ControlNode, Edge } from "@/lib/remoteControl";

export interface TileDrag extends Spot {
  id: string;
  /** Posição do ponteiro dentro do quadro. */
  x: number;
  y: number;
}

const threshold = 6;
const clamp = (value: number, max: number) => Math.min(Math.max(value, 0), max);

// Arrastar ecrãs com rato, toque ou caneta. Quem captura o ponteiro é o quadro,
// não o ecrã arrastado: este muda de sítio na árvore a meio do gesto. O quadro
// marca as zonas com data-edge e este computador com data-center.
export function useTileDrag(nodes: ControlNode[], onDrop: (id: string, spot: Spot) => void) {
  const root = useRef<HTMLDivElement>(null);
  const pressed = useRef<{ id: string; pointer: number; x: number; y: number } | null>(null);
  const [drag, setDrag] = useState<TileDrag | null>(null);

  const cancel = () => {
    pressed.current = null;
    setDrag(null);
  };

  useEffect(() => {
    if (!drag) return;
    const onKey = (event: KeyboardEvent) => event.key === "Escape" && cancel();
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [!drag]);

  const rectOf = (selector: string) => root.current!.querySelector(selector)!.getBoundingClientRect();

  // A borda mais próxima do ponteiro e a fatia dela em que cai: os nós
  // dividem-na por igual, contando já com o que chega.
  const locate = (id: string, x: number, y: number): Spot => {
    if (y > rectOf('[data-edge=""]').top) return { edge: "", index: 0 };
    const center = rectOf("[data-center]");
    const dx = (x - center.left - center.width / 2) / center.width;
    const dy = (y - center.top - center.height / 2) / center.height;
    const edge: Edge = Math.abs(dx) >= Math.abs(dy) ? (dx < 0 ? "left" : "right") : dy < 0 ? "top" : "bottom";
    const zone = rectOf(`[data-edge="${edge}"]`);
    const along = isVertical(edge) ? (y - zone.top) / zone.height : (x - zone.left) / zone.width;
    const others = nodesOn(nodes, edge).filter((node) => node.id !== id).length;
    return { edge, index: clamp(Math.floor(along * (others + 1)), others) };
  };

  const press = (id: string, event: PointerEvent) => {
    if (!event.isPrimary || event.button !== 0) return;
    pressed.current = { id, pointer: event.pointerId, x: event.clientX, y: event.clientY };
    root.current?.setPointerCapture(event.pointerId);
  };

  const onPointerMove = (event: PointerEvent) => {
    const start = pressed.current;
    if (!start || start.pointer !== event.pointerId) return;
    if (!drag && Math.hypot(event.clientX - start.x, event.clientY - start.y) < threshold) return;
    const frame = root.current!.getBoundingClientRect();
    setDrag({
      id: start.id,
      x: clamp(event.clientX - frame.left, frame.width),
      y: clamp(event.clientY - frame.top, frame.height),
      ...locate(start.id, event.clientX, event.clientY),
    });
  };

  const onPointerUp = (event: PointerEvent) => {
    const start = pressed.current;
    if (!start || start.pointer !== event.pointerId) return;
    if (drag) onDrop(start.id, locate(start.id, event.clientX, event.clientY));
    cancel();
  };

  return { root, drag, press, handlers: { onPointerMove, onPointerUp, onPointerCancel: cancel, onLostPointerCapture: cancel } };
}

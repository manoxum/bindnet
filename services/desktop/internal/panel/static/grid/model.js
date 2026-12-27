// A grelha: que ladrilho ocupa cada célula e o que há a gravar quando se mexe.
// Mesmas regras do painel web (frontend/src/lib/displayGrid.ts).
import { act } from "../api.js";

export const key = ({ x, y }) => `${x}:${y}`;
export const slotName = ({ node, monitor }) => [node?.name, monitor?.name].filter(Boolean).join(" · ");
export const holds = (node) => !!node && ["active", "pending_out", "planned"].includes(node.state) && node.mode !== "receive";
const placed = (node) => holds(node) && (node.x !== 0 || node.y !== 0 || Object.keys(node.screens ?? {}).length > 0);
const primary = (monitors) => monitors.find((monitor) => monitor.primary) ?? monitors[0];

/** A célula de cada monitor: a gravada ou a que segue a ordem do sistema. */
export function monitorCells(monitors, saved = {}, origin = { x: 0, y: 0 }) {
  const first = primary(monitors);
  if (!first) return {};
  const cells = { [first.name]: saved[first.name] ?? origin };
  const taken = new Set(Object.values({ ...saved, ...cells }).map(key));
  const centre = (m) => [m.x + m.width / 2, m.y + m.height / 2];
  const far = (m) => Math.hypot(centre(m)[0] - centre(first)[0], centre(m)[1] - centre(first)[1]);
  for (const monitor of [...monitors].sort((a, b) => far(a) - far(b))) {
    if (cells[monitor.name]) continue;
    let cell = saved[monitor.name];
    if (!cell) {
      const dx = centre(monitor)[0] - centre(first)[0], dy = centre(monitor)[1] - centre(first)[1];
      const step = Math.abs(dx) / first.width >= Math.abs(dy) / first.height ? [Math.sign(dx) || 1, 0] : [0, Math.sign(dy)];
      cell = { ...cells[first.name] };
      do cell = { x: cell.x + step[0], y: cell.y + step[1] }; while (taken.has(key(cell)));
      taken.add(key(cell));
    }
    cells[monitor.name] = cell;
  }
  return cells;
}

function nodeSlots(own, shown, monitors) {
  if (placed(own) && (own.enabled || !placed(shown))) {
    const split = monitors.filter((monitor) => own.screens?.[monitor.name]);
    if (split.length) return split.map((monitor) => ({ ...own.screens[monitor.name], kind: "control", node: own, monitor }));
    return [{ x: own.x, y: own.y, kind: "control", node: own }];
  }
  return placed(shown) ? [{ x: shown.x, y: shown.y, kind: "display", node: shown }] : [];
}

export function slotsOf(state) {
  const { control, display } = state, agent = control.agent;
  const slots = [], taken = new Set(["0:0"]);
  const add = (slot) => {
    let { x, y } = slot;
    while (taken.has(key({ x, y }))) {
      if (Math.abs(x) >= Math.abs(y) && x !== 0) x += Math.sign(x);
      else y += Math.sign(y) || 1;
    }
    taken.add(key({ x, y }));
    slots.push({ ...slot, x, y });
  };
  const monitors = agent?.screens ?? [];
  const cells = monitorCells(monitors, control.screens);
  monitors.filter((monitor) => monitor !== primary(monitors)).forEach((monitor) => add({ ...cells[monitor.name], kind: "home", monitor }));
  for (const id of [...new Set([...control.nodes, ...display.nodes].map((node) => node.id))].sort()) {
    nodeSlots(control.nodes.find((n) => n.id === id), display.nodes.find((n) => n.id === id), agent?.nodes?.[id]?.screens ?? []).forEach(add);
  }
  return slots;
}

const layout = (node, change) => ({
  enabled: node.enabled, side: node.side, position: node.position, x: node.x, y: node.y, clipboard: node.clipboard,
  adbSerial: node.adbSerial, pointerSpeed: node.pointerSpeed, screens: node.screens ?? {}, ...change,
});
const side = ({ x, y }) => (Math.abs(x) >= Math.abs(y) ? (x < 0 ? "left" : "right") : y < 0 ? "top" : "bottom");

export const save = (kind, node, change) => act(kind === "display" ? "display-layout" : "control-layout", { id: node.id, layout: layout(node, change) });
export const at = (cell, enabled) => ({
  x: cell.x, y: cell.y, side: side(cell), position: Math.max(Math.max(Math.abs(cell.x), Math.abs(cell.y)) - 1, 0), enabled, screens: {},
});
export const away = { x: 0, y: 0, side: "", position: 0, enabled: false, screens: {} };

/** Arrastar: se o destino estiver ocupado, os dois trocam. */
export async function move(state, slots, from, to) {
  if (key(from) === key(to) || key(to) === "0:0") return;
  const other = slots.find((slot) => key(slot) === key(to));
  const moves = other ? [[from, to], [other, { x: from.x, y: from.y }]] : [[from, to]];
  const nodes = new Map();
  let home = null;
  for (const [{ kind, node, monitor }, cell] of moves) {
    if (kind === "home") {
      home ??= monitorCells(state.control.agent?.screens ?? [], state.control.screens);
      home[monitor.name] = { x: cell.x, y: cell.y };
      continue;
    }
    const id = `${kind}-${node.id}`;
    if (!nodes.has(id)) nodes.set(id, { kind, node, change: monitor ? { screens: { ...node.screens } } : at(cell, node.enabled) });
    if (monitor) nodes.get(id).change.screens[monitor.name] = { x: cell.x, y: cell.y };
  }
  for (const { kind, node, change } of nodes.values()) await save(kind, node, change);
  if (home) await act("screens", { screens: home });
}

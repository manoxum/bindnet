// Que célula tem cada monitor: a gravada ou, na falta dela, a que segue a ordem do sistema.
import type { Cell, Monitor, ScreenCells } from "@/lib/displays/types";

/** O monitor que fica no centro: o principal, ou o primeiro. */
const main = (monitors: Monitor[]) => monitors.find((monitor) => monitor.primary) ?? monitors[0];

export const isHome = (monitors: Monitor[], monitor: Monitor) => main(monitors)?.name === monitor.name;

/** Parte de `origin`: cada monitor vai para o lado em que o sistema o tem. */
export function monitorCells(monitors: Monitor[], saved: ScreenCells = {}, origin: Cell = { x: 0, y: 0 }): ScreenCells {
  const first = main(monitors);
  if (!first) return {};
  const cells: ScreenCells = { [first.name]: saved[first.name] ?? origin };
  const taken = new Set(Object.values({ ...saved, ...cells }).map(({ x, y }) => `${x}:${y}`));
  const centre = (monitor: Monitor) => [monitor.x + monitor.width / 2, monitor.y + monitor.height / 2];
  const distance = (monitor: Monitor) => Math.hypot(centre(monitor)[0] - centre(first)[0], centre(monitor)[1] - centre(first)[1]);
  for (const monitor of [...monitors].sort((a, b) => distance(a) - distance(b))) {
    if (cells[monitor.name]) continue;
    if (saved[monitor.name]) {
      cells[monitor.name] = saved[monitor.name];
      continue;
    }
    const dx = centre(monitor)[0] - centre(first)[0];
    const dy = centre(monitor)[1] - centre(first)[1];
    const step = Math.abs(dx) / first.width >= Math.abs(dy) / first.height ? { x: Math.sign(dx) || 1, y: 0 } : { x: 0, y: Math.sign(dy) };
    let { x, y } = cells[first.name];
    do {
      x += step.x;
      y += step.y;
    } while (taken.has(`${x}:${y}`));
    taken.add(`${x}:${y}`);
    cells[monitor.name] = { x, y };
  }
  return cells;
}

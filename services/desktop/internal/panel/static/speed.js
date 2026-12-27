// Velocidade do ponteiro num nó, em percentagem; 0 é a automática.
import { el } from "./dom.js";

const SPEEDS = [50, 75, 100, 150, 200, 250, 300, 400];

export function speedRow(node, save) {
  const automatic = node.mobile ? 200 : 100;
  const current = node.pointerSpeed ?? 0;
  const values = current && !SPEEDS.includes(current) ? [...SPEEDS, current].sort((a, b) => a - b) : SPEEDS;
  const select = el("select", { "data-key": `speed-${node.id}`, ariaLabel: "Velocidade do ponteiro", onchange: () => { select.blur(); save(Number(select.value)); } },
    el("option", { value: 0, selected: !current }, `Automática (${automatic} %)`),
    ...values.map((value) => el("option", { value, selected: value === current }, `${value} %`)));
  return el("div", { className: "item" }, el("div", { className: "text" }, "Velocidade do ponteiro"), select);
}

// A grelha desenhada: este computador ao centro e uma célula por cada lado.
import { el, icon } from "../dom.js";
import { cellDialog } from "./dialog.js";
import { key, move, slotName, slotsOf } from "./model.js";

const DRAG = "text/x-bindnet-cell";
const KINDS = { control: "Controle", display: "Ecrã virtual", home: "Monitor" };
// A janela é refeita a cada estado novo: o deslocamento da grelha mantém-se.
let scrolled = null;

function cellName({ x, y }) {
  const part = (value, before, after) => (value ? `${Math.abs(value)} ${value < 0 ? before : after}` : "");
  return [part(x, "à esquerda", "à direita"), part(y, "acima", "abaixo")].filter(Boolean).join(", ");
}

function span(values) {
  const from = Math.min(0, ...values) - 1, to = Math.max(0, ...values) + 1;
  return Array.from({ length: to - from + 1 }, (_, index) => from + index);
}

function tile(state, slots, cell) {
  if (key(cell) === "0:0") {
    return el("div", { className: "cell home" }, icon("computer"), el("span", { className: "name" }, state.control.agent?.host || "Este computador"), el("small", {}, "Este nó"));
  }
  const slot = slots.find((item) => key(item) === key(cell));
  const title = slot ? `${slotName(slot)}, ${cellName(cell)}` : `Célula livre, ${cellName(cell)}`;
  return el("button", {
    type: "button", className: slot ? "cell busy" : "cell", title, ariaLabel: title, draggable: !!slot, "data-key": `cell-${key(cell)}`,
    onclick: () => cellDialog(state, slots, cell, `Célula: ${cellName(cell)}`),
    ondragstart: (event) => event.dataTransfer.setData(DRAG, key(cell)),
    ondragover: (event) => { if (event.dataTransfer.types.includes(DRAG)) event.preventDefault(); },
    ondrop: (event) => {
      // Sem isto a janela tomava o arrasto por um ficheiro a enviar.
      event.preventDefault();
      event.stopPropagation();
      const from = slots.find((item) => key(item) === event.dataTransfer.getData(DRAG));
      if (from) move(state, slots, from, cell);
    },
  }, slot ? [icon(slot.kind === "display" ? "display" : slot.node?.mobile ? "phone" : "computer"),
    el("span", { className: "name" }, slotName(slot)), el("small", {}, KINDS[slot.kind])] : "+");
}

export function grid(state) {
  const slots = slotsOf(state);
  const columns = span(slots.map((slot) => slot.x)), rows = span(slots.map((slot) => slot.y));
  const board = el("div", { className: "board" }, rows.flatMap((y) => columns.map((x) => tile(state, slots, { x, y }))));
  board.style.setProperty("--columns", columns.length);
  const scroller = el("div", { className: "scroller", onscroll: () => { scrolled = scroller.scrollLeft; } }, board);
  requestAnimationFrame(() => {
    const home = scroller.querySelector(".home");
    scroller.scrollLeft = scrolled ?? home.offsetLeft - scroller.offsetLeft - (scroller.clientWidth - home.offsetWidth) / 2;
  });
  return el("section", {}, el("div", { className: "head" }, el("h2", {}, "Disposição dos ecrãs")), scroller,
    el("small", {}, "Toque numa célula para escolher o nó; arraste para o mudar de sítio."));
}

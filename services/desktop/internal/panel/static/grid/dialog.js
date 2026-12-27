// O diálogo de uma célula: que nó a ocupa, em que modalidade, e separar ecrãs.
import { ask } from "../api.js";
import { button, el } from "../dom.js";
import { canRequest } from "../sessions.js";
import { agreementFields, field, formDialog, select } from "../terms.js";
import { at, away, holds, key, monitorCells, save, slotName } from "./model.js";

const MODES = [["control", "Controle remoto"], ["display", "Ecrã virtual"]];
const close = () => document.getElementById("dialog").close();

// Juntar ou separar os monitores de um nó que tem vários.
function split(state, slot) {
  const monitors = state.control.agent?.nodes?.[slot.node?.id]?.screens ?? [];
  if (slot.kind !== "control" || (!slot.monitor && monitors.length < 2)) return null;
  const change = slot.monitor ? at(slot, slot.node.enabled) : { screens: monitorCells(monitors, {}, { x: slot.x, y: slot.y }) };
  return button(slot.monitor ? "Juntar os ecrãs deste nó" : `Posicionar cada um dos ${monitors.length} ecrãs`, async () => {
    await save("control", slot.node, change);
    close();
  });
}

function assignFields(state, slot) {
  const mode = select("Modalidade", MODES, slot?.kind ?? "control");
  const who = el("select", { ariaLabel: "Computador ou celular" });
  const terms = el("div");
  let fields;
  const candidates = () => state[mode.value].nodes.filter((node) => holds(node) || canRequest(node));
  const chosen = () => candidates().find((node) => node.id === who.value);
  const sync = () => {
    const node = chosen();
    fields = node && canRequest(node) ? agreementFields(mode.value, node.name) : null;
    terms.replaceChildren(...(fields ? [fields.node] : []));
  };
  const fill = () => {
    who.replaceChildren(...candidates().map((node) => el("option", { value: node.id, selected: node.id === slot?.node?.id }, node.name)));
    sync();
  };
  mode.onchange = fill;
  who.onchange = sync;
  fill();
  return { nodes: [field("Computador ou celular", who), field("Modalidade", mode), terms], kind: () => mode.value, node: chosen, terms: () => fields?.value() };
}

export function cellDialog(state, slots, cell, title) {
  const slot = slots.find((item) => key(item) === key(cell));
  if (slot?.kind === "home") {
    return formDialog(slotName(slot), [el("p", {}, "Monitor deste computador. Arraste-o para o lado em que está: o Bindnet arruma-o assim no sistema.")], "Fechar", () => {});
  }
  const remove = slot && button("Retirar da célula", async () => { await save(slot.kind, slot.node, away); close(); }, "danger");
  const form = slot?.monitor ? null : assignFields(state, slot);
  formDialog(slot ? slotName(slot) : title, [slot && split(state, slot), remove, form?.nodes], form ? "Colocar aqui" : "Concluído", async () => {
    if (!form) return;
    const kind = form.kind(), node = form.node(), terms = form.terms();
    if (!node) return "Não há nós disponíveis para esta modalidade.";
    if (terms) await ask(kind, { id: node.id, action: "request", terms });
    if (slot && slot.node.id !== node.id) await save(slot.kind, slot.node, away);
    // Um nó ocupa uma modalidade só: a outra sai da grelha.
    const otherKind = kind === "control" ? "display" : "control";
    const other = state[otherKind].nodes.find((item) => item.id === node.id);
    if (holds(other)) await save(otherKind, other, away);
    await save(kind, node, at(cell, kind === "control" && (node.state === "active" || node.mobile)));
  });
}

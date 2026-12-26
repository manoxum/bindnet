import { act } from "./api.js";
import { button, el, icon, iconButton, section, size, toast } from "./dom.js";

const ACTIVE = ["queued", "running"];

export function transfers(state, sending) {
  const items = state.transfers.filter((item) => item.sending === sending);
  if (!items.length) return null;
  const clear = items.some((item) => !ACTIVE.includes(item.state)) && button("Limpar", () => act("clear", { sending }), "plain");
  return section(sending ? "Envios" : "Guardados neste computador", items.map(row), clear);
}

function row(item) {
  return el("div", { className: "item" }, icon("file"),
    el("div", { className: "text" }, el("div", { className: "name", title: item.name }, item.name),
      el("small", { className: item.state === "failed" ? "error" : "" }, status(item)),
      item.state === "running" && el("progress", { max: item.size || 1, value: item.moved })),
    ...actions(item));
}

function status(item) {
  const where = item.sending ? (item.peer ? `para ${item.peer}` : "por link") : `de ${item.peer}`;
  switch (item.state) {
    case "queued": return `${where} · na fila`;
    case "running": return item.moved >= item.size ? `${where} · a entregar…` : `${where} · ${size(item.moved)} de ${size(item.size)}`;
    case "done": return item.link ? "Link pronto a partilhar" : `${where} · ${size(item.size)} · ${item.sending ? "entregue" : "guardado"}`;
    case "cancelled": return `${where} · cancelado`;
    default: return item.error;
  }
}

function actions(item) {
  const run = (action) => () => act("transfer", { transfer: item.id, action });
  if (ACTIVE.includes(item.state)) return [iconButton("close", "Cancelar", run("cancel"))];
  if (item.state !== "done") return [button("Repetir", run("retry"))];
  if (item.link) return [button("Copiar", () => navigator.clipboard.writeText(item.link).then(() => toast("Link copiado."), () => toast(item.link)))];
  if (item.path) return [iconButton("folder", "Mostrar na pasta", run("reveal")), button("Abrir", run("open"))];
  return [el("span", { className: "good" }, icon("check"))];
}

import { act, get } from "./api.js";
import { button, confirm, el, empty, iconButton, item, section, size } from "./dom.js";
import { transfers } from "./transfers.js";

const RECENT = 10;
const shared = new Map(); // partilhas já abertas, por computador: { open, text, files }

export function receive(state) {
  const computers = state.peers.filter((peer) => !peer.mobile);
  const moving = transfers(state, false);
  if (!state.inbox.length && !moving && !computers.length && !state.files.length) {
    return empty("receive", "Nada para receber", "O que os outros dispositivos enviarem aparece aqui, com um aviso.");
  }
  return [
    state.inbox.length > 0 && section("À espera de aceitação", state.inbox.map(pending),
      state.inbox.length > 1 && button("Aceitar todos", () => state.inbox.forEach((file) => act("accept-file", { file })), "plain")),
    moving,
    computers.length > 0 && section("Partilhados por outros computadores", computers.flatMap(computer)),
    state.files.length > 0 && section("No Bindnet", state.files.slice(0, RECENT).map((file) => item(file.name, size(file.sizeBytes), "file", button("Guardar", () => act("save", { file }))))),
    el("p", { className: "muted" }, `Os ficheiros ficam em ${state.folder}`),
  ];
}

function pending(file) {
  const discard = async () => {
    if (await confirm("Descartar o ficheiro?", `«${file.name}» é apagado sem ser guardado.`, "Descartar", true)) act("discard-file", { file });
  };
  return item(file.name, `de ${file.peerName} · ${size(file.sizeBytes)}`, null, iconButton("trash", "Descartar", discard),
    button("Aceitar", (event) => { event.target.disabled = true; act("accept-file", { file }); }, "primary"));
}

function computer(peer) {
  const known = shared.get(peer.id) ?? { open: false, text: "", files: [] };
  const redraw = () => dispatchEvent(new Event("rerender"));
  const toggle = async () => {
    if (known.open) { shared.delete(peer.id); return redraw(); }
    const next = { open: true, text: "A perguntar…", files: [] };
    shared.set(peer.id, next);
    redraw();
    try {
      next.files = await get(`shared?${new URLSearchParams({ peer: peer.id })}`);
      next.text = next.files.length ? "" : "Não partilha ficheiros";
    } catch (error) { next.text = error.message; }
    redraw();
  };
  return [
    item(peer.name, known.text || (known.open ? `${known.files.length} ficheiro(s)` : null), "computer",
      button(known.open ? "Fechar" : "Ver", toggle, "", { "data-key": `shared:${peer.id}`, "aria-expanded": String(known.open) })),
    known.files.length > 0 && el("div", { className: "sub" }, known.files.map((file) => item(file.name, size(file.sizeBytes), "file", button("Guardar", () => act("save", { peer, file }))))),
  ];
}

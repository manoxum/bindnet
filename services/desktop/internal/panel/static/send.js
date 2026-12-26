import { upload } from "./api.js";
import { button, el, icon, toast } from "./dom.js";
import { transfers } from "./transfers.js";

const LINK = { id: "", name: "Link para qualquer pessoa" };
const MAX_BYTES = 128 * 1024 * 1024, MAX_FILES = 200;
let target = null; // null: ainda ninguém escolheu

export const selectPeer = (id) => { target = id; };
const current = (state) => [...state.peers, LINK].find((peer) => peer.id === target) ?? state.peers[0] ?? LINK;

function kind(peer) {
  if (!peer.id) return "Fica no Bindnet e abre em qualquer navegador da rede";
  return peer.via ? `Celular de ${peer.via}` : peer.mobile ? "Celular" : "Computador";
}

export function send(state) {
  const peer = current(state);
  const files = el("input", { type: "file", multiple: true, hidden: true, onchange: () => queue([...files.files].map((file) => [file, file.name]), peer) });
  const folder = el("input", { type: "file", webkitdirectory: true, hidden: true, onchange: () => queue([...folder.files].map((file) => [file, file.name]), peer) });
  const peers = [...state.peers, LINK].map((option) => el("button", {
    type: "button", className: "item", role: "radio", "aria-checked": String(option.id === peer.id), "data-key": `peer:${option.id}`,
    onclick: () => { selectPeer(option.id); dispatchEvent(new Event("rerender")); },
  }, icon(option.id ? (option.mobile ? "phone" : "computer") : "link"),
  el("div", { className: "text" }, el("div", { className: "name" }, option.name), el("small", {}, kind(option))), icon("check")));
  return [
    el("section", {}, el("h2", {}, "Enviar para"), el("div", { className: "list", role: "radiogroup", ariaLabel: "Enviar para" }, peers)),
    el("section", {}, el("div", { className: "zone" }, icon("send"), el("h3", {}, peer.id ? `Enviar para ${peer.name}` : "Criar um link"),
      el("small", {}, "Largue ficheiros ou pastas nesta janela. Até 128 MB por ficheiro."),
      el("div", { className: "row" }, button("Ficheiros", () => files.click(), "primary", { "data-key": "files" }), button("Pasta", () => folder.click(), "", { "data-key": "folder" })), files, folder)),
    transfers(state, true),
  ];
}

async function queue(entries, peer) {
  if (!entries.length) return toast("Não há ficheiros para enviar.");
  if (entries.length > MAX_FILES) return toast(`São ${entries.length} ficheiros. Envie até ${MAX_FILES} de cada vez.`);
  const failures = [];
  for (const [file, name] of entries) {
    if (file.size > MAX_BYTES) { failures.push(`«${name}» tem mais de 128 MB.`); continue; }
    try { await upload(file, name, peer); } catch (error) { failures.push(`«${name}»: ${error.message}`); }
  }
  if (failures.length) toast(failures.length === 1 ? failures[0] : `${failures.length} ficheiros não foram enviados. ${failures[0]}`);
}

async function walk(entry, found) {
  if (found.length > MAX_FILES) return;
  if (entry.isFile) found.push([await new Promise((resolve, reject) => entry.file(resolve, reject)), entry.name]);
  else {
    const reader = entry.createReader();
    // O navegador entrega a pasta aos bocados, até devolver uma lista vazia.
    for (let batch; (batch = await new Promise((resolve, reject) => reader.readEntries(resolve, reject))).length;) for (const child of batch) await walk(child, found);
  }
}

/** Largar em qualquer sítio da janela envia ao destino escolhido. */
export function enableDrop(getState, go) {
  const cover = document.getElementById("drop");
  let depth = 0;
  const usable = (event) => getState()?.status === "ready" && event.dataTransfer.types.includes("Files") && !document.getElementById("dialog").open;
  const hide = () => { depth = 0; cover.hidden = true; };
  addEventListener("dragenter", (event) => {
    if (!usable(event)) return;
    depth++;
    cover.firstElementChild.textContent = current(getState()).name;
    cover.hidden = false;
  });
  addEventListener("dragleave", () => { if (--depth <= 0) hide(); });
  addEventListener("dragover", (event) => event.preventDefault());
  addEventListener("drop", async (event) => {
    event.preventDefault();
    const ready = usable(event);
    hide();
    if (!ready) return;
    const peer = current(getState()), found = [];
    const entries = [...event.dataTransfer.items].map((item) => item.webkitGetAsEntry?.()).filter(Boolean);
    try {
      for (const entry of entries) await walk(entry, found);
    } catch { return toast("Não foi possível ler o que largou."); }
    go("send");
    queue(entries.length ? found : [...event.dataTransfer.files].map((file) => [file, file.name]), peer);
  });
}

import { el, icon, toast } from "./dom.js";
import { login, offline } from "./login.js";
import { requests } from "./requests.js";
import { enableDrop, selectPeer, send } from "./send.js";
import { receive } from "./receive.js";
import { service } from "./service.js";
import { control } from "./control.js";

const PAGES = {
  requests: { title: "Pedidos", render: requests, count: (state) => state.requests.length },
  send: { title: "Enviar", render: send },
  receive: { title: "Receber", render: receive, count: (state) => state.inbox.length },
  control: { title: "Ecrãs", render: control },
  service: { title: "Bindnet", icon: "service", render: service },
};
const main = document.getElementById("main");
let state = null, page = "requests", turn = 0, shown = "";

function go(name) {
  page = name;
  render();
}

function render() {
  const ready = state.status === "ready";
  document.getElementById("status").textContent = state.text;
  document.getElementById("tabs").replaceChildren(...Object.entries(PAGES).map(([name, { title, count }]) => {
    const waiting = ready && count ? count(state) : 0;
    return el("button", { type: "button", onclick: () => go(name), "aria-current": page === name ? "page" : "false" },
      icon(name), title, waiting > 0 && el("span", { className: "badge" }, waiting));
  }));
  const view = page === "service" || ready ? page : state.status;
  const build = { login, offline, loading: () => el("p", { className: "empty" }, "A ligar ao Bindnet…") }[view] ?? PAGES[view].render;
  // O formulário de entrada não pode perder o que já foi escrito.
  if (view === "login" && shown === "login") return;
  // Refazer a página fechava a lista que a pessoa está a escolher.
  if (view === shown && document.activeElement?.matches("select, input[type=password]")) return;
  const focus = document.activeElement?.dataset?.key, scroll = shown === view ? main.scrollTop : 0;
  main.replaceChildren(...[build(state)].flat().filter(Boolean));
  main.scrollTop = scroll;
  if (focus) main.querySelector(`[data-key="${CSS.escape(focus)}"]`)?.focus();
  shown = view;
}

function receiveState(event) {
  const next = JSON.parse(event.data);
  const first = state === null;
  state = next;
  if (state.view.turn !== turn) {
    turn = state.view.turn;
    if (state.view.page) page = state.view.page;
    if (page === "send") selectPeer(state.view.peer);
  } else if (first && state.status === "ready" && !state.requests.length && state.inbox.length) page = "receive";
  render();
}

const events = new EventSource("/api/events");
// Um programa reaberto atende noutra porta: esta janela já não volta a ligar e fecha-se.
let gone;
events.onmessage = (event) => {
  clearTimeout(gone);
  gone = undefined;
  receiveState(event);
};
events.onerror = () => {
  gone ??= setTimeout(() => {
    toast("O Bindnet da bandeja fechou. Abra-o de novo.");
    window.close();
  }, 4000);
};
enableDrop(() => state, go);
addEventListener("rerender", () => state && render());

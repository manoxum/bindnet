import { act } from "./api.js";
import { button, confirm, el, item, section } from "./dom.js";

const STATES = { running: ["good", "A funcionar"], partial: ["warn", "A funcionar em parte"], stopped: ["error", "Parado"] };
const BUSY = { start: "A iniciar…", stop: "A parar…", restart: "A reiniciar…" };
const WARNING = "Os dispositivos ligados ao hotspot e os que usam o DNS deste computador ficam sem rede";

export function service(state) {
  const login = el("input", { type: "checkbox", checked: state.autostart, onchange: () => act("autostart", { enabled: login.checked }) });
  return [
    state.stack.state !== "absent" ? control(state) : el("section", {}, el("p", { className: "muted" }, "O Bindnet não está instalado neste computador; esta janela usa o de outro.")),
    section("Este programa", [
      el("label", { className: "item" }, el("div", { className: "text" }, "Abrir ao iniciar sessão", el("div", {}, el("small", {}, "Só o ícone na bandeja"))), login),
      item("Painel completo", state.server, null, button("Abrir", () => act("panel"))),
      state.status === "ready" && item("Sessão", "Iniciada com as credenciais do painel", null, button("Terminar", () => act("logout"))),
      item("Encerrar", "Fecha a bandeja; o Bindnet continua a funcionar", null, button("Encerrar", () => act("quit"))),
    ].filter(Boolean)),
    el("p", { className: "muted" }, `Bindnet para computador ${state.version}`),
  ];
}

function control(state) {
  const { stack, busy } = state, [tone, text] = STATES[stack.state];
  const run = (action) => act("service", { action });
  const stop = async () => { if (await confirm("Parar o Bindnet?", `${WARNING} até o iniciar de novo. Os dados não são apagados.`, "Parar", true)) run("stop"); };
  const restart = async () => { if (await confirm("Reiniciar o Bindnet?", `${WARNING} durante cerca de um minuto.`, "Reiniciar")) run("restart"); };
  const disabled = !!busy, down = stack.services.filter((entry) => !entry.running);
  const buttons = el("div", { className: "row" },
    stack.state !== "running" && button("Iniciar", () => run("start"), "primary", { disabled, "data-key": "start" }),
    stack.state !== "stopped" && button("Reiniciar", restart, "", { disabled, "data-key": "restart" }),
    stack.state !== "stopped" && button("Parar", stop, "", { disabled, "data-key": "stop" }));
  return section("Bindnet neste computador", [
    el("div", { className: "request" }, el("div", { className: "row" }, el("span", { className: `dot ${busy ? "warn" : tone}` }),
      el("div", {}, el("h3", {}, BUSY[busy] ?? text), el("small", {}, `${stack.services.length - down.length} de ${stack.services.length} serviços ativos`))), buttons),
    // Só o que falta: com tudo a funcionar, a lista não ajuda a decidir nada.
    ...(stack.state === "partial" ? down : []).map((entry) => el("div", { className: "item" }, el("span", { className: "dot error" }), el("div", { className: "text" }, entry.name), el("small", {}, "parado"))),
  ]);
}

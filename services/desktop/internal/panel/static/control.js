// Controle remoto: ver o ecrã, ligar e desligar, a borda de cada nó e os canais em uso.
import { act } from "./api.js";
import { button, confirm, el, empty, item, section } from "./dom.js";

const SIDES = { "": "Sem borda", left: "À esquerda", right: "À direita", top: "Em cima", bottom: "Em baixo" };
const USES = { control: "controle", files: "ficheiros", idle: "de reserva" };
const PENDING = { pending_out: "À espera da resposta", pending_in: "Pede para controlar: responda em «Pedidos»" };

const layout = (node, change) => act("control-layout", {
  id: node.id,
  layout: { enabled: node.enabled, side: node.side, position: node.position, clipboard: node.clipboard, adbSerial: node.adbSerial, ...change },
});

const toggle = (node, field, title, detail) => {
  const box = el("input", { type: "checkbox", checked: node[field], "data-key": `${field}-${node.id}`, onchange: () => layout(node, { [field]: box.checked }) });
  return el("label", { className: "item" }, el("div", { className: "text" }, title, detail && el("div", {}, el("small", {}, detail))), box);
};

async function end(node) {
  if (await confirm("Encerrar o controle?", `Deixa de haver controle com ${node.name}. O emparelhamento e os ficheiros mantêm-se.`, "Encerrar", true)) {
    act("control", { id: node.id, action: "end" });
  }
}

// A validade escolhida sobrevive às atualizações da janela.
const chosen = new Map();

function request(node) {
  const minutes = el("select", { "data-key": `minutes-${node.id}`, ariaLabel: "Validade", onchange: () => chosen.set(node.id, minutes.value) },
    ...[[60, "1 hora"], [480, "8 horas"], [0, "Enquanto durar o emparelhamento"]].map(([value, text]) => el("option", { value, selected: chosen.get(node.id) === String(value) }, text)));
  const password = !node.mobile && el("input", { type: "password", autocomplete: "off", ariaLabel: `Senha de ${node.name}`,
    placeholder: "Senha (opcional)", "data-key": `password-${node.id}` });
  const ask = () => act("control", { id: node.id, action: "request",
    terms: { mode: "send", minutes: Number(minutes.value), screen: true, password: password ? password.value : "" } });
  const terms = () => ({ mode: "send", minutes: Number(minutes.value), screen: false });
  return el("div", {}, password && el("div", { className: "row ask" }, password),
    el("div", { className: "row ask" }, minutes, button("Pedir controle", ask, "primary")),
    node.mobile ? monitor(node, null, terms) : el("p", { className: "muted ask" }, "O monitor extra fica disponível com o controle ativo."));
}

function links(status) {
  return (status?.links ?? []).map((link) => item(link.name ?? link.kind ?? "Canal",
    [USES[link.use], link.latencyMs !== undefined && `${Math.round(link.latencyMs)} ms`].filter(Boolean).join(" · "), "link"));
}

// A senha com que este nó entra aqui sem ninguém aceitar.
function choosePassword(node) {
  const dialog = document.getElementById("dialog");
  const password = el("input", { type: "password", autocomplete: "new-password", minLength: 8, maxLength: 128, required: true, ariaLabel: "Senha nova" });
  const screen = el("input", { type: "checkbox", checked: node.password ? node.passwordScreen : true });
  const save = async (event) => {
    event.preventDefault();
    if (await act("control-password", { id: node.id, password: password.value, enabled: screen.checked })) dialog.close();
  };
  dialog.replaceChildren(el("form", { onsubmit: save }, el("h2", {}, `Senha para ${node.name}`),
    el("p", {}, "Quem usar este nó e souber a senha passa a controlar este computador sem ninguém aceitar."),
    password, el("label", { className: "row" }, screen, "Também vê o ecrã e ouve o som"),
    el("div", { className: "row end" }, button("Cancelar", () => dialog.close()), el("button", { className: "primary" }, "Guardar"))));
  dialog.showModal();
}

function access(node) {
  const remove = () => act("control-password", { id: node.id, password: "", enabled: false });
  return item("Senha de acesso", node.password ? "Este nó entra sem pedir autorização" : "Sem senha: cada pedido é aprovado aqui", null,
    node.password && button("Retirar", remove), button(node.password ? "Alterar" : "Definir", () => choosePassword(node)));
}

// O clique autoriza o nó a ver o monitor novo; o celular ligado por cabo abre sozinho.
// Sem acordo ativo, `terms` cria-o no mesmo clique (só com um celular).
function monitor(node, status, terms) {
  const use = button("Usar", () => act("control", { id: node.id, action: "monitor", ...(terms && { terms: terms() }) }));
  use.disabled = !node.mobile && !status?.connected;
  use.ariaLabel = `Usar ${node.name} como monitor extra`;
  const detail = status?.connected ? "Passa a ser uma extensão deste computador" : node.mobile ? "Abre o app no celular ligado por cabo" : "Nó sem ligação";
  return item("Monitor extra", detail, null, use);
}

function card(node, status) {
  if (node.state !== "active") {
    const body = PENDING[node.state] ? el("p", { className: "muted" }, PENDING[node.state]) : request(node);
    return section(node.name, [body, access(node)]);
  }
  const mine = node.mode !== "receive";
  const side = el("select", { "data-key": `side-${node.id}`, ariaLabel: "Borda do ecrã", onchange: () => { side.blur(); layout(node, { side: side.value }); } },
    ...Object.entries(SIDES).map(([value, text]) => el("option", { value, selected: value === node.side }, text)));
  return section(node.name, [
    item(status?.connected ? "Ligado" : "Sem ligação", status?.problem, node.mobile ? "phone" : "computer",
      mine && node.screen && button("Ver ecrã", () => act("control", { id: node.id, action: "view" }), "primary")),
    ...(mine ? [
      toggle(node, "enabled", "Controle ligado", "O rato e o teclado passam para este nó"),
      toggle(node, "clipboard", "Área de transferência partilhada"),
      el("div", { className: "item" }, el("div", { className: "text" }, "Passa pela borda"), side),
    ] : [el("p", { className: "muted" }, "Este nó controla este computador.")]),
    ...links(status),
    monitor(node, status),
    access(node),
    el("div", { className: "row end" }, button("Encerrar", () => end(node), "danger")),
  ]);
}

export function control(state) {
  const { nodes, agent } = state.control;
  if (!nodes.length) return empty("control", "Sem nós emparelhados", "Emparelhe outro Bindnet ou um celular para o controlar daqui.");
  return [
    agent?.problem && el("p", { className: "muted", role: "alert" }, agent.problem),
    ...nodes.map((node) => card(node, agent?.nodes?.[node.id])),
  ];
}

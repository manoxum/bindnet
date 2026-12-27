// Ecrãs: a grelha, as sessões de cada nó, os canais em uso e as senhas de acesso.
import { act } from "./api.js";
import { button, el, empty, item, section } from "./dom.js";
import { grid } from "./grid/view.js";
import { passwords } from "./passwords.js";
import { speedRow } from "./speed.js";
import { agreementRow, displayRows, endAgreement, servicesRow } from "./sessions.js";

const USES = { control: "controle", files: "ficheiros", idle: "de reserva" };

const layout = (node, change) => act("control-layout", {
  id: node.id,
  layout: { enabled: node.enabled, side: node.side, position: node.position, x: node.x, y: node.y, clipboard: node.clipboard, adbSerial: node.adbSerial, pointerSpeed: node.pointerSpeed, screens: node.screens, ...change },
});

const toggle = (node, field, title, detail) => {
  const box = el("input", { type: "checkbox", checked: node[field], "data-key": `${field}-${node.id}`, onchange: () => layout(node, { [field]: box.checked }) });
  return el("label", { className: "item" }, el("div", { className: "text" }, title, detail && el("div", {}, el("small", {}, detail))), box);
};

function links(status) {
  return (status?.links ?? []).map((link) => item(link.name ?? link.kind ?? "Canal",
    [USES[link.use], link.latencyMs !== undefined && `${Math.round(link.latencyMs)} ms`].filter(Boolean).join(" · "), "link"));
}

// A senha com que este nó entra aqui sem ninguém aceitar; gere-se em «Senhas de acesso».
function access(node) {
  if (!node.password) return null;
  const remove = () => act("control-password", { id: node.id });
  return item("Senha de acesso", node.passwordId ? "Ligado a uma senha central" : "Senha antiga, só deste nó", null,
    !node.passwordId && button("Retirar", remove));
}

function controlRows(node, status) {
  if (node.state !== "active") return [agreementRow("control", "Controle remoto", node)];
  const mine = node.mode !== "receive";
  return [
    item("Controle remoto", status?.problem ?? (status?.connected ? "Ligado" : "Sem ligação"), "control",
      mine && node.screen && button("Ver ecrã", () => act("control", { id: node.id, action: "view" }), "primary"),
      button("Encerrar", () => endAgreement("control", "controle remoto", node), "", { ariaLabel: `Encerrar controle com ${node.name}` })),
    ...(mine ? [
      toggle(node, "enabled", "Controle ligado", "O rato e o teclado passam para este nó"),
      toggle(node, "clipboard", "Área de transferência partilhada"),
      speedRow(node, (pointerSpeed) => layout(node, { pointerSpeed })),
    ] : [el("p", { className: "muted" }, "Este nó controla este computador.")]),
  ];
}

export function control(state) {
  const { nodes, agent } = state.control;
  if (!nodes.length) return empty("control", "Sem nós emparelhados", "Emparelhe outro Bindnet ou um celular para usar o ecrã dele ou o controlar daqui.");
  const displays = new Map(state.display.nodes.map((node) => [node.id, node]));
  return [
    agent?.problem && el("p", { className: "muted", role: "alert" }, agent.problem),
    grid(state),
    ...nodes.map((node) => {
      const status = agent?.nodes?.[node.id];
      return section(node.name, [servicesRow(node), ...displayRows(node, displays.get(node.id), status), ...controlRows(node, status), ...links(status), access(node)]);
    }),
    passwords(nodes),
  ];
}

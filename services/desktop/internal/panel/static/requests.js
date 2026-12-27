import { acceptPairing } from "./accept.js";
import { act } from "./api.js";
import { button, el, empty, icon, section, toast } from "./dom.js";

export function requests(state) {
  if (!state.requests.length) return empty("requests", "Nada por responder", "Os pedidos de emparelhamento, controle remoto, ecrã externo, SSH e VPN aparecem aqui, com um aviso.");
  return section("À espera da sua decisão", state.requests.map(card));
}

function card(request) {
  const decide = async (approve, event) => {
    event.target.disabled = true;
    if (await act("decide", { kind: request.kind, id: request.id, approve })) toast(approve ? "Pedido aceite." : "Pedido recusado.");
    else event.target.disabled = false;
  };
  const pairing = request.kind === "pairing", key = `${request.kind}:${request.id}`;
  return el("div", { className: "request" },
    el("div", { className: "row top" }, icon(request.kind), el("div", {}, el("h3", {}, request.title), el("small", {}, request.detail))),
    el("div", { className: "row end" }, button("Recusar", (event) => decide(false, event), "", { "data-key": `no:${key}` }),
      button(pairing ? "Rever e aceitar" : "Permitir", (event) => (pairing ? acceptPairing(request.pairing) : decide(true, event)), "primary", { "data-key": `yes:${key}` })));
}

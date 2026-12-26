import { act, ask, get } from "./api.js";
import { button, el, empty, icon, section, toast } from "./dom.js";

const VALIDITY = [[1, "1 hora"], [24, "1 dia"], [168, "7 dias"], [720, "30 dias"], [8760, "1 ano"], [0, "Sem prazo"]];

export function requests(state) {
  if (!state.requests.length) return empty("requests", "Nada por responder", "Os pedidos de emparelhamento, controle remoto, SSH e VPN aparecem aqui, com um aviso.");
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
      button(pairing ? "Rever e aceitar" : "Permitir", (event) => (pairing ? accept(request.pairing) : decide(true, event)), "primary", { "data-key": `yes:${key}` })));
}

const option = (text, checked, note) => {
  const input = el("input", { type: "checkbox", checked });
  return { input, row: el("label", { className: "item" }, el("div", { className: "text" }, text, note && el("div", {}, el("small", {}, note))), input) };
};

/** O que se oferece, o que se usa e por quanto tempo; as mesmas regras do painel. */
function accept(pairing) {
  const dialog = document.getElementById("dialog"), name = pairing.peerName || "O outro Bindnet", chosen = new Set();
  const offer = option(`${name} pode usar os meus serviços`, pairing.offerEnabled);
  const all = option("Tudo o que este computador resolve", pairing.mobile, "Inclui o painel, os nomes locais e o que aparecer depois.");
  const consume = option(`Quero usar os serviços de ${name}`, pairing.peerOfferEnabled, (pairing.peerOfferServices ?? []).join(", "));
  const validity = el("select", {}, VALIDITY.map(([hours, text]) => el("option", { value: hours, selected: hours === 720 }, text)));
  const search = el("input", { type: "search", placeholder: "Procurar serviço" });
  const list = el("div", { className: "list services" }, el("p", { className: "item muted" }, "A carregar…"));
  const services = el("section", { className: "offer" }, el("h2", {}, "Serviços que oferece"), search, list);
  const error = el("p", { className: "error", role: "alert", hidden: true });
  const submit = el("button", { className: "primary" }, "Aceitar");
  const fail = (text) => { error.textContent = text; error.hidden = false; submit.disabled = false; };
  const sync = () => {
    const offering = pairing.offerEnabled && offer.input.checked;
    all.input.disabled = !offering;
    services.hidden = !offering || (pairing.mobile && all.input.checked);
  };
  offer.input.onchange = all.input.onchange = sync;
  search.oninput = () => { for (const row of list.children) row.hidden = !row.textContent.toLowerCase().includes(search.value.trim().toLowerCase()); };
  if (pairing.offerEnabled) {
    get(`services?mobile=${pairing.mobile}`).then((names) => list.replaceChildren(...(names.length ? names.map((service) => {
      const { input, row } = option(service, false);
      input.onchange = () => (input.checked ? chosen.add(service) : chosen.delete(service));
      return row;
    }) : [el("p", { className: "item muted" }, "Nenhum serviço exposto na malha. Exponha-os no painel, em Bindnets.")]))).catch((failure) => fail(failure.message));
  }
  const onsubmit = async (event) => {
    event.preventDefault();
    const offering = pairing.offerEnabled && offer.input.checked, everything = offering && pairing.mobile && all.input.checked;
    const consuming = pairing.peerOfferEnabled && consume.input.checked;
    if (!offering && !consuming) return fail("Escolha pelo menos uma direção ou recuse o pedido.");
    if (offering && !everything && !chosen.size) return fail("Escolha os serviços que oferece.");
    const terms = { offerEnabled: offering, offerServices: offering && !everything ? [...chosen].sort() : [], offerAll: everything, consume: consuming };
    if (+validity.value) terms.expiresAt = new Date(Date.now() + validity.value * 3600e3).toISOString();
    submit.disabled = true;
    error.hidden = true;
    try {
      await ask("decide", { kind: "pairing", id: pairing.id, approve: true, terms });
      dialog.close();
      toast(`Emparelhamento com ${name} aceite.`);
    } catch (failure) { fail(failure.message); }
  };
  dialog.onclose = null;
  dialog.replaceChildren(el("form", { onsubmit }, el("h2", {}, `Emparelhar com ${name}`),
    el("div", {}, el("small", {}, "Impressão digital — confirme-a no outro dispositivo"), el("div", { className: "fingerprint" }, pairing.peerFingerprint)),
    el("div", { className: "list" }, pairing.offerEnabled && offer.row, pairing.offerEnabled && pairing.mobile && all.row, pairing.peerOfferEnabled && consume.row),
    services, el("label", { className: "field" }, "Válido por", validity), error,
    el("div", { className: "row end" }, button("Cancelar", () => dialog.close()), submit)));
  sync();
  dialog.showModal();
}

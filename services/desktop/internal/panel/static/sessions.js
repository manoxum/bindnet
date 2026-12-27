// As três sessões de um emparelhamento: serviços, ecrã externo e controle remoto.
import { act, ask, get } from "./api.js";
import { button, confirm, el, item, toast } from "./dom.js";
import { agreementFields, expiry, field, formDialog, HOURS, option, select, servicePicker } from "./terms.js";

const until = (expiresAt) => (expiresAt ? `até ${new Date(expiresAt).toLocaleString("pt")}` : "enquanto durar o emparelhamento");
export const canRequest = (node) => !node || ["none", "declined", "ended"].includes(node.state);

export async function endAgreement(action, title, node) {
  if (await confirm(`Encerrar ${title}?`, `Acaba a sessão de ${title} com ${node.name}. As outras sessões e o emparelhamento mantêm-se.`, "Encerrar", true)) {
    act(action, { id: node.id, action: "end" });
  }
}

export function requestAgreement(kind, title, node) {
  const fields = agreementFields(kind, node.name);
  formDialog(`${title}: ${node.name}`, [
    el("p", {}, node.mobile ? "Vale logo: o celular não precisa de aceitar." : `${node.name} tem de aceitar o pedido.`), fields.node,
  ], node.mobile ? "Ativar" : "Enviar pedido", async () => { await ask(kind, { id: node.id, action: "request", terms: fields.value() }); });
}

/** A linha de uma sessão por acordo que ainda não está ativa. */
export function agreementRow(kind, title, node) {
  const waiting = { planned: "Segue quando o emparelhamento for aceite", pending_out: "À espera da resposta", pending_in: "Pede esta sessão: responda em «Pedidos»" };
  const open = button(node.mobile ? "Ativar" : "Pedir", () => requestAgreement(kind, title, node), "", { ariaLabel: `${title} com ${node.name}` });
  const cancel = button("Cancelar", () => act(kind, { id: node.id, action: "end" }), "", { ariaLabel: `Cancelar ${title}` });
  return item(title, waiting[node.state] ?? "Sem sessão", kind, canRequest(node) ? open : node.state === "pending_in" ? null : cancel);
}

/** Ecrã externo: projetar, pedir ou encerrar, sem tocar no controle. */
export function displayRows(node, display, status) {
  if (display?.state !== "active") return [agreementRow("display", "Ecrã externo", display ?? { ...node, state: "none" })];
  const mine = display.mode !== "receive";
  const project = button("Projetar", () => act("control", { id: node.id, action: "monitor" }), "primary", { disabled: !node.mobile && !status?.connected });
  const who = { send: "Projeto neste nó", receive: "Este nó projeta aqui", both: "Nos dois sentidos" }[display.mode];
  return [item("Ecrã externo", `${who} · ${until(display.expiresAt)}`, "display", mine && project,
    button("Encerrar", () => endAgreement("display", "ecrã externo", node), "", { ariaLabel: `Encerrar ecrã externo com ${node.name}` }))];
}

async function manageServices(node) {
  let offer;
  try { offer = await get(`offer?id=${encodeURIComponent(node.id)}`); } catch (failure) { return toast(failure.message); }
  const chosen = new Set(offer.offerServices ?? []);
  const all = option("Tudo o que este computador resolve", offer.offerAll, "Inclui o painel, os nomes locais e o que aparecer depois.");
  const validity = select("Válido por", [["keep", `Manter (${until(offer.offerExpiresAt)})`], ...HOURS], "keep");
  if (!offer.offerEnabled) validity.value = "720";
  const picker = servicePicker(() => get(`services?mobile=${offer.mobile}`), chosen);
  const sync = () => { picker.node.hidden = offer.mobile && all.input.checked; };
  all.input.onchange = sync;
  const save = (terms) => ask("offer", { id: node.id, terms });
  const stop = async () => {
    await act("offer", { id: node.id, terms: { services: [], reshare: [], all: false } });
    document.getElementById("dialog").close();
  };
  const fail = formDialog(`Serviços para ${node.name}`, [
    offer.mobile && all.row, picker.node, field("Válido por", validity),
    offer.offerEnabled && el("div", { className: "row" }, button("Terminar a sessão de serviços", stop, "danger")),
  ], "Guardar", async () => {
    const everything = offer.mobile && all.input.checked, services = everything ? [] : [...chosen].sort();
    if (!everything && !services.length) return "Escolha os serviços, ou termine a sessão.";
    const offerExpiresAt = validity.value === "keep" ? offer.offerExpiresAt || undefined : expiry(validity.value);
    await save({ services, reshare: (offer.offerReshare ?? []).filter((name) => services.includes(name)), all: everything, offerExpiresAt });
    toast("Serviços atualizados.");
  });
  sync();
  picker.fill().catch((failure) => fail(failure.message));
}

export const servicesRow = (node) => item("Serviços", "O que este nó usa deste computador, e até quando", "service",
  button("Gerir", () => manageServices(node), "", { ariaLabel: `Gerir serviços de ${node.name}` }));

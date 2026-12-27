// Aceitar um emparelhamento: serviços e, à parte, as sessões de ecrã externo e controle remoto.
import { act, ask, get } from "./api.js";
import { el, toast } from "./dom.js";
import { expiry, field, formDialog, HOURS, option, optionalAgreement, select, servicePicker } from "./terms.js";

export function acceptPairing(pairing) {
  const name = pairing.peerName || "O outro Bindnet", chosen = new Set();
  const offer = option(`${name} pode usar os meus serviços`, pairing.offerEnabled);
  const all = option("Tudo o que este computador resolve", pairing.mobile, "Inclui o painel, os nomes locais e o que aparecer depois.");
  const consume = option(`Quero usar os serviços de ${name}`, pairing.peerOfferEnabled, (pairing.peerOfferServices ?? []).join(", "));
  // O emparelhamento limita todas as sessões; os serviços podem acabar antes.
  const offerValidity = select("Os serviços valem por", [[0, "Enquanto durar o emparelhamento"], ...HOURS.filter(([hours]) => hours)], 0);
  const validity = select("Emparelhamento válido por", HOURS, 720);
  const offerField = field("Os serviços valem por", offerValidity);
  const picker = servicePicker(() => get(`services?mobile=${pairing.mobile}`), chosen);
  const phone = pairing.mobile ? " No celular vale logo." : " É um acordo à parte, que o outro lado aceita.";
  const display = optionalAgreement("display", "Pedir também ecrã externo", `Um mostra uma extensão do ecrã do outro, sem o controlar.${phone}`, name);
  const control = optionalAgreement("control", "Pedir também o controle remoto", `Rato e teclado partilhados.${phone}`, name);

  const sync = () => {
    const offering = pairing.offerEnabled && offer.input.checked;
    all.input.disabled = !offering;
    offerField.hidden = !offering;
    picker.node.hidden = !offering || (pairing.mobile && all.input.checked);
  };
  offer.input.onchange = all.input.onchange = sync;

  const submit = async () => {
    const offering = pairing.offerEnabled && offer.input.checked, everything = offering && pairing.mobile && all.input.checked;
    if (offering && !everything && !chosen.size) return "Escolha os serviços que oferece.";
    const terms = {
      offerEnabled: offering, offerServices: offering && !everything ? [...chosen].sort() : [], offerAll: everything,
      consume: pairing.peerOfferEnabled && consume.input.checked,
      expiresAt: expiry(validity.value), offerExpiresAt: offering ? expiry(offerValidity.value) : undefined,
    };
    await ask("decide", { kind: "pairing", id: pairing.id, approve: true, terms });
    toast(`Emparelhamento com ${name} aceite.`);
    // Se uma sessão falhar, o emparelhamento fica aceite na mesma: act avisa à parte.
    for (const [action, value] of [["display", display.value()], ["control", control.value()]]) {
      if (value) await act(action, { id: pairing.id, action: "request", terms: value });
    }
  };
  const fail = formDialog(`Emparelhar com ${name}`, [
    el("div", {}, el("small", {}, "Impressão digital — confirme-a no outro dispositivo"), el("div", { className: "fingerprint" }, pairing.peerFingerprint)),
    el("div", { className: "list" }, pairing.offerEnabled && offer.row, pairing.offerEnabled && pairing.mobile && all.row, pairing.peerOfferEnabled && consume.row),
    picker.node, offerField, display.node, control.node, field("Emparelhamento válido por", validity),
  ], "Aceitar", submit);
  sync();
  if (pairing.offerEnabled) picker.fill().catch((failure) => fail(failure.message));
}

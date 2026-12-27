// Termos das sessões (validade, sentido), iguais aos do painel web.
import { el } from "./dom.js";

export const HOURS = [[1, "1 hora"], [24, "1 dia"], [168, "7 dias"], [720, "30 dias"], [8760, "1 ano"], [0, "Sem prazo"]];
const MINUTES = [[15, "15 minutos"], [60, "1 hora"], [480, "8 horas"], [1440, "1 dia"], [43200, "30 dias"], [0, "Enquanto durar o emparelhamento"]];
const MODES = {
  control: { send: (name) => `Eu controlo ${name}`, receive: (name) => `${name} controla-me`, both: () => "Nos dois sentidos" },
  display: { send: (name) => `Projeto em ${name}`, receive: (name) => `${name} projeta aqui`, both: () => "Nos dois sentidos" },
};

export const select = (label, options, value) => el("select", { ariaLabel: label }, options.map(([key, text]) => el("option", { value: key, selected: key === value }, text)));
export const field = (label, input) => el("label", { className: "field" }, label, input);
export const expiry = (hours) => (+hours ? new Date(Date.now() + hours * 3600e3).toISOString() : undefined);

export const option = (text, checked, note) => {
  const input = el("input", { type: "checkbox", checked });
  return { input, row: el("label", { className: "item" }, el("div", { className: "text" }, text, note && el("div", {}, el("small", {}, note))), input) };
};

/** Campos de um acordo de controle remoto ou de ecrã externo. */
export function agreementFields(kind, name, seeScreen = true) {
  const mode = select("Sentido", Object.entries(MODES[kind]).map(([key, text]) => [key, text(name)]), "send");
  const minutes = select("Duração", MINUTES, 60);
  const screen = kind === "control" && option("Ver o ecrã e ouvir o som", seeScreen);
  return {
    node: el("div", { className: "terms" }, field("Sentido", mode), field("Duração", minutes), screen && screen.row),
    value: () => ({ mode: mode.value, minutes: Number(minutes.value), screen: screen ? screen.input.checked : true }),
  };
}

/** Secção opcional dos diálogos: pedir também esta sessão. */
export function optionalAgreement(kind, title, note, name) {
  const wanted = option(title, false, note), fields = agreementFields(kind, name, false);
  fields.node.hidden = true;
  wanted.input.onchange = () => { fields.node.hidden = !wanted.input.checked; };
  return { node: el("section", { className: "session" }, wanted.row, fields.node), value: () => (wanted.input.checked ? fields.value() : null) };
}

/** Lista de serviços expostos com procura; `chosen` é o conjunto marcado. */
export function servicePicker(load, chosen) {
  const search = el("input", { type: "search", placeholder: "Procurar serviço", ariaLabel: "Procurar serviço" });
  const list = el("div", { className: "list services" }, el("p", { className: "item muted" }, "A carregar…"));
  search.oninput = () => { for (const row of list.children) row.hidden = !row.textContent.toLowerCase().includes(search.value.trim().toLowerCase()); };
  const fill = async () => {
    const names = await load();
    list.replaceChildren(...(names.length ? names.map((service) => {
      const { input, row } = option(service, chosen.has(service));
      input.onchange = () => (input.checked ? chosen.add(service) : chosen.delete(service));
      return row;
    }) : [el("p", { className: "item muted" }, "Nenhum serviço exposto na malha. Exponha-os no painel, em Bindnets.")]));
  };
  return { node: el("section", { className: "offer" }, el("h2", {}, "Serviços que oferece"), search, list), fill };
}

/** Um diálogo com campos e Guardar; `submit` devolve o texto do erro ou nada. */
export function formDialog(title, children, action, submit) {
  const dialog = document.getElementById("dialog");
  const error = el("p", { className: "error", role: "alert", hidden: true });
  const primary = el("button", { className: "primary" }, action);
  const fail = (text) => { error.textContent = text; error.hidden = false; primary.disabled = false; };
  const onsubmit = async (event) => {
    event.preventDefault();
    primary.disabled = true;
    error.hidden = true;
    try {
      const problem = await submit();
      if (problem) return fail(problem);
      dialog.close();
    } catch (failure) { fail(failure.message); }
  };
  dialog.onclose = null;
  dialog.replaceChildren(el("form", { onsubmit }, el("h2", {}, title), children, error,
    el("div", { className: "row end" }, el("button", { type: "button", onclick: () => dialog.close() }, "Cancelar"), primary)));
  dialog.showModal();
  return fail;
}

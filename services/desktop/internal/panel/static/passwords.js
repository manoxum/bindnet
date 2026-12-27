// Senhas de acesso centrais: cria-se cada uma e ligam-se os nós que a podem usar.
import { act, ask, get } from "./api.js";
import { button, confirm, el, item, section, toast } from "./dom.js";
import { field, formDialog, option } from "./terms.js";

function edit(password, nodes) {
  const name = el("input", { type: "text", required: true, maxLength: 60, value: password?.name ?? "" });
  const secret = el("input", { type: "password", autocomplete: "new-password", minLength: 8, maxLength: 128, required: !password });
  const screen = option("Também vê o ecrã e ouve o som", password?.screen ?? true);
  const rows = nodes.map((node) => ({ node, ...option(node.name, password?.nodes.includes(node.id) ?? false,
    node.password && node.passwordId !== password?.id ? "Já tem outra senha: esta substitui-a" : "") }));
  formDialog(password ? `Senha «${password.name}»` : "Nova senha de acesso", [
    el("p", {}, "Quem usar um dos nós escolhidos e souber a senha passa a controlar este computador sem ninguém aceitar."),
    field("Nome", name), field(password ? "Senha nova (vazia mantém a atual)" : "Senha (mínimo 8 caracteres)", secret), screen.row,
    el("h3", {}, "Nós que a podem usar"), el("div", { className: "list services" }, rows.map((row) => row.row)),
  ], "Guardar", async () => {
    await ask("password-save", { id: password?.id ?? "", secret: { name: name.value, password: secret.value, screen: screen.input.checked,
      nodes: rows.filter((row) => row.input.checked).map((row) => row.node.id) } });
    toast("Senha guardada.");
    reload();
  });
}

async function remove(password) {
  if (await confirm(`Apagar «${password.name}»?`, "Deixa de abrir este computador em todos os nós ligados.", "Apagar", true)
    && await act("password-delete", { id: password.id })) reload();
}

// Lida à parte do estado: só muda por aqui ou no painel.
let cache = null, loading = false, read = 0;

function reload() {
  if (loading) return;
  loading = true;
  get("passwords").then((found) => { cache = found; }).catch(() => { cache ??= []; })
    .finally(() => { loading = false; read = Date.now(); dispatchEvent(new Event("rerender")); });
}

export function passwords(nodes) {
  if (Date.now() - read > 15000) reload();
  const names = (ids) => ids.map((id) => nodes.find((node) => node.id === id)?.name).filter(Boolean).join(", ") || "Nenhum nó";
  const rows = (cache ?? []).map((password) => item(password.name, `${names(password.nodes)}${password.screen ? " · com ecrã" : ""}`, null,
    button("Alterar", () => edit(password, nodes), "", { ariaLabel: `Alterar a senha ${password.name}` }),
    button("Apagar", () => remove(password), "danger", { ariaLabel: `Apagar a senha ${password.name}` })));
  return section("Senhas de acesso", rows.length ? rows : [el("p", { className: "item muted" }, "Sem senhas: cada pedido é aprovado aqui.")],
    button("Nova senha", () => edit(null, nodes), "", { "data-key": "new-password" }));
}

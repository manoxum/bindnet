import { ask, act } from "./api.js";
import { button, el, empty } from "./dom.js";

export function login(state) {
  const server = el("input", { type: "text", value: state.server, spellcheck: false, required: true });
  const username = el("input", { type: "text", autocomplete: "username", required: true, autofocus: true });
  const password = el("input", { type: "password", autocomplete: "current-password", required: true });
  const error = el("p", { className: "error", role: "alert", hidden: true });
  const enter = el("button", { className: "primary" }, "Entrar");
  const submit = async (event) => {
    event.preventDefault();
    enter.disabled = true;
    error.hidden = true;
    try {
      await ask("login", { server: server.value, username: username.value.trim(), password: password.value });
    } catch (failure) {
      error.textContent = failure.message;
      error.hidden = false;
    }
    enter.disabled = false;
  };
  setTimeout(() => username.focus());
  return el("form", { className: "login", onsubmit: submit },
    el("h2", {}, "Entrar no Bindnet"),
    el("p", { className: "muted" }, "Use o utilizador e a senha do painel. A senha não fica guardada neste computador."),
    el("label", { className: "field" }, "Utilizador", username), el("label", { className: "field" }, "Senha", password),
    el("details", {}, el("summary", { className: "muted" }, "Endereço do Bindnet"), el("label", { className: "field" }, "", server)), error, enter);
}

export function offline(state) {
  const stopped = state.stack.state === "stopped";
  const view = empty("service", stopped ? "O Bindnet está parado" : "Sem ligação ao Bindnet", stopped ? "Inicie-o para ver pedidos e trocar ficheiros." : state.error);
  view.append(stopped
    ? button(state.busy ? "A iniciar…" : "Iniciar o Bindnet", () => act("service", { action: "start" }), "primary", { disabled: !!state.busy })
    : button("Tentar de novo", () => act("refresh")));
  return view;
}

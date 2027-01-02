// O que é igual nas duas propostas: o lado de quem controla, a janela do Windows e as ações.
const $ = one => document.querySelector(one), ic = name => `<span class="ic">${ICONS[name] || ICONS.info}</span>`;
const btn = (act, text, look = "", extra = "") => `<button class="btn ${look}" data-act="${act}" ${extra}>${text}</button>`;
const tile = (name, look = "") => `<span class="tile ${look}">${ic(name)}</span>`;
const line = (icon, name, note, side = "", look = "") => `<div class="line">${tile(icon, look)}<div class="grow"><div>${name}</div><div class="small dim">${note}</div></div>${side}</div>`;
const place = (icon, name, note, turn) => `<div class="place ${turn ? "turnof" : ""}"><span class="orb">${ic(icon)}</span><div><h1>${name}</h1><div class="small dim">${note}</div></div></div>`;
const where = scope => scope === "internet" ? "Também pela internet" : "Só na rede local";
const scope = set => `<div class="seg" role="group" aria-label="Por onde responde ao UAC">${["local", "internet"].map(s => `<button data-act="scope" data-key="${s}" aria-pressed="${set.scope === s}">${where(s)}</button>`).join("")}</div>`;
const risk = key => `<div class="risk">${ic("info")}<span>${ITEMS[key].risk}</span></div>`;
const list = set => Object.keys(ITEMS).filter(k => set[k]).map(k => k === "uac" ? "UAC" : "PIN").join(" e ");

// Em Sala: pedir, mostrar o código e escolher a palavra.
function control() {
  const step = S.step, ask = text => btn("ask", text, "sm main", off ? "disabled" : "");
  if (off) return line("shield", `UAC e ecrã bloqueado de ${HERE}`, "Sem ligação agora. O que já estava autorizado mantém-se.", ask("Pedir"));
  if (step === "idle") return line("shield", `UAC e ecrã bloqueado de ${HERE}`, "Por agora só vê um aviso.", ask("Pedir"));
  if (step === "asked") return line("clock", "Pedido enviado", `Agora vá a ${HERE} e carregue em «${NEXT}».`, btn("drop", "Desistir", "sm quiet"), "warn");
  if (step === "window") return `<div class="pad"><div class="say" style="padding-bottom:0">Escreva este código em ${HERE}</div><div class="digits" aria-label="Código ${code}">${[...code].map(d => `<b>${d}</b>`).join("")}</div><div class="say small dim" style="padding:0">${paused ? `Três códigos errados. Espere um minuto.` : "Cada código serve uma só vez."}</div></div>`;
  if (step === "linked") return `<form class="pad" data-word><div>${line("check", `${HERE} confirmou: ${list(S.given)}`, "Escolha uma palavra. Aparece em cada pedido verdadeiro, e um pedido sem ela é falso.", "", "ok")}</div><div class="row"><label class="field grow"><input name="word" maxlength="20" placeholder="Palavra, só com letras" aria-label="Palavra" autocomplete="off"></label><button class="btn main">Confirmar</button></div></form>`;
  const rows = Object.keys(ITEMS).map(k => line(ITEMS[k].icon, k === "uac" ? `Responder ao UAC de ${HERE}` : `Desbloquear ${HERE} com o PIN`, !S.given[k] ? "Não autorizado" : k === "pin" && blocked ? `Parado: 6 PIN errados seguidos. Só se volta a permitir em ${HERE}.` : k === "uac" ? where(S.given.scope) : "Só na rede local", "", !S.given[k] ? "" : k === "pin" && blocked ? "warn" : "ok")).join("");
  return rows + `<div class="next"><div class="grow small dim">Palavra dos pedidos verdadeiros: <span class="word">${S.word}</span></div>${btn("ask", "Pedir outra vez", "sm")}</div>`;
}

// A janela de administrador em Escritório. `inside` é o que cada proposta põe lá.
const admin = inside => `<section class="admin ${opening ? "new" : ""}" role="dialog" aria-label="Janela de administrador do Windows"><header>${ic("shield")}<span class="grow">Bindnet: autorizar ${THERE}</span>${btn("cancel", ic("close"), "icon sm quiet", 'aria-label="Fechar"')}</header><form class="in" data-code>${inside}
  <div class="type"><label for="code">Código que está em ${THERE}</label><input id="code" inputmode="numeric" maxlength="9" autocomplete="off" ${paused ? "disabled" : ""}><div class="small ${bad ? "bad" : "dim"}" role="status">${bad || "8 algarismos"}</div></div><div class="ends">${btn("cancel", "Cancelar", "", 'type="button"')}<button class="btn main" data-ok disabled>${OK}</button></div></form></section>`;
const again = () => blocked && S.given.pin ? `<div class="next"><div class="grow small stop">Parado: 6 PIN errados seguidos. O Windows vai pedir a sua autorização.</div>${btn("revive", "Voltar a permitir", "sm")}</div>` : "";

const toast = text => { $(".toasts").innerHTML = `<div class="toast" role="status">${ic("info")}${text}</div>`; clearTimeout(toast.t); toast.t = setTimeout(() => $(".toasts").innerHTML = "", 3200); };
const ready = () => { const ok = $("[data-ok]"); if (ok) ok.disabled = paused || !any(S.want) || $("#code").value.replace(/\D/g, "").length !== 8; };
const ACTS = {
  ask: () => { const given = S.given; S.step = "asked"; S.want = { ...given }; code = fresh(); },
  drop: () => S.step = any(S.given) ? "done" : "idle", cancel: () => { S.step = any(S.given) ? "done" : "idle"; S.want = { ...S.given }; bad = ""; toast("Nada mudou"); },
  open: () => { S.step = "window"; tries = 3; bad = ""; opening = true; toast("O Windows pediu a autorização de administrador"); },
  scope: b => { if (S.step === "done" && b.dataset.key === "local") { S.given.scope = "local"; } S.want.scope = b.dataset.key; },
  want: b => S.want[b.dataset.key] = !S.want[b.dataset.key],
  remove: b => { S.given[b.dataset.key] = S.want[b.dataset.key] = false; if (b.dataset.key === "pin") blocked = false; if (!any(S.given)) S.step = "idle"; toast(`${THERE} deixou de poder, já a partir de agora`); },
  revive: () => { blocked = false; toast("O PIN volta a servir"); },
};
let opening = false;
function draw() {
  const held = document.activeElement, back = held?.dataset?.act && `[data-act="${held.dataset.act}"]${held.dataset.key ? `[data-key="${held.dataset.key}"]` : ""}`, typed = $("#code")?.value;
  const mine = S.step === "asked" || S.step === "window" || blocked;
  $("main").innerHTML = `<div class="both"><div>${place("server", HERE, "Windows, o que vai ser controlado", mine)}${S.step === "window" ? admin(WINDOW()) : ""}<section class="card set">${AGREE()}</section></div><div>${place("monitor", THERE, "Linux, de onde se controla", !mine)}<section class="card set">${control()}</section></div></div>`;
  $(".picker").innerHTML = [...(window.LETTERS || "ab")].map(l => `<a href="#${l}" data-letter="${l}" ${l === LETTER ? 'aria-current="page"' : ""}>${l.toUpperCase()}</a>`).join("") + Object.entries(SCENES).map(([k, [name]]) => `<button data-scene="${k}" aria-pressed="${k === scene}" ${k === scene ? 'style="color:#fff;text-decoration:underline;text-underline-offset:5px"' : ""}>${name}</button>`).join("") + `<button data-theme aria-label="Mudar o tema">${ic("sun")}</button>`;
  if (typed && $("#code")) $("#code").value = typed; ready(); if (opening) $("#code")?.focus(); else if (back) $(back)?.focus(); opening = false;
}
document.body.insertAdjacentHTML("beforeend", '<main class="shell"></main><div class="toasts"></div><nav class="picker" aria-label="Propostas e estados"></nav>');
document.addEventListener("click", e => { const b = e.target.closest("button, a, input[data-act]"); if (!b) return;
  if (b.dataset.letter) { e.preventDefault(); parent.postMessage({ proposal: b.dataset.letter }, "*"); } else if (b.dataset.scene) { scene = b.dataset.scene; SCENES[scene][1](); draw(); } else if ("theme" in b.dataset) document.documentElement.classList.toggle("light"); else if (ACTS[b.dataset.act]) { ACTS[b.dataset.act](b); draw(); } });
document.addEventListener("input", e => { if (e.target.id === "code") ready(); });
document.addEventListener("keydown", e => { if (e.key === "Escape" && S.step === "window") { ACTS.cancel(); draw(); } });
document.addEventListener("submit", e => { e.preventDefault();
  if ("word" in e.target.dataset) { const word = e.target.word.value.trim(); if (!/^\p{L}+$/u.test(word)) return toast("Escreva uma palavra, só com letras"); S.word = word; S.step = "done"; return draw(); }
  if ($("#code").value.replace(/\D/g, "") === code) { S.given = { ...S.want }; S.step = "linked"; blocked = false; bad = ""; return draw(); }
  tries--; code = fresh(); paused = tries < 1; bad = paused ? "Três códigos errados. Espere um minuto e volte a pedir." : `Não é esse. ${THERE} mostra agora outro código.`; $("#code").value = ""; draw(); if (!paused) $("#code").focus(); });

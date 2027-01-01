// Troca de ecrã, tema e proposta; e o que as três fazem com os dispositivos.
const app = document.createElement("main"), VIEWS = {}, ACTS = {}; app.id = "app"; document.body.append(app);
const NAMES = [["entrar", "Entrar"], ["inicio", "Início"], ["wifi", "Wi-Fi"], ["voucher", "Criar voucher"], ["tudo", "Tudo"]];
const esc = text => String(text).replace(/[&<>"]/g, c => `&#${c.charCodeAt(0)};`), ico = key => `<span class="ic">${ICONS[key]}</span>`;
const keep = { get: () => { try { return JSON.parse(sessionStorage.panel || "{}"); } catch { return {}; } }, set: v => { try { sessionStorage.panel = JSON.stringify({ ...keep.get(), ...v }); } catch { /* sem memória, começa na entrada */ } } };
let view = keep.get().view || "inicio", chosen = null, space = null;
const sun = (size, label = "Bindnet, início", act = "home") => `<button class="sun" style="--d:${size}" data-act="${act}" aria-label="${label}"><i></i><i></i><i></i><img class="logo" src="${LOGO}" alt=""></button>`;
const spaceOf = key => SPACES.find(s => s.key === key), dev = id => DEVICES.find(d => d.id === id);
const speed = d => d.blocked ? "Bloqueado" : d.paused ? "Em pausa" : d.rate ? d.rate.toFixed(1).replace(".", ",") + " Mbit/s" : "Parado";
const capText = d => d.cap ? `Até ${d.cap} Mbit/s` : "Sem limite";
const lasts = h => h < 24 ? `${h} ${h === 1 ? "hora" : "horas"}` : h % 168 === 0 ? `${h / 168} ${h === 168 ? "semana" : "semanas"}` : `${Math.round(h / 24)} ${h < 48 ? "dia" : "dias"}`;
function draw(still) { const at = scrollY; app.className = "v-" + view + (still ? " still" : ""); app.innerHTML = VIEWS[view](); AFTER?.(); bar(); if (still) scrollTo(0, at); else scrollTo(0, 0); }
function go(to) { view = to; chosen = null; if (to === "inicio") space = null; keep.set({ view }); draw(); }
let timer, AFTER = null;
function say(text, undo) { document.querySelector(".said")?.remove(); const box = document.createElement("div"); box.className = "said"; box.setAttribute("role", "status"); box.innerHTML = `<span>${esc(text)}</span>${undo ? "<button>Anular</button>" : ""}`; document.body.append(box); box.querySelector("button")?.addEventListener("click", () => { undo(); box.remove(); draw(true); }); clearTimeout(timer); timer = setTimeout(() => box.remove(), 5000); }
function bar() {
  let box = document.querySelector(".pbar"); if (!box) { box = document.createElement("nav"); box.className = "pbar"; box.setAttribute("aria-label", "Propostas"); document.body.append(box); }
  const mine = document.title.split(" ")[1].toLowerCase(), light = document.documentElement.classList.contains("light");
  box.innerHTML = [...(window.LETTERS || "abc")].map(l => `<button data-letter="${l}" aria-pressed="${l === mine}">${l.toUpperCase()}</button>`).join("") + "<i></i>" + NAMES.map(([k, n]) => `<button data-view="${k}" aria-pressed="${k === view}">${n}</button>`).join("") + `<i></i><button class="ic" data-theme aria-label="Mudar o tema">${ICONS[light ? "moon" : "sun"]}</button>`;
}
Object.assign(ACTS, {
  home: () => go("inicio"), enter: () => go("inicio"), all: () => go("tudo"), voucher: () => go("voucher"), wifi: () => go("wifi"),
  space: b => { space = b.dataset.key; view = "inicio"; draw(); },
  page: b => b.dataset.name === "Wi-Fi" ? go("wifi") : say(KEPT[b.dataset.name] || `«${b.dataset.name}» desenha-se depois da escolha`),
  topic: b => b.dataset.name === "Vouchers" ? go("voucher") : b.dataset.name === "Dispositivos" ? null : say(`«${b.dataset.name}» desenha-se depois da escolha`),
  device: b => { const id = +b.dataset.id; chosen = chosen === id ? null : id; draw(true); }, shut: () => { chosen = null; draw(true); },
  pause: b => { const d = dev(+b.dataset.id); d.paused = !d.paused; draw(true); say(d.paused ? `${d.name} em pausa` : `${d.name} com internet`, () => { d.paused = !d.paused; }); },
  block: b => { const d = dev(+b.dataset.id); d.blocked = !d.blocked; draw(true); say(d.blocked ? `${d.name} bloqueado` : `${d.name} desbloqueado`, () => { d.blocked = !d.blocked; }); },
  more: () => say("Detalhes, perfil e histórico desenham-se depois da escolha"),
  pick: b => { draft[b.dataset.field] = +b.dataset.value; draw(true); },
  count: b => { draft.count = Math.min(50, Math.max(1, draft.count + +b.dataset.by)); draw(true); },
  make: () => { say(draft.count > 1 ? `${draft.count} vouchers criados` : "Voucher criado"); setTimeout(() => go("wifi"), 900); },
  answer: b => { spaceOf("nos").ask = 0; draw(true); say(b.dataset.yes ? "Escritório emparelhado" : "Pedido recusado", () => { spaceOf("nos").ask = 1; }); },
});
document.addEventListener("click", event => {
  const b = event.target.closest("button"); if (!b) return;
  if (b.dataset.letter) parent.postMessage({ proposal: b.dataset.letter }, "*");
  else if (b.dataset.view) go(b.dataset.view);
  else if ("theme" in b.dataset) { document.documentElement.classList.toggle("light"); keep.set({ light: document.documentElement.classList.contains("light") }); bar(); AFTER?.(); }
  else if (b.dataset.act) { event.preventDefault(); ACTS[b.dataset.act](b); }
});
document.addEventListener("submit", event => event.preventDefault());
document.addEventListener("keydown", event => { if (event.key === "Escape" && chosen !== null) ACTS.shut(); });
// Limite de velocidade: muda ao arrastar, sem redesenhar.
document.addEventListener("input", event => {
  const box = event.target; if (box.dataset.cap) { const d = dev(+box.dataset.cap); d.cap = +box.value >= 100 ? 0 : +box.value; document.querySelectorAll("[data-cap-text]").forEach(t => t.textContent = capText(d)); }
  if (box.dataset.field) draft[box.dataset.field] = box.type === "range" ? +box.value : box.value;
  if (box.dataset.find !== undefined) { const q = box.value.trim().toLowerCase(); document.querySelectorAll("[data-words]").forEach(x => x.hidden = !x.dataset.words.toLowerCase().includes(q)); document.querySelectorAll("[data-set]").forEach(x => x.hidden = !x.querySelector("[data-words]:not([hidden])")); }
});
if (keep.get().light) document.documentElement.classList.add("light");
// As velocidades mexem-se no sítio, sem redesenhar a página.
setInterval(() => DEVICES.forEach(d => { if (!d.rate || d.paused || d.blocked) return; d.rate = Math.max(.2, d.rate * (.9 + Math.random() * .2)); document.querySelectorAll(`[data-rate="${d.id}"]`).forEach(x => x.textContent = speed(d)); }), 1500);
const capBar = d => `<label class="cap"><span>Velocidade <b data-cap-text>${capText(d)}</b></span><input type="range" min="1" max="100" value="${d.cap || 100}" data-cap="${d.id}" aria-label="Limite de velocidade"></label>`;

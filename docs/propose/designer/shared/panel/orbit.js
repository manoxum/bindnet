// A · Órbita.
const spot = (n, all, turn = -90) => { const a = (turn + n * 360 / all) * Math.PI / 180; return `--x:${Math.cos(a).toFixed(3)};--y:${Math.sin(a).toFixed(3)};--n:${n}`; };
const planet = (act, data, hue, icon, name, note, place, extra = "", size = "") => `<button class="planet" data-act="${act}" ${data} style="--h:${hue};${place};${size}"><span class="ball ${extra.includes("off") ? "off" : ""}">${ico(icon)}${extra.replace("off", "")}</span><strong>${name}</strong><small ${data.includes("data-id") ? `data-rate="${data.match(/\d+/)[0]}"` : ""}>${note}</small></button>`;
const spark = (hue, place, n) => `<span class="spark" style="--h:${hue};${place};animation-delay:${-n * .7}s"></span>`;
const rings = '<span class="ring"></span><span class="ring" style="--k:.66"></span><span class="ring" style="--k:1.36"></span>';
const ask = () => spaceOf("nos").ask ? `<div class="asks" role="status"><span>«Escritório» quer emparelhar</span><button data-act="answer" data-yes="1">Aceitar</button><button data-act="answer">Recusar</button></div>` : "";
const corner = text => `<header class="corner">${sun("3rem")}<h1>${text}</h1></header>`;
const top3 = `<div class="tr"><button class="glass" data-act="all">${ico("search")}<span class="hide-sm">Procurar</span></button></div>`;

VIEWS.inicio = () => {
  if (space) { const s = spaceOf(space), turn = -90;
    return `<section class="orbit">${corner("Início")}${top3}${rings}${s.pages.map((p, n) => spark(s.hue, spot(n, s.pages.length, turn), n)).join("")}
    <div class="mid" style="--h:${s.hue}"><span class="ball" style="--s:9rem;--n:0">${ico(s.icon)}</span><div><h2>${s.name}</h2><small>${s.say}</small></div></div>
    ${s.pages.map((p, n) => planet("page", `data-name="${p[0]}"`, s.hue, p[1], p[0], p[2], spot(n, s.pages.length, turn), "", "--s:4.6rem")).join("")}</section>`; }
  return `<section class="orbit">${ask()}${rings}${top3}${SPACES.map((s, n) => spark(s.hue, spot(n, 6, -60), n)).join("")}
  <div class="mid">${sun("10.5rem", "Bindnet, ver a rede", "wifi")}<div><h2>Tudo ligado</h2><small>7 dispositivos · 3 nós</small></div></div>
  ${SPACES.map((s, n) => planet("space", `data-key="${s.key}"`, s.hue, s.icon, s.name, s.live, spot(n, 6, -60), s.ask ? "<b>1</b>" : "")).join("")}</section>`;
};
VIEWS.wifi = () => {
  const d = chosen && dev(chosen), all = DEVICES.length;
  return `<section class="orbit ${d ? "focus" : ""}">${corner("Wi-Fi")}<div class="tr"><button class="glass go" data-act="voucher">${ico("ticket")}Voucher</button></div>${rings}
  ${DEVICES.map((x, n) => x.rate && !x.paused && !x.blocked ? spark(x.hue, spot(n, all), n) : "").join("")}
  ${d ? `<div class="mid">${dial("cap", d.cap || 100, 1, 100, `<span class="ball" style="--s:3.4rem;--h:${d.hue};animation:none">${ico(d.icon)}</span><strong data-dial-text style="font-size:1.3rem">${capText(d)}</strong><small>${d.name}</small>`)}
    <div class="set"><button class="glass" data-act="pause" data-id="${d.id}" aria-pressed="${!!d.paused}">${ico(d.paused ? "play" : "pause")}${d.paused ? "Retomar" : "Pausar"}</button><button class="glass bad" data-act="block" data-id="${d.id}">${ico("ban")}${d.blocked ? "Desbloquear" : "Bloquear"}</button><button class="glass" data-act="more" aria-label="Mais">${ico("more")}</button><button class="glass" data-act="shut" aria-label="Fechar">${ico("close")}</button></div></div>`
    : `<div class="mid">${sun("8rem", "Atualizar", "shut")}<div><h2>Casa</h2><small>73 Mbit/s · 18 GB hoje</small></div></div>`}
  ${DEVICES.map((x, n) => planet("device", `data-id="${x.id}"`, x.hue, x.icon, x.name, speed(x), spot(n, all), x.paused || x.blocked ? "off" : "", `--s:${(3.3 + Math.sqrt(x.rate) * .38).toFixed(2)}rem`)).join("")}
  <div class="foot">${d ? "" : WIFI_TOPICS.slice(1).map(t => `<button class="glass" data-act="topic" data-name="${t[0]}">${ico(t[1])}<span class="hide-sm">${t[0]}</span></button>`).join("")}</div></section>`;
};
// Anel: 300 graus, com a abertura em baixo.
const arc = (from, to) => { const p = a => [100 + 86 * Math.sin(a * Math.PI / 180), 100 - 86 * Math.cos(a * Math.PI / 180)].map(v => v.toFixed(1)).join(" "); return `M${p(from)}A86 86 0 ${to - from > 180 ? 1 : 0} 1 ${p(to)}`; };
const turnOf = (v, min, max) => -150 + 300 * (v - min) / (max - min);
const face = (v, min, max) => { const a = turnOf(v, min, max), r = a * Math.PI / 180; return `<path class="track" d="${arc(-150, 150)}" fill="none" stroke-width="9" stroke-linecap="round"/><path class="arc" d="${arc(-150, Math.max(a, -149.5))}" fill="none" stroke-width="9" stroke-linecap="round"/>${max < 10 ? LENGTHS.map((_, i) => { const t = turnOf(i, min, max) * Math.PI / 180; return `<circle class="stop" cx="${100 + 72 * Math.sin(t)}" cy="${100 - 72 * Math.cos(t)}" r="1.8"/>`; }).join("") : ""}<circle class="knob" cx="${100 + 86 * Math.sin(r)}" cy="${100 - 86 * Math.cos(r)}" r="10" stroke-width="4"/>`; };
function dial(kind, v, min, max, inside) { return `<div class="dial" role="slider" tabindex="0" data-dial="${kind}" data-min="${min}" data-max="${max}" data-v="${v}" aria-valuemin="${min}" aria-valuemax="${max}" aria-valuenow="${v}" aria-label="${kind === "cap" ? "Limite de velocidade" : "Duração"}"><svg class="face" viewBox="0 0 200 200">${face(v, min, max)}</svg><div class="in">${inside}</div></div>`; }
function turn(el, v) { const min = +el.dataset.min, max = +el.dataset.max; v = Math.min(max, Math.max(min, Math.round(v))); el.dataset.v = v; el.setAttribute("aria-valuenow", v); el.querySelector(".face").innerHTML = face(v, min, max); const text = el.querySelector("[data-dial-text]"); if (el.dataset.dial === "cap") { const d = dev(chosen); d.cap = v === max ? 0 : v; text.textContent = capText(d); } else { draft.hours = v; text.textContent = LENGTHS[v][0]; } el.setAttribute("aria-valuetext", text.textContent); }
let held = null;
const aim = event => { const box = held.getBoundingClientRect(), a = Math.atan2(event.clientX - box.left - box.width / 2, box.top + box.height / 2 - event.clientY) * 180 / Math.PI, min = +held.dataset.min, max = +held.dataset.max; turn(held, min + (Math.min(150, Math.max(-150, a)) + 150) / 300 * (max - min)); };
document.addEventListener("pointerdown", event => { held = event.target.closest(".dial"); if (held) { event.preventDefault(); held.focus(); aim(event); } });
document.addEventListener("pointermove", event => held && aim(event)); document.addEventListener("pointerup", () => held = null);
document.addEventListener("keydown", event => { const el = event.target.closest?.(".dial"), by = { ArrowUp: 1, ArrowRight: 1, ArrowDown: -1, ArrowLeft: -1 }[event.key]; if (el && by) { event.preventDefault(); turn(el, +el.dataset.v + by); } });

const chips = (field, all) => `<div class="set" role="group">${all.map(([name, value]) => `<button class="glass" data-act="pick" data-field="${field}" data-value="${value}" aria-pressed="${draft[field] === value}">${name}</button>`).join("")}</div>`;
VIEWS.voucher = () => `<section class="making">${corner("Voucher")}<div class="tr"><button class="glass" data-act="wifi" aria-label="Fechar">${ico("close")}</button></div>
  ${dial("hours", draft.hours, 0, 5, `<small>Internet durante</small><strong data-dial-text>${LENGTHS[draft.hours][0]}</strong>`)}
  <div class="sets">${chips("profile", PROFILES.map((p, n) => [p, n]))}${chips("credit", CREDITS)}
  <div class="set"><span class="count"><button class="glass" data-act="count" data-by="-1" aria-label="Menos um">${ico("minus")}</button><b>${draft.count}</b><button class="glass" data-act="count" data-by="1" aria-label="Mais um">${ico("plus")}</button></span><button class="glass go" data-act="make">${ico("ticket")}Criar ${draft.count > 1 ? draft.count + " vouchers" : "voucher"}</button><button class="glass" data-act="more" aria-label="Validade e nota">${ico("more")}</button></div></div></section>`;
VIEWS.entrar = () => `<section class="gate">${sun("11rem")}<form>
  <label class="field"><input aria-label="Utilizador" placeholder="Utilizador" autocomplete="off"></label><label class="field"><input type="password" aria-label="Senha" placeholder="Senha" autocomplete="off"></label><button class="glass go" data-act="enter">Entrar</button></form></section>`;
VIEWS.tudo = () => `<section class="sky">${corner("Tudo")}<label class="field">${ico("search")}<input data-find placeholder="Procurar" aria-label="Procurar"></label>
  ${SPACES.map(s => `<div class="sys" data-set style="--h:${s.hue}"><div class="row"><span class="ball">${ico(s.icon)}</span><strong>${s.name}</strong></div><div class="moons">${s.pages.map(p => `<button class="moon" data-words="${s.name} ${p[0]}" data-act="page" data-name="${p[0]}"><span class="ball">${ico(p[1])}</span><span>${p[0]}<small>${p[2]}</small></span></button>`).join("")}</div></div>`).join("")}</section>`;
draw();

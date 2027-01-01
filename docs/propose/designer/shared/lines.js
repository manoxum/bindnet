// Três maneiras, conforme o que há para mostrar: `plain` resolve-se na linha; `item` abre por baixo dela, para poucas opções;
// `line` abre o painel ao lado, só para muitos dados.
const face = (icon, name, note, tile) => `<span class="tile" ${tile}>${ic(icon)}</span><span class="grow"><span>${name}</span><span class="small dim cut">${note}</span></span>`;
const line = (see, icon, name, note) => `<div class="line"><button data-act="see" data-see="${see}">${face(icon, name, note, "")}<span class="turn" style="margin-right:.1rem">${ic("right")}</span></button></div>`;
const plain = (icon, name, note, side, tile = "") => `<div class="item"><div class="line"><span class="row grow" style="gap:.9rem;padding:.8rem 0 .8rem .9rem">${face(icon, name, note, tile)}</span>${side}</div></div>`;
const open = new Set();
const item = (key, icon, name, note, side = "", tile = "") => { const on = open.has(key), [kind, id] = key.split(":"); return `<div class="item ${on ? "on" : ""}" data-item="${key}"><div class="line"><button data-act="unfold" data-key="${key}" aria-expanded="${on}">${face(icon, name, note, tile)}</button>${side}<button class="turn" data-act="unfold" data-key="${key}" tabindex="-1" aria-hidden="true">${ic("down")}</button></div><div class="fold ${on ? "on" : ""}"><div><div class="in">${INSIDE[kind](id)}</div></div></div></div>`; };
const fold = (box, on) => { box.classList.toggle("on", on); $(".fold", box).classList.toggle("on", on); $("[aria-expanded]", box).setAttribute("aria-expanded", on); on ? open.add(box.dataset.item) : open.delete(box.dataset.item); };
ACT.unfold = b => { const box = b.closest(".item"), on = !box.classList.contains("on"); $$(".item.on", box.parentNode).forEach(x => fold(x, false)); fold(box, on); };

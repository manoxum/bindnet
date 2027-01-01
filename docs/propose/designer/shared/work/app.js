// Monta a página e liga o rato, o teclado e o arrastar.
const STATES = { normal: 'Normal', off: 'Sem ligação', ro: 'Só ver', empty: 'Pasta vazia', link: 'Página do link' };
const linked = () => S.link || S.state === 'link'; // S.link: a página é só a do link público
let draws = null, moving = null;
const focusKey = el => !el || el === document.body ? '' : ['search', 'rename', 'act', 'id', 'p', 'view', 'sort', 'type', 'v', 'n', 'path'].filter(k => el.dataset?.[k] !== undefined).map(k => `[data-${k}${el.dataset[k] === '' ? '' : `="${CSS.escape(el.dataset[k])}"`}]`).join('') + (el.matches?.('.item') ? '.item' : '');
function paint(fresh = false) {
  const was = document.activeElement, box = was?.closest?.('#app .zone'), find1 = was?.closest?.('#app') ? focusKey(was) : '', caret = was?.selectionStart, tops = $$('.items').map(x => [x.scrollTop, x.scrollLeft]);
  $('#app').innerHTML = draws() + queue(); $('#app').classList.toggle('enter', fresh);
  $$('.items').forEach((x, i) => tops[i] && ([x.scrollTop, x.scrollLeft] = tops[i])); $$('.items.cols, .crumbs').forEach(x => x.scrollLeft = x.scrollWidth);
  $$('.zone').forEach(z => { if (!$('.item[tabindex="0"]', z)) $('.item', z)?.setAttribute('tabindex', 0); });
  if (find1) { const back = $((box ? `.zone[data-zone="${box.dataset.zone}"] ` : '') + find1) ?? $('.zone.now .item[tabindex="0"]'); back?.focus({ preventScroll: true }); if (caret != null && back?.matches('input')) back.setSelectionRange(caret, caret); }
  $('[data-act=state]').textContent = STATES[S.state]; tick(0);
}
const section = (n, html) => `<section class="zone ${S.now === n ? 'now' : ''}" data-zone="${n}" data-drop aria-label="${place(S.zones[n].id).name}">${html}</section>`;
function tick(step) {
  let ended = null, rate = 0, left = 0;
  for (const j of S.jobs) {
    if (step && j.state === 'on' && !(S.state === 'off' && j.to !== 'here')) { j.done += j.speed * step; if (j.done >= j.bytes) { finish(j); ended = j; } }
    const bar = $(`[data-job="${j.n}"]`), text = $(`[data-left="${j.n}"]`), part = Math.min(1, j.done / j.bytes);
    if (bar) { bar.style.width = part * 100 + '%'; bar.parentNode.setAttribute('aria-valuenow', Math.round(part * 100)); }
    if (text) text.textContent = j.state === 'done' ? size(j.bytes) : j.state === 'held' ? 'Em pausa' : `${Math.round(part * 100)}% · ${Math.max(1, Math.ceil((j.bytes - j.done) / j.speed))} s`;
    if (j.state === 'on') { rate += j.speed; left = Math.max(left, (j.bytes - j.done) / j.speed); }
  }
  const sum = $('[data-total]'); if (sum) sum.textContent = rate ? `${size(rate)}/s · faltam ${Math.max(1, Math.ceil(left))} s` : '';
  if (ended) { if (!$('.rename')) paint(); say(`${ended.move ? 'Movido' : 'Copiado'}: ${ended.name}`); }
}
const zoneOf = el => { const box = el.closest?.('.zone'); if (box && S.now !== +box.dataset.zone) { S.now = +box.dataset.zone; $$('.zone').forEach(x => x.classList.toggle('now', x === box)); } return Z(); };
function pick(z, f, e) {
  const k = key(f.id, f.p), all = shown(z).map(x => key(x.id, x.p));
  if (e.shiftKey && z.from) { const [a, b] = [all.indexOf(z.from), all.indexOf(k)].sort((x, y) => x - y); z.sel = new Set(all.slice(Math.max(a, 0), b + 1)); }
  else if (e.ctrlKey || e.metaKey) { z.sel.has(k) ? z.sel.delete(k) : z.sel.add(k); z.from = k; } else { z.sel = new Set([k]); z.from = k; } z.at = k; paint();
}
function begin(look1, all = 'abcdef') {
  draws = look1; try { document.documentElement.classList.toggle('light', localStorage.proposta === 'light'); } catch { /* sem memória */ }
  const here = document.title[9].toLowerCase();
  document.body.innerHTML = `<main id="app"></main><div class="look" hidden></div><div class="veil" data-act="no" hidden></div><div class="dialog" role="alertdialog" aria-modal="true" hidden></div><div class="menu" role="menu" hidden></div><div class="toasts"></div><div class="ghost" hidden></div>
    <div class="picker">${[...window.LETTERS ?? all].map(x => `<a href="../index.html#${x}" data-proposal="${x}" ${here === x ? 'aria-current="page"' : ''} aria-label="Proposta ${x.toUpperCase()}">${x.toUpperCase()}</a>`).join('')}<button data-act="state" class="tog" title="Trocar o estado"></button><button data-act="theme" aria-label="Claro ou escuro" title="Claro ou escuro">${ic('sun')}</button></div>`;
  paint(true); let last = performance.now(); setInterval(() => { const now = performance.now(); tick(Math.min(1, (now - last) / 1000)); last = now; }, 200);
  addEventListener('click', e => {
    const jump = e.target.closest('[data-proposal]'); if (jump && parent !== window) { e.preventDefault(); return parent.postMessage({ proposal: jump.dataset.proposal }, '*'); }
    const way = e.target.closest('[data-way]'); if (way) { e.preventDefault(); if (way.type === 'submit' && !$('.dialog form').reportValidity()) return; const then = asked; const v = way.dataset.way; then?.(v); return unask(); }
    const b = e.target.closest('[data-act]'), inMenu = e.target.closest('.menu'), z = zoneOf(e.target); if (!inMenu && shutMenu() && !b) return;
    if (b) { if (b.disabled) return; if (inMenu) shutMenu(); return ACT[b.dataset.act](b, z, e); }
    if (e.target === $('.look')) return ACT.shut(); const row = e.target.closest('.item'); if (!row || e.target.closest('input')) { if (e.target.closest('.items') && z.sel.size) { z.sel.clear(); paint(); } return; }
    const f = cell(row), plain = !e.ctrlKey && !e.metaKey && !e.shiftKey; if (plain && (e.target.closest('.nm, .tile') || z.view === 'cols' && !z.q && !z.type || matchMedia('(pointer: coarse)').matches)) return enter(z, f); pick(z, f, e);
  });
  addEventListener('dblclick', e => { const row = e.target.closest('.item'); if (row && !e.target.closest('.nm, .tile, .box, button, input')) enter(Z(), cell(row)); });
  addEventListener('focusin', e => zoneOf(e.target));
  addEventListener('contextmenu', e => { const box = e.target.closest('.zone .items, .zone .void'); if (!box) return; e.preventDefault(); const z = zoneOf(e.target), row = e.target.closest('.item'); if (row && !z.sel.has(key(row.dataset.id, row.dataset.p))) { z.sel = new Set([z.at = key(row.dataset.id, row.dataset.p)]); paint(); } openMenu(row ? fileMenu(z, chosen(z)) : folderMenu(z), e.clientX, e.clientY); });
  addEventListener('input', e => { if (e.target.matches('[data-search]')) { const z = Z(); z.q = e.target.value; z.sel.clear(); paint(); } });
  addEventListener('focusout', e => { if (e.target.matches?.('[data-rename]') && Z().editing && e.target.isConnected) { const f = cell(e.target), v = e.target.value; setTimeout(() => Z().editing && rename(Z(), f, v)); } });
  keys(); drags();
}

// O estado, os gestos e o teclado das páginas públicas. A proposta só dá o desenho.
let paint = () => {}, show = 0;
const toast = (text, icon = 'save') => { const one = document.createElement('div'); one.className = 'toast2'; one.setAttribute('role', 'status'); one.innerHTML = `${ic(icon)}<span>${esc(text)}</span>`; $('.toasts2').replaceChildren(one); setTimeout(() => one.remove(), 2800); };
function bring(list, name) { if (out()) return toast('O dono está desligado', 'info'); if (!list.length) return; toast(list.length === 1 ? `A descarregar «${base(list[0].p)}»` : `A descarregar «${name}.zip» · ${count(list)}`); }
const stop = () => { clearInterval(show); V.slides = false; };
function step(n, only = '') { const list = near(); let at = list.findIndex(f => f.p === V.look), left = list.length; do at = (at + n + list.length) % list.length; while (only && kind(list[at]) !== only && --left); V.look = list[at].p; V.playing = false; paint(); }
const ACT = {
  into: b => { Object.assign(V, { path: b.dataset.p, q: '', type: '', look: '' }); V.sel.clear(); paint(true); }, look: b => { V.look = b.dataset.p; V.playing = false; stop(); paint(); },
  shut: () => { stop(); const was = V.look; V.look = ''; paint(); $(`[data-act=look][data-p="${CSS.escape(was)}"]`)?.focus(); }, step: b => { stop(); step(+b.dataset.n); }, play: () => { V.playing = !V.playing; paint(); },
  slides: () => { if (V.slides) { stop(); return paint(); } const first = near().find(f => kind(f) === 'image'); if (!first) return; if (kind(named(V.look) ?? { p: '' }) !== 'image') V.look = first.p; V.slides = true; show = setInterval(() => step(1, 'image'), 2600); paint(); },
  tick: (b, e) => { const p = b.dataset.p, all = (V.wall ?? shown()).map(f => f.p), on = !V.sel.has(p); const [x, y] = [all.indexOf(V.from), all.indexOf(p)].sort((a, c) => a - c); for (const one of e.shiftKey && x >= 0 ? all.slice(x, y + 1) : [p]) on ? V.sel.add(one) : V.sel.delete(one); V.from = p; paint(); },
  every: () => { for (const f of V.wall ?? shown()) V.sel.add(f.p); paint(); }, none: () => { V.sel.clear(); paint(); }, some: () => { bring(picked(), SHARE); V.sel.clear(); paint(); }, all: () => bring(files(), SHARE),
  bring: b => { const f = named(b.dataset.p); bring(f ? [f] : within(b.dataset.p), base(b.dataset.p)); }, newtab: b => toast(`«${base(b.dataset.p)}» abre noutro separador`, 'open'),
  view: b => { V.view = b.dataset.v; paint(); }, type: b => { V.type = V.type === b.dataset.v ? '' : b.dataset.v; V.q = ''; V.view = V.type === 'image' ? 'grid' : 'list'; V.sel.clear(); paint(true); }, tab: b => { V.tab = b.dataset.v; paint(true); },
  clear: () => { V.q = V.type = ''; paint(); }, retry: () => { V.state = Object.keys(SCREENS[V.screen].states)[0]; paint(true); toast('Ligado outra vez', 'check'); }, goto: b => $(`#${CSS.escape(b.dataset.v)}`)?.scrollIntoView({ behavior: 'smooth' }),
  screen: b => turn(b.dataset.v), state: () => { const k = Object.keys(SCREENS[V.screen].states); turn(V.screen, k[(k.indexOf(V.state) + 1) % k.length]); },
  theme: () => { const light = document.documentElement.classList.toggle('light'); try { localStorage.proposta = light ? 'light' : 'dark'; } catch { /* sem memória */ } } };
function turn(screen, state) { stop(); Object.assign(V, { screen, state: state ?? Object.keys(SCREENS[screen].states)[0], path: '', q: '', type: '', look: '', playing: false }); V.sel.clear(); paint(true); }
function begin(page, letters) {
  try { document.documentElement.classList.toggle('light', localStorage.proposta === 'light'); } catch { /* sem memória */ }
  const here = document.title[9];
  document.body.innerHTML = `<div class="trial" aria-label="Controlos da proposta">${[...letters].map(x => `<a href="../index.html#${x.toLowerCase()}" data-proposal="${x.toLowerCase()}" ${x === here ? 'aria-current="page"' : ''}>${x}</a>`).join('')}<span class="seg">${Object.entries(SCREENS).map(([k, x]) => `<button data-act="screen" data-v="${k}">${x.name}</button>`).join('')}</span><button data-act="state" class="btn sm quiet" title="Trocar o estado"></button>${round('theme', 'Claro ou escuro', 'sun', 'quiet sm')}</div><main id="page"></main><div class="toasts2"></div>`;
  paint = (fresh = false) => {
    const was = document.activeElement, inPage = was?.closest('#page'), at = was?.selectionStart, find = !inPage ? '' : was.matches('[data-search]') ? '[data-search]' : was.dataset.act ? `[data-act="${was.dataset.act}"]${['p', 'v', 'n'].filter(k => was.dataset[k] !== undefined).map(k => `[data-${k}="${CSS.escape(was.dataset[k])}"]`).join('')}` : '', tops = $$('[data-keep]').map(x => x.scrollTop), full = !!$('.full'), y = scrollY;
    $('#page').className = `${V.screen} s-${V.state} ${fresh ? 'fresh' : ''}`; $('#page').innerHTML = gate() || page(); if (!fresh) { $$('[data-keep]').forEach((x, i) => x.scrollTop = tops[i] ?? 0); scrollTo(0, y); } else scrollTo(0, 0);
    $$('.strip [aria-current]').forEach(x => x.scrollIntoView({ inline: 'center', block: 'nearest' })); $$('[data-act=screen]').forEach(x => x.setAttribute('aria-pressed', x.dataset.v === V.screen)); $('[data-act=state]').textContent = SCREENS[V.screen].states[V.state];
    const box = find && $(find); if (box) { box.focus({ preventScroll: true }); if (box.matches('input') && at != null) box.setSelectionRange(at, at); } if ($('.full')) { for (const x of $('#page').children) x.inert = !x.matches('.full'); if (!full) $('.full [data-act=shut]').focus(); } if (V.state === 'lock') $('[data-pass]').focus();
  };
  addEventListener('click', e => { const jump = e.target.closest('[data-proposal]'); if (jump && parent !== window) { e.preventDefault(); return parent.postMessage({ proposal: jump.dataset.proposal }, '*'); } const b = e.target.closest('[data-act]'); if (b && !b.disabled) ACT[b.dataset.act](b, e); });
  addEventListener('input', e => { if (e.target.matches('[data-search]')) { V.q = e.target.value; V.look = ''; V.sel.clear(); paint(); } }); addEventListener('change', e => { if (e.target.matches('[data-sort]')) { V.sort = e.target.value; paint(); } });
  addEventListener('submit', e => { e.preventDefault(); const box = $('[data-pass]'); if (!box.value) return; if (box.value === 'errada') { $('.wrong2').hidden = false; return box.select(); } ACT.retry(); });
  addEventListener('keydown', e => { if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'f' && $('[data-search]') && !V.look) { e.preventDefault(); return $('[data-search]').focus(); } if (e.target.matches?.('input, select')) { if (e.key === 'Escape' && V.q) { V.q = ''; paint(); } return; }
    if (e.key === 'Escape') V.look ? ACT.shut() : V.sel.size ? ACT.none() : V.type ? ACT.clear() : V.path && ACT.into({ dataset: { p: up(V.path) } }); if (V.look && e.key === 'ArrowRight') ACT.step({ dataset: { n: 1 } }); if (V.look && e.key === 'ArrowLeft') ACT.step({ dataset: { n: -1 } }); });
  paint(true);
}

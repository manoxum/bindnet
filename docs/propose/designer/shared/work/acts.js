// O que cada botão faz. Recebe o botão e a zona onde está.
draw('start', '<path d="M12 3v9M6.3 7.5a8 8 0 1 0 11.4 0"/>');
const cell = b => ({ ...find(b.dataset.id, b.dataset.p), id: b.dataset.id });
const picks = (z, b) => b?.dataset.p !== undefined && !z.sel.has(key(b.dataset.id, b.dataset.p)) ? [cell(b)] : chosen(z);
function enter(z, f) { if (f.d) { go(z, f.id, f.p); paint(); } else if (z.view === 'cols' && !z.q && !z.type) { z.at = key(f.id, f.p); z.sel = new Set([z.at]); paint(); } else { S.look = key(f.id, f.p); look(); } }
function show(z, id, p) { if (z.id !== id || z.path !== up(p)) go(z, id, up(p)); z.q = z.type = ''; z.at = key(id, p); z.sel = new Set([z.at]); paint(); $(`.zone.now .item[aria-selected=true]`)?.scrollIntoView({ block: 'nearest' }); }
const near = step => { const all = shown(Z()).filter(f => !f.d), at = all.findIndex(f => key(f.id, f.p) === S.look), f = all[(at + step + all.length) % all.length]; if (f) { S.look = key(f.id, f.p); look(); } };
const ACT = {
  go: (b, z) => { go(z, z.id, b.dataset.path); paint(); },
  back: (b, z) => { const to = z.back.pop(); if (!to) return; z.ahead.push([z.id, z.path]); go(z, ...to, false); paint(); },
  ahead: (b, z) => { const to = z.ahead.pop(); if (!to) return; z.back.push([z.id, z.path]); go(z, ...to, false); paint(); },
  up: (b, z) => { if (!z.path) return; const was = z.path; go(z, z.id, up(was)); z.at = key(z.id, was); paint(); },
  places: (b, z, e) => { const r = b.getBoundingClientRect(); openMenu(placesMenu(b.dataset.zone), r.left, r.bottom + 6); },
  place: b => { const z = S.zones[+(b.dataset.zone ?? S.now)]; go(z, b.dataset.id, b.dataset.path ?? ''); paint(); },
  view: (b, z) => { z.view = b.dataset.view; paint(); }, sort: (b, z) => { const k = b.dataset.sort; z.desc = z.sort === k && !z.desc; z.sort = k; paint(); },
  filtering: (b, z) => { z.filtering = !z.filtering; if (!z.filtering) z.type = ''; paint(); }, type: (b, z) => { z.sel.clear(); z.type = b.dataset.type; z.filtering = true; paint(); }, wide: (b, z) => { z.wide = !!b.dataset.v; paint(); }, clear: (b, z) => { z.q = z.type = ''; paint(); },
  tick: (b, z) => { const k = key(b.dataset.id, b.dataset.p); z.sel.has(k) ? z.sel.delete(k) : z.sel.add(k); z.at = z.from = k; paint(); },
  all: (b, z) => { const all = shown(z).map(f => key(f.id, f.p)); z.sel = new Set(all.every(k => z.sel.has(k)) ? [] : all); paint(); }, none: (b, z) => { z.sel.clear(); paint(); },
  enter: (b, z) => enter(z, cell(b)), info: b => { const f = cell(b); dialog(esc(base(f.p)), facts(f), [['ok', 'Fechar', 'main']], () => {}); $('.dialog [data-act=no]').remove(); },
  menu: (b, z) => { const r = b.getBoundingClientRect(), k = key(b.dataset.id, b.dataset.p); if (!z.sel.has(k)) { z.sel = new Set([k]); z.at = k; paint(); } openMenu(fileMenu(z, chosen(z)), r.right - 250, r.bottom + 4); },
  copy: (b, z) => { const items = chosen(z); if (items.length) { S.clip = { items, move: false }; paint(); say(`${plural(items.length, 'item copiado', 'itens copiados')}: cole onde quiser`, 'copy'); } },
  cut: (b, z) => { const items = chosen(z); if (items.length && !items.some(f => locked(zone(f.id)))) { S.clip = { items, move: true }; paint(); } },
  paste: (b, z) => { if (!S.clip) return; const { items, move } = S.clip; if (move) S.clip = null; carry(items.filter(f => find(f.id, f.p)), z.id, z.path, move); },
  give: (b, z) => { const r = b.getBoundingClientRect(); openMenu(giveMenu(z), r.left, r.bottom + 6); }, sendto: b => carry(chosen(Z()), b.dataset.id, b.dataset.path ?? (b.dataset.id === 'here' ? 'Transferências' : '')),
  fetchall: (b, z) => carry(chosen(z).length ? chosen(z) : shown(z), 'here', 'Transferências'),
  newtab: b => say(`Abria «${base(b.dataset.p)}» noutro separador`, 'open'),
  fetch: b => carry([cell(b)], 'here', 'Transferências'), across: (b, z) => carry(chosen(z), other().id, other().path, b.dataset.move === '1'),
  bin: (b, z) => bin(chosen(z)), rename: (b, z) => { z.editing = key(b.dataset.id, b.dataset.p); paint(); const box = $('.rename'), dot = box?.value.lastIndexOf('.'); box?.focus(); box?.setSelectionRange(0, dot > 0 ? dot : box.value.length); },
  mkdir: (b, z) => { if (locked(z)) return; const p = free(z.id, join(z.path, 'Nova pasta')); FS[z.id].push({ p, d: true, t: 0 }); z.at = key(z.id, p); z.sel = new Set([z.at]); ACT.rename({ dataset: { id: z.id, p } }, z); },
  upload: (b, z) => { const box = document.createElement('input'); box.type = 'file'; box.multiple = true; box.onchange = () => take([...box.files], z.id, z.path); box.click(); },
  star: b => { const { id, p } = b.dataset; starred(id, p) ? S.stars = S.stars.filter(x => !(x[0] === id && x[1] === p)) : S.stars.push([id, p]); paint(); say(starred(id, p) ? 'Está nos favoritos' : 'Saiu dos favoritos', 'star'); },
  share: b => dialog('Criar link', `<p class="dim">Quem tiver o link vê e guarda «${esc(base(b.dataset.p))}». Não muda nada aqui.</p><label class="row"><span class="grow">Vale durante</span><select><option>1 dia</option><option>7 dias</option><option>Até eu o apagar</option></select></label>`, [['yes', 'Copiar link', 'main']], () => say('Link copiado', 'link2')),
  reveal: b => { const { id, p } = b.dataset; S.look = null; look(); show(Z(), id, p); }, run: b => say(`Abria «${base(b.dataset.p)}» neste computador`, 'open'), playing: () => say('Reproduzia aqui', 'play'),
  queue: () => { S.open = !S.open; paint(); }, hold: b => { const j = S.jobs.find(x => x.n === +b.dataset.n); j.state = j.state === 'on' ? 'held' : 'on'; paint(); }, tidy: () => { S.jobs = S.jobs.filter(j => j.state !== 'done'); paint(); },
  stop: b => { S.jobs = S.jobs.filter(x => x.n !== +b.dataset.n); paint(); say('Transferência cancelada; nada ficou a meio', 'close'); }, there: b => { const j = S.jobs.find(x => x.n === +b.dataset.n), top = j.files[0]; find(j.to, top.p) ? show(Z(), j.to, top.p) : say('Já não está lá', 'info'); },
  shut: () => { S.look = null; look(); paint(); }, prev: () => near(-1), next: () => near(1), no: unask, pane: b => { S.now = +b.dataset.n; paint(); },
  retry: () => { if (S.state === 'off') S.state = 'normal'; paint(); say(off(Z()) ? 'Ainda sem ligação' : 'Atualizado', off(Z()) ? 'info' : 'check'); }, eject: b => say('Pode tirar a pen', 'pen'),
  theme: () => { const light = document.documentElement.classList.toggle('light'); try { localStorage.proposta = light ? 'light' : 'dark'; } catch { /* sem memória */ } }, state: () => { const all = Object.keys(STATES); S.state = all[(all.indexOf(S.state) + 1) % all.length]; S.now = 0; S.look = null; for (const z of S.zones) { z.sel.clear(); z.at = ''; } if (S.state === 'link') { S.jobs = []; go(S.zones[0], 'atelier', '', false); } paint(true); },
};
/** Ficheiros largados do computador de quem está a ver. */
function take(files, id, path) {
  const to = zone(id); if (!files.length) return; if (locked(to) || off(to)) return say('Aqui não se pode pôr nada', 'lock');
  const ready = files.map(f => ({ p: free(id, join(path, f.name)), s: Math.max(f.size, 1), t: 0, fresh: true })), bytes = ready.reduce((a, f) => a + f.s, 0);
  S.jobs.unshift({ n: ++nextJob, name: files.length === 1 ? files[0].name : plural(files.length, 'ficheiro', 'ficheiros'), from: '', to: id, path, bytes, done: 0, speed: Math.max(bytes / 3, 2 * MB), files: ready, move: false, taken: [], state: 'on' }); S.open = true; paint();
}

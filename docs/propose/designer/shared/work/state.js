// O estado e o que se pode fazer com os ficheiros. Cada zona (`Z`) tem o seu sítio, a sua vista e a sua escolha.
const zone = (id, path = '', view = 'list') => ({ id, path, view, sort: 'name', desc: false, sel: new Set(), at: '', from: '', back: [], ahead: [], q: '', wide: false, type: '', editing: '' });
const S = { zones: [zone('atelier'), zone('here', 'Trabalho')], now: 0, two: false, jobs: [], clip: null, look: null, menu: null, open: true, state: 'normal', stars: [['atelier', 'Catálogo'], ['here', 'Trabalho/Loja nova']] };
const Z = () => S.zones[S.now], other = () => S.zones[1 - S.now], off = z => !place(z.id).on || S.state === 'off' && z.id !== 'here', locked = z => !place(z.id).write || (S.link || ['ro', 'link'].includes(S.state)) && z.id !== 'here';
const key = (id, p) => id + '\n' + p, split = k => k.split('\n');
const ORDER = { name: f => 0, size: (f, id) => -weight(id, f), when: f => f.t, type: f => KIND[kind(f)][0] };
function shown(z) {
  if (off(z) || S.state === 'empty' && z.id !== 'here') return [];
  const q = z.q.trim().toLocaleLowerCase('pt'), fits = f => base(f.p).toLocaleLowerCase('pt').includes(q) && (!z.type || (z.type === 'recent' ? f.t < 7 && !f.d : z.type === 'big' ? f.s > 50 * MB : z.type === 'doc' ? ['pdf', 'office', 'text'].includes(kind(f)) : kind(f) === z.type));
  const any = q || z.type || z.deep, from = any && z.wide ? PLACES.filter(x => x.on).map(x => x.id) : [z.id];
  const all = from.flatMap(id => list(id).filter(f => any ? (id !== z.id || z.wide || !z.path || f.p.startsWith(z.path + '/')) && fits(f) : up(f.p) === z.path).map(f => ({ ...f, id }))).filter(f => !z.deep || !f.d);
  const by = ORDER[z.sort], way = z.desc ? -1 : 1;
  return all.sort((a, b) => (!!b.d - !!a.d) || way * ((x => typeof x === 'string' ? x.localeCompare(by(b, b.id), 'pt') : x - by(b, b.id))(by(a, a.id)) || base(a.p).localeCompare(base(b.p), 'pt', { numeric: true })));
}
// Pelo nome e não pela lista à vista: nas colunas, o escolhido pode estar numa pasta mais acima.
const chosen = z => off(z) ? [] : [...z.sel].map(split).map(([id, p]) => ({ ...find(id, p), id })).filter(f => f.p);
const go = (z, id, path, keep = true) => { if (keep) { z.back.push([z.id, z.path]); z.ahead = []; } Object.assign(z, { id, path, q: '', type: '', at: '', from: '', editing: '' }); z.sel.clear(); };
// Nomes: «Foto (2).jpg» quando se ficam com os dois.
const free = (id, p) => { const e = ext(p), stem = e ? p.slice(0, -e.length - 1) : p; let n = 2, one = p; while (find(id, one)) one = `${stem} (${n++})${e ? '.' + e : ''}`; return one; };
const remove = (id, p) => { const gone = inside(id, p); FS[id] = FS[id].filter(f => !gone.includes(f)); return gone; };
function put(id, files) { for (const f of files) { remove(id, f.p); FS[id].push(f); } }
let nextJob = 0;
/** Copia ou move para um sítio. Pergunta uma vez o que fazer aos que já existem. */
function carry(items, id, path, move = false) {
  const to = { ...zone(id), id };
  if (off(to)) return say(`${place(id).name} está sem ligação`, 'info');
  if (locked(to)) return say(`Em ${place(id).name} só se pode ver`, 'lock');
  items = items.filter(f => !(f.id === id && (up(f.p) === path && move || path === f.p || path.startsWith(f.p + '/'))));
  if (!items.length) return say('Já está nesse sítio', 'info');
  if (move && items.some(f => locked(zone(f.id)))) { move = false; say('De lá só se pode copiar: fica uma cópia', 'info'); }
  const clash = items.filter(f => find(id, join(path, base(f.p))) && !(f.id === id && up(f.p) === path));
  const start = how => { const going = how === 'skip' ? items.filter(f => !clash.includes(f)) : items; if (!going.length) return paint();
    const files = [], taken = new Set();
    for (const f of going) { let root = join(path, base(f.p)); if (how !== 'replace' || f.id === id && up(f.p) === path) root = free(id, root);
      for (const x of inside(f.id, f.p)) files.push({ ...x, p: root + x.p.slice(f.p.length), t: 0, fresh: true }); taken.add(key(f.id, f.p)); }
    const bytes = files.reduce((a, f) => a + (f.s ?? 0), 0);
    S.jobs.unshift({ n: ++nextJob, name: going.length === 1 ? base(going[0].p) : plural(going.length, 'item', 'itens'), from: going[0].id, to: id, path, bytes: Math.max(bytes, 1), done: 0, speed: Math.min(118 * MB, Math.max(bytes / 3, 2 * MB)), files, move, taken: [...taken], state: 'on' });
    S.open = true; for (const z of S.zones) z.sel.clear(); paint(); };
  if (!clash.length) return start('both');
  dialog(clash.length === 1 ? `Já existe «${esc(base(clash[0].p))}»` : `${clash.length} já existem lá`, `<p class="dim">${clash.length < items.length ? 'Os outros seguem na mesma. ' : ''}O que faço com ${clash.length === 1 ? 'este' : 'estes'}?</p>`, [['both', 'Manter os dois', 'main'], ['replace', 'Substituir', 'danger'], ['skip', 'Saltar', '']], start);
}
function finish(job) { job.state = 'done'; job.done = job.bytes; put(job.to, job.files); if (job.move) for (const k of job.taken) remove(...split(k)); }
function bin(items) {
  items = items.filter(f => !locked(zone(f.id))); if (!items.length) return say('Aqui só se pode ver', 'lock');
  const gone = items.map(f => [f.id, remove(f.id, f.p)]); for (const z of S.zones) { z.sel.clear(); z.at = ''; } paint();
  say(items.length === 1 ? `«${base(items[0].p)}» foi para o lixo` : `${items.length} itens foram para o lixo`, 'trash', 'Anular', () => { gone.forEach(([id, files]) => put(id, files)); paint(); });
}
function rename(z, f, name) {
  z.editing = ''; name = name.trim().replaceAll('/', '-'); const to = join(up(f.p), name);
  if (!name || to === f.p) return paint(); if (find(f.id, to)) { say('Já existe um com esse nome', 'info'); return paint(); }
  for (const x of inside(f.id, f.p)) x.p = to + x.p.slice(f.p.length); z.sel = new Set([key(f.id, to)]); z.at = key(f.id, to); paint();
}

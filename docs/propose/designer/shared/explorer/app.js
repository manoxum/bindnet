// O que acontece ao carregar. Cada proposta chama `begin` com a sua disposição.
let paint = () => {}, X = {}, waiting = null, before = null, nextId = 0;
const say = text => { const one = document.createElement('div'); one.className = 'toast'; one.setAttribute('role', 'status'); one.innerHTML = ic('check') + `<span>${esc(text)}</span>`; $('.toasts').append(one); setTimeout(() => one.remove(), 2600); };
function dialog(title, body, yes, then, bad = false) {
  waiting = then; before = document.activeElement;
  $('.dialog').innerHTML = `<form><h2>${title}</h2>${body}<div class="row" style="justify-content:flex-end">${btn('no', 'Cancelar', '', '', 'type="button"')}<button class="btn ${bad ? 'danger' : 'main'}">${yes}</button></div></form>`;
  $('.dialog').classList.add('on'); $('.veil').classList.add('on'); inert(); setTimeout(() => ($('.dialog input') ?? $('.dialog [data-act=no]')).focus(), 60);
}
const unask = () => { $('.dialog').classList.remove('on'); $('.veil').classList.remove('on'); waiting = null; inert(); before?.isConnected && before.focus(); };
const inert = () => { $('#page').inert = !!waiting || $('.lb').childElementCount > 0; $('.lb').inert = !!waiting; };
const ask = (title, current, then) => dialog(title, `<label class="field">${ic('edit')}<input name="v" value="${esc(current)}" maxlength="200" required aria-label="${title}"></label>`, 'Gravar', v => v && then(v));

function transfer(name, p, up) { const u = { id: ++nextId, name, p, up, part: 4 }; S.ups.push(u); paint(); }
function keep(p) { const f = find(p); if (!link() && !saved(p)) S.saved.unshift({ p, s: f.s }); }
const send = (names = ['Foto nova da horta.jpg', 'Notas da rega.txt']) => { if (!write()) return say('Aqui não se podem enviar ficheiros');
  names.forEach(n => { const p = S.path ? `${S.path}/${n}` : n; transfer(n, p, true); S.ups.at(-1).file = { p, s: 1.4 * MB, when: 'agora', added: true }; }); };
const drop = list => { S.all = S.all.filter(f => !list.some(p => f.p === p || f.p.startsWith(p + '/'))); list.forEach(p => S.sel.delete(p)); if (list.includes(S.open)) S.open = ''; };
const remove = list => dialog('Apagar?', `<p class="dim">${list.length > 1 ? `${list.length} ficheiros são apagados` : `«${esc(base(list[0]))}» é apagado`} no computador de origem.</p>`, 'Apagar', () => { drop(list); paint(); say('Apagado'); }, true);
const go = path => { Object.assign(S, { path, q: '', open: '', menu: '', side: 'there' }); S.sel.clear(); paint(true); };

const ACT = {
  no: unask, enter: b => go(b.dataset.p), crumb: b => go(b.dataset.p), up: () => go(parent(S.path)),
  goto: b => { go(parent(b.dataset.p)); $(`.opens[data-p="${CSS.escape(b.dataset.p)}"], .face[data-p="${CSS.escape(b.dataset.p)}"]`)?.focus(); },
  open: b => { S.open = b.dataset.p; S.menu = ''; paint(); }, shut: () => { const was = S.open; S.open = ''; paint(); $(`[data-act=open][data-p="${CSS.escape(was)}"]`)?.focus(); },
  prev: () => { S.open = near(-1) ?? S.open; paint(); }, next: () => { S.open = near(1) ?? S.open; paint(); },
  fold: b => { S.opened[b.dataset.p] = b.getAttribute('aria-expanded') !== 'true'; paint(); },
  menu: b => { S.menu = S.menu === b.dataset.p ? '' : b.dataset.p; paint(); $('.menu button')?.focus(); },
  pick: b => { S.sel.has(b.dataset.p) ? S.sel.delete(b.dataset.p) : S.sel.add(b.dataset.p); paint(); }, unpick: () => { S.sel.clear(); paint(); },
  all: () => { const list = shown().filter(f => !f.d), every = list.every(f => S.sel.has(f.p)); list.forEach(f => every ? S.sel.delete(f.p) : S.sel.add(f.p)); paint(); },
  save: b => { S.menu = ''; keep(b.dataset.p); transfer(base(b.dataset.p), b.dataset.p, false); },
  saveSel: () => { [...S.sel].forEach(p => { keep(p); transfer(base(p), p, false); }); S.sel.clear(); paint(); },
  zip: () => transfer(`${SHARE}.zip`, '', false), removeSel: () => remove([...S.sel]), remove: b => { S.menu = ''; remove([b.dataset.p]); paint(); },
  rename: b => { const old = b.dataset.p; S.menu = ''; paint(); ask('Novo nome', base(old), name => { const to = (parent(old) ? parent(old) + '/' : '') + name;
    S.all.forEach(f => { if (f.p === old || f.p.startsWith(old + '/')) f.p = to + f.p.slice(old.length); }); if (S.open === old) S.open = to; S.sel.delete(old); paint(); say('Nome mudado'); }); },
  mkdir: () => ask('Nova pasta', '', name => { S.all.push({ p: S.path ? `${S.path}/${name}` : name, d: true, added: true }); paint(); say('Pasta criada'); }),
  send: () => send(), drop1: b => { S.ups = S.ups.filter(u => u.id !== +b.dataset.id); paint(); },
  reveal: b => { S.menu = ''; paint(); say(`Abria o gestor de ficheiros em «${base(b.dataset.p)}»`); }, keepReveal: b => { keep(b.dataset.p); transfer(base(b.dataset.p), b.dataset.p, false); say('Abria a pasta onde fica guardado'); },
  external: b => { keep(b.dataset.p); transfer(base(b.dataset.p), b.dataset.p, false); say('Guardava e abria no programa do computador'); },
  tab: () => say('Abria o ficheiro noutro separador'), view: b => { S.view = b.dataset.key; S.open = ''; paint(); }, clearq: () => { S.q = ''; paint(); }, side: b => { S.side = b.dataset.key; paint(); },
  retry: () => { if (S.st === 'gone') return say('O link continua indisponível'); if (S.st === 'off') { S.st = 'normal'; paint(true); say('Ligado outra vez'); } else say('Lista atualizada'); },
  variant: () => { S.v = link() ? 'node' : 'link'; S.st = 'normal'; reset(); },
  state: () => { const l = STATES[S.v]; S.st = l[(l.indexOf(S.st) + 1) % l.length]; reset(); },
  theme: () => { const on = document.documentElement.classList.toggle('light'); store('proposta', on ? 'light' : ''); },
};
const store = (k, v) => { try { localStorage[k] = v; } catch { /* sem memória */ } };
function reset() { Object.assign(S, { path: '', q: '', open: '', menu: '', ups: [], all: fresh(), side: 'there' }); S.sel.clear(); store('explorer', S.v + ' ' + S.st); paint(true); }

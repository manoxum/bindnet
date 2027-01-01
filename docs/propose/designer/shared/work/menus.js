// Menus, diálogos e avisos.
let asked = null, came = null;
function say(text, icon = 'check', action = '', then = null) {
  const one = document.createElement('div'); one.className = 'toast'; one.setAttribute('role', 'status'); one.innerHTML = `${ic(icon)}<span>${esc(text)}</span>${action ? `<button class="btn sm">${action}</button>` : ''}`;
  if (action) one.querySelector('button').onclick = () => { one.remove(); then(); };
  $('.toasts').append(one); setTimeout(() => one.remove(), action ? 7000 : 2800);
}
/** `ways`: [valor, texto, aspeto]. A primeira é a sugerida. */
function dialog(title, body, ways, then) {
  asked = then; came = document.activeElement;
  $('.dialog').innerHTML = `<form method="dialog"><h2>${title}</h2>${body}<div class="row wrap ends"><button type="button" class="btn quiet" data-act="no">Cancelar</button>${ways.slice(1).reverse().map(([v, t, look]) => `<button type="button" class="btn ${look}" data-way="${v}">${t}</button>`).join('')}<button class="btn ${ways[0][2]}" data-way="${ways[0][0]}">${ways[0][1]}</button></div></form>`;
  $('.dialog').hidden = $('.veil').hidden = false; $('#app').inert = true; ($('.dialog input') ?? $(`.dialog [data-way="${ways[0][0]}"]`)).focus(); $('.dialog input')?.select();
}
function unask() { $('.dialog').hidden = $('.veil').hidden = true; $('#app').inert = false; asked = null; came?.isConnected && came.focus(); }
const ask = (title, label, value, yes, then) => dialog(title, `<label class="field"><input name="v" value="${esc(value)}" maxlength="200" required aria-label="${label}"></label>`, [['yes', yes, 'main']], () => then($('.dialog input').value.trim()));

const item = (act, icon, text, extra = '', hint = '') => `<button role="menuitem" data-act="${act}" ${extra}>${ic(icon)}<span class="grow">${text}</span>${hint && `<kbd>${hint}</kbd>`}</button>`;
/** O menu de um ou de vários: só traz o que se pode fazer ali. */
function fileMenu(z, items) {
  const one = items.length === 1 ? items[0] : null, no = items.some(f => locked(zone(f.id))) ? 'disabled' : '';
  if (linked()) return (one ? item('enter', one.d ? 'dir' : 'eye', one.d ? 'Abrir' : 'Ver', data(one), 'Enter') : '') + item('fetchall', 'save', items.length > 1 ? `Descarregar ${items.length}` : 'Descarregar') + (one ? item('info', 'info', 'Propriedades', data(one)) : '');
  return (one ? item('enter', one.d ? 'dir' : 'eye', one.d ? 'Abrir' : 'Ver', data(one), 'Enter') : '') + (one && !one.d && !mine(one) ? item('fetch', 'save', 'Guardar neste computador', data(one)) : '') + (one ? item('reveal', 'folder', 'Abrir pasta', data(one)) : '') + '<hr>' +
    item('give', 'send', 'Enviar para…') + item('copy', 'copy', 'Copiar', '', 'Ctrl C') + item('cut', 'swap', 'Cortar', no, 'Ctrl X') + '<hr>' + (one ? item('rename', 'edit', 'Mudar o nome', no + ' ' + data(one), 'F2') + (one.d ? item('star', starred(one.id, one.p) ? 'starf' : 'star', starred(one.id, one.p) ? 'Tirar dos favoritos' : 'Pôr nos favoritos', data(one)) : '') + item('share', 'link2', 'Criar link', data(one)) + item('info', 'info', 'Propriedades', data(one), 'Alt ↵') + '<hr>' : '') + item('bin', 'trash', items.length > 1 ? `Apagar ${items.length}` : 'Apagar', no + ' data-bad', 'Delete');
}
const folderMenu = z => linked() ? item('fetchall', 'save', 'Descarregar tudo') + item('all', 'check', 'Escolher tudo', '', 'Ctrl A') : item('paste', 'copy', 'Colar', S.clip && !locked(z) ? '' : 'disabled', 'Ctrl V') + item('mkdir', 'newfolder', 'Nova pasta', locked(z) ? 'disabled' : '') + item('upload', 'upload', 'Enviar ficheiros', locked(z) ? 'disabled' : '') + '<hr>' + item('all', 'check', 'Escolher tudo', '', 'Ctrl A') + item('star', starred(z.id, z.path) ? 'starf' : 'star', starred(z.id, z.path) ? 'Tirar dos favoritos' : 'Pôr nos favoritos', `data-id="${z.id}" data-p="${esc(z.path)}"`);
const placeRow = (x, act, extra = '') => `<button role="menuitem" data-act="${act}" data-id="${x.id}" data-place="${x.id}" ${x.on ? '' : 'disabled'} ${extra}><span class="tile sm ${x.on ? 'ok' : ''}">${ic(x.icon)}</span><span class="grow"><span class="cut">${x.name}</span><span class="small dim cut">${x.note}${x.write ? '' : ' · só ver'}</span></span></button>`;
const placesMenu = n => `<h4>Onde</h4>${PLACES.map(x => placeRow(x, 'place', `data-zone="${n}"`)).join('')}<hr><h4>Favoritos</h4>${S.stars.map(([id, p]) => item('place', 'starf', `<span class="cut">${esc(base(p) || place(id).name)}</span><span class="small dim cut">${place(id).name}</span>`, `data-id="${id}" data-path="${esc(p)}" data-zone="${n}"`)).join('')}`;
const giveMenu = z => { const from = new Set(chosen(z).map(f => f.id)), to = PLACES.filter(x => !(from.size === 1 && from.has(x.id))); return `<h4>Enviar para</h4>${to.map(x => x.write ? placeRow(x, 'sendto') : placeRow({ ...x, on: false }, 'sendto')).join('')}<hr><h4>Favoritos</h4>${S.stars.map(([id, p]) => item('sendto', 'starf', `<span class="cut">${esc(base(p))}</span><span class="small dim cut">${place(id).name}</span>`, `data-id="${id}" data-path="${esc(p)}"`)).join('')}`; };
function openMenu(html, x, y) {
  const box = $('.menu'); came = document.activeElement; box.innerHTML = html; box.hidden = false; const r = box.getBoundingClientRect();
  box.style.left = Math.max(8, Math.min(x, innerWidth - r.width - 8)) + 'px'; box.style.top = Math.max(8, y + r.height > innerHeight - 8 ? Math.max(8, innerHeight - r.height - 8) : y) + 'px'; box.querySelector('button:not(:disabled)')?.focus();
}
const shutMenu = () => { const box = $('.menu'); if (box.hidden) return false; box.hidden = true; return true; };
/** Ver em grande, com os vizinhos da mesma pasta. */
function look() {
  const box = $('.look'); if (!S.look) { box.hidden = true; box.innerHTML = ''; return; }
  const f = { ...find(...split(S.look)), id: split(S.look)[0] }, near = shown(Z()).filter(x => !x.d), at = near.findIndex(x => key(x.id, x.p) === S.look);
  box.innerHTML = `<div class="sheet" role="dialog" aria-modal="true" aria-label="${esc(base(f.p))}"><header class="row">${tile(f, 'sm')}<div class="grow"><b class="cut">${esc(base(f.p))}</b><span class="small dim">${size(f.s)} · ${when(f.t)}${near.length > 1 ? ` · ${at + 1} de ${near.length}` : ''}</span></div>${acts(f)}${round('shut', 'Fechar (Esc)', 'close', 'quiet')}</header><div class="stage">${near.length > 1 ? round('prev', 'Anterior (←)', 'back', 'nav') : ''}${preview(f)}${near.length > 1 ? round('next', 'Seguinte (→)', 'fwd', 'nav') : ''}</div></div>`;
  box.hidden = false; if (!box.contains(document.activeElement)) $('[data-act=shut]', box).focus();
}

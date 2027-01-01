// O que se vê de uma zona de trabalho: caminho, ferramentas, lista, grelha, colunas e o detalhe de um ficheiro.
const tile = (f, big = '') => { const k = kind(f), [, icon, tone] = KIND[k]; return k === 'image' ? `<span class="tile pic ${big}"><img src="${photo(f.p)}" alt="" draggable="false"></span>` : `<span class="tile ${tone} ${big}">${ic(icon)}</span>`; };
const starred = (id, p) => S.stars.some(x => x[0] === id && x[1] === p);
const data = f => `data-id="${f.id}" data-p="${esc(f.p)}"`;

function crumbs(z) {
  const parts = z.path ? z.path.split('/') : [], spot = linked() ? { name: 'Partilha', icon: 'dir' } : place(z.id);
  const one = (name, path, icon = '') => `<button class="crumb" data-act="go" data-path="${esc(path)}" data-into="${esc(path)}" ${path === z.path ? 'aria-current="page"' : ''}>${icon && ic(icon)}<span class="cut">${esc(name)}</span></button>`;
  return `<nav class="crumbs" aria-label="Caminho">${one(spot.name, '', spot.icon)}${parts.map((p, i) => `<i>${ic('right')}</i>${one(p, parts.slice(0, i + 1).join('/'))}`).join('')}</nav>`;
}
const picker = (z, n) => `<button class="btn where" data-act="places" data-zone="${n}" aria-haspopup="menu"><span class="tile sm ${off(z) ? '' : 'ok'}">${ic(place(z.id).icon)}</span><span class="grow"><b class="cut">${place(z.id).name}</b><span class="small dim cut">${off(z) ? 'Sem ligação' : place(z.id).note}${locked(z) && !off(z) ? ' · só ver' : ''}</span></span>${ic('down')}</button>`;
const nav = z => `<div class="row tight">${round('back', 'Voltar (Alt+←)', 'back', 'quiet sm', z.back.length ? '' : 'disabled')}${round('ahead', 'Avançar (Alt+→)', 'fwd', 'quiet sm', z.ahead.length ? '' : 'disabled')}${round('up', 'Pasta acima (Retrocesso)', 'up', 'quiet sm', z.path ? '' : 'disabled')}</div>`;
const finder = z => `<label class="field sm grow">${ic('search')}<input data-search value="${esc(z.q)}" placeholder="Procurar" aria-label="Procurar">${z.q ? '' : '<kbd>Ctrl F</kbd>'}</label>`;
const VIEWS = [['list', 'Lista', 'rows'], ['grid', 'Miniaturas', 'tiles'], ['cols', 'Colunas', 'cols']];
const views = (z, which = VIEWS) => `<div class="seg" role="group" aria-label="Vista">${which.map(([k, name, icon]) => `<button data-act="view" data-view="${k}" aria-pressed="${z.view === k}" aria-label="${name}" title="${name}">${ic(icon)}</button>`).join('')}</div>`;
const TYPES = [['', 'Tudo'], ['recent', 'Desta semana'], ['image', 'Imagens'], ['video', 'Vídeos'], ['doc', 'Documentos'], ['big', 'Maiores do que 50 MB']];
const filters = z => z.q || z.type || z.filtering ? `<div class="chips"><span class="seg" ${linked() ? 'hidden' : ''}>${[['', 'Nesta pasta'], ['1', 'Em todos os nós']].map(([v, t]) => `<button data-act="wide" data-v="${v}" aria-pressed="${z.wide === !!v}">${t}</button>`).join('')}</span>${TYPES.map(([k, t]) => `<button class="chip" data-act="type" data-type="${k}" aria-pressed="${z.type === k}">${t}</button>`).join('')}</div>` : '';

const label = (z, f) => z.editing === key(f.id, f.p) ? `<input class="rename" value="${esc(base(f.p))}" aria-label="Nome novo" data-rename ${data(f)}>` : `<span class="nm cut">${esc(base(f.p))}</span>`;
const about = (z, f) => z.q || z.type ? `${f.id === z.id ? '' : place(f.id).name + ' · '}${up(f.p) || 'pasta principal'}` : '';
const mark3 = (z, f) => `<span class="box" data-act="tick" ${data(f)} role="checkbox" aria-checked="${z.sel.has(key(f.id, f.p))}" aria-label="Escolher ${esc(base(f.p))}">${ic('check')}</span>`;
const attrs = (z, f) => `${data(f)} draggable="${!linked()}" role="option" tabindex="${z.at === key(f.id, f.p) ? 0 : -1}" aria-selected="${z.sel.has(key(f.id, f.p))}" ${f.d ? `data-into="${esc(f.p)}"` : ''}`;
const more = f => `<button class="btn icon quiet sm reach" data-act="menu" ${data(f)} aria-label="Ações: ${esc(base(f.p))}" title="Ações">${ic('dots')}</button>`;
const cut = f => S.clip?.move && S.clip.items.some(x => x.id === f.id && x.p === f.p) ? 'cutting' : '';

function rows(z, files) {
  const head = [['name', 'Nome', 'grow'], ['size', 'Tamanho', 'w1'], ['type', 'Tipo', 'w2'], ['when', 'Alterado', 'w3']], all = files.length && files.every(f => z.sel.has(key(f.id, f.p)));
  return `<div class="thead"><span class="box" data-act="all" role="checkbox" tabindex="0" aria-checked="${!!all}" aria-label="Escolher tudo">${ic('check')}</span>${head.map(([k, t, c]) => `<button class="${c}" data-act="sort" data-sort="${k}" aria-label="Ordenar por ${t}">${t}${z.sort === k ? `<span class="turn ${z.desc ? 'flip' : ''}">${ic('down')}</span>` : ''}</button>`).join('')}<span class="w0"></span></div>
    <div class="items list" role="listbox" aria-multiselectable="true" aria-label="Ficheiros">${files.map(f => `<div class="item ${cut(f)} ${f.fresh ? 'fresh' : ''}" ${attrs(z, f)}>${mark3(z, f)}${tile(f)}<span class="grow">${label(z, f)}${about(z, f) ? `<span class="small dim cut">${esc(about(z, f))}</span>` : `<span class="small dim cut narrow">${f.d ? 'Pasta' : size(f.s)} · ${when(f.t)}</span>`}</span>
      <span class="w1 num dim">${f.d ? '' : size(f.s)}</span><span class="w2 dim cut">${KIND[kind(f)][0]}</span><span class="w3 dim cut">${when(f.t)}</span>${more(f)}</div>`).join('')}</div>`;
}
const grid = (z, files) => `<div class="items grid" role="listbox" aria-multiselectable="true" aria-label="Ficheiros">${files.map(f => `<div class="item ${cut(f)} ${f.fresh ? 'fresh' : ''}" ${attrs(z, f)}>${mark3(z, f)}${tile(f, 'big')}${label(z, f)}<span class="small dim num">${f.d ? plural(list(f.id).filter(x => up(x.p) === f.p).length, 'item', 'itens') : size(f.s)}</span>${more(f)}</div>`).join('')}</div>`;
function columns(z) {
  const parts = z.path ? z.path.split('/') : [], at = [''].concat(parts.map((_, i) => parts.slice(0, i + 1).join('/'))), file = z.at && find(...split(z.at));
  return `<div class="items cols" aria-label="Ficheiros">${at.map((path, i) => { const one = { ...z, path, q: '', type: '' }, files = shown(one); return `<div class="col" role="listbox" aria-multiselectable="true" aria-label="${esc(base(path) || place(z.id).name)}" data-into="${esc(path)}">${files.map(f => `<div class="item ${at[i + 1] === f.p ? 'trail' : ''} ${cut(f)} ${f.fresh ? 'fresh' : ''}" ${attrs(z, f)}>${tile(f, 'sm')}<span class="grow">${label(z, f)}</span>${f.d ? ic('right') : ''}</div>`).join('') || '<p class="dim small pad">Pasta vazia</p>'}</div>`; }).join('')}${file && !file.d ? `<div class="col info">${detail({ ...file, id: split(z.at)[0] })}</div>` : ''}</div>`;
}
/** O que se pode ver sem abrir um programa. Um executável nunca se abre daqui. */
function preview(f) {
  const k = kind(f);
  if (k === 'image') return `<img class="seen" src="${photo(f.p)}" alt="${esc(base(f.p))}">`;
  if (k === 'text') return `<pre class="seen paper">${esc(base(f.p))}\n\nTomates, pão, azeite.\nLigar à Rita até às 17h.\nMedidas da montra: 2,40 × 1,80 m.</pre>`;
  if (k === 'pdf') return '<div class="seen paper page"><b></b><i></i><i></i><i></i><i class="half"></i><i></i><i></i><i class="half"></i></div>';
  if (k === 'video') return `<div class="seen film"><img src="${photo(f.p)}" alt=""><button class="btn main icon" data-act="playing" aria-label="Reproduzir">${ic('play')}</button></div>`;
  if (k === 'audio') return `<div class="seen sound"><button class="btn main icon" data-act="playing" aria-label="Reproduzir">${ic('play')}</button>${Array.from({ length: 36 }, (_, i) => `<i style="height:${18 + Math.abs(Math.sin(i * 1.7) * 62)}%"></i>`).join('')}</div>`;
  return `<div class="seen none">${tile(f, 'big')}<p class="dim">${k === 'dir' ? `${plural(inside(f.id, f.p).length - 1, 'item', 'itens')} · ${size(weight(f.id, f) || 1)}` : k === 'app' ? 'Um programa não se abre daqui.<br>Guarde-o e decida nesse computador.' : 'Sem pré-visualização deste tipo'}</p></div>`;
}
const facts = f => `<dl class="facts"><dt>Tipo</dt><dd>${KIND[kind(f)][0]}</dd><dt>Tamanho</dt><dd class="num">${size(weight(f.id, f) || 1)}</dd><dt>Alterado</dt><dd>${when(f.t)}</dd><dt>Onde está</dt><dd>${esc(linked() ? 'Partilha' : place(f.id).name)}${up(f.p) ? ' › ' + esc(up(f.p).replaceAll('/', ' › ')) : ''}</dd></dl>`;
const mine = f => f.id === 'here';
const acts = f => linked() ? `<div class="row wrap">${f.d ? '' : btn('fetch', 'Descarregar', 'save', 'sm main', data(f))}${f.d || kind(f) === 'app' ? '' : btn('newtab', 'Noutro separador', 'open', 'sm', data(f))}</div>` : `<div class="row wrap">${f.d ? '' : mine(f) ? btn('run', 'Abrir', 'open', 'sm main', kind(f) === 'app' ? 'disabled' : data(f)) : btn('fetch', 'Guardar aqui', 'save', 'sm main', data(f))}${btn('reveal', 'Abrir pasta', 'folder', 'sm', data(f))}${round('menu', 'Mais ações', 'dots', 'sm', data(f))}</div>`;
const detail = f => `${preview(f)}<h3 class="wrapname">${esc(base(f.p))}</h3>${facts(f)}${acts(f)}`;

function empty(z) {
  if (off(z)) return `<div class="void">${ic('unlink')}<b>${place(z.id).name} está sem ligação</b><p class="dim">O que ia a caminho continua sozinho quando voltar.</p>${btn('retry', 'Tentar de novo', 'history', 'sm')}</div>`;
  if (z.q || z.type) return `<div class="void">${ic('search')}<b>Nada encontrado</b><p class="dim">${z.wide ? 'Procurei em todos os nós ligados.' : 'Procurei só nesta pasta e dentro dela.'}</p>${z.wide ? btn('clear', 'Limpar', '', 'sm') : linked() ? btn('clear', 'Limpar', '', 'sm') : btn('wide', 'Procurar em todos os nós', 'search', 'sm', 'data-v="1"')}</div>`;
  return `<div class="void">${ic('dir')}<b>Pasta vazia</b><p class="dim">${linked() ? 'Ainda não há ficheiros.' : locked(z) ? 'Aqui só se pode ver.' : 'Arraste para aqui, ou cole com Ctrl V.'}</p></div>`;
}
function body(z) { const files = shown(z); if (!files.length && !(z.view === 'cols' && !z.q && !z.type && z.path)) return empty(z); return z.view === 'cols' && !z.q && !z.type ? columns(z) : z.view === 'grid' ? grid(z, files) : rows(z, files); }
/** O que se faz aos escolhidos, sempre no mesmo sítio; sem escolha, o que se faz à pasta. */
function bar(z, extra = '') {
  const picked = chosen(z), no = locked(z) || off(z) ? 'disabled' : '';
  if (linked()) return `<div class="bar ${picked.length ? 'on' : ''}"><span class="small grow">${picked.length ? plural(picked.length, 'escolhido', 'escolhidos') : plural(shown(z).length, 'item', 'itens')}</span>${shown(z).length && (picked.length || !S.link) ? btn('fetchall', picked.length ? 'Descarregar escolhidos' : 'Descarregar tudo', 'save', 'sm main') : ''}</div>`;
  if (!picked.length) return `<div class="bar"><span class="small dim grow">${plural(shown(z).length, 'item', 'itens')}</span>${S.clip ? btn('paste', `Colar ${S.clip.items.length > 1 ? S.clip.items.length : ''}`, 'copy', 'sm', no) : ''}${btn('mkdir', 'Nova pasta', 'newfolder', 'sm', no)}${btn('upload', 'Enviar ficheiros', 'upload', 'sm', no)}</div>`;
  const sum = picked.reduce((a, f) => a + weight(f.id, f), 0);
  return `<div class="bar on"><span class="grow small"><b>${picked.length}</b> ${picked.length === 1 ? 'escolhido' : 'escolhidos'} · <span class="num">${size(sum || 1)}</span></span>${extra}${btn('give', 'Enviar para…', 'send', 'sm')}${round('copy', 'Copiar (Ctrl+C)', 'copy', 'sm')}${round('bin', 'Apagar (Delete)', 'trash', 'sm danger', no)}${round('none', 'Largar a escolha (Esc)', 'close', 'quiet sm')}</div>`;
}
const queue = () => { const going = S.jobs.filter(j => j.state !== 'done'); return S.jobs.length ? `<section class="queue ${S.open ? 'open' : ''}" aria-label="Transferências"><button class="qhead" data-act="queue" aria-expanded="${S.open}">${ic('swap')}<b>${going.length ? `${plural(going.length, 'transferência', 'transferências')} a decorrer` : 'Transferências terminadas'}</b><span class="dim small grow cut num" data-total></span><span class="turn ${S.open ? '' : 'flip'}">${ic('down')}</span></button>
  ${S.open ? `<div class="jobs">${S.jobs.map(j => `<div class="job"><span class="tile sm ${j.state === 'done' ? 'ok' : 'blue'}">${ic(j.state === 'done' ? 'check' : j.move ? 'swap' : 'copy')}</span><div class="grow"><div class="row tight"><span class="cut">${esc(j.name)}</span><span class="small dim cut">${linked() ? 'Partilha' : place(j.from)?.name ?? 'Do seu computador'} → ${place(j.to).name}${j.path ? ' › ' + esc(base(j.path)) : ''}</span></div><div class="track" ${j.state === 'done' ? 'hidden' : ''} role="progressbar" aria-label="${esc(j.name)}" aria-valuemin="0" aria-valuemax="100"><i data-job="${j.n}"></i></div></div><span class="small dim num left" data-left="${j.n}"></span>${j.state === 'done' ? btn('there', 'Mostrar', '', 'sm quiet', `data-n="${j.n}"`) : round('hold', j.state === 'on' ? 'Pausa' : 'Continuar', j.state === 'on' ? 'pause' : 'play', 'quiet sm', `data-n="${j.n}"`) + round('stop', 'Cancelar', 'close', 'quiet sm', `data-n="${j.n}"`)}</div>`).join('')}${going.length < S.jobs.length ? btn('tidy', 'Limpar as terminadas', '', 'sm quiet') : ''}</div>` : ''}</section>` : ''; };

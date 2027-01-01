// Desenha as listagens (lista, grelha e árvore) e as peças à volta, iguais nas três propostas.
const verb = () => link() ? 'Descarregar' : 'Guardar neste computador';
const meta = f => f.d ? plural(files(f.p).length, 'ficheiro', 'ficheiros') : `${size(f.s)} · ${f.when}`;
const tile = (f, thumb) => f.d ? `<span class="tile ok">${ic('folder')}</span>` : thumb && kind(f.p) === 'image' && f.s < 6 * MB ? `<img class="tile" src="${photo(f.p)}" alt="" loading="lazy">` : `<span class="tile ${LOOK[kind(f.p)]}">${ic(ICON[kind(f.p)])}</span>`;
const tick = f => f.d ? '<span class="pick none"></span>' : `<button class="pick" role="checkbox" aria-checked="${S.sel.has(f.p)}" aria-label="Escolher ${esc(base(f.p))}" data-act="pick" data-p="${esc(f.p)}">${ic('check')}</button>`;
const openAttrs = f => `data-act="${f.d ? 'enter' : 'open'}" data-p="${esc(f.p)}" title="Abrir ${esc(base(f.p))}"`;
const where = f => S.q ? `Em ${parent(f.p) || rootName()}` : '';
const rootName = () => SHARE;
const tag = f => saved(f.p) ? '<span class="pill ok still">Neste computador</span>' : '';
// «Abrir pasta»: nos resultados leva à pasta dentro da partilha; no que já está guardado, à pasta deste computador.
const reach = f => S.q ? btn('goto', '<span class="say">Abrir pasta</span>', 'folder', 'sm quiet reach', `data-p="${esc(f.p)}" aria-label="Abrir pasta de ${esc(base(f.p))}" title="Abrir a pasta onde está"`)
  : saved(f.p) ? btn('reveal', '<span class="say">Abrir pasta</span>', 'folder', 'sm quiet reach', `data-p="${esc(f.p)}" aria-label="Abrir pasta: ${esc(base(f.p))}" title="Abrir a pasta deste computador onde foi guardado"`) : '';
const acts = f => `<span class="acts1">${f.d ? '' : round('save', `${verb()}: ${esc(base(f.p))}`, 'save', 'quiet sm', `data-p="${esc(f.p)}"`)}<span class="more">${round('menu', `Mais ações: ${esc(base(f.p))}`, 'more', 'quiet sm', `data-p="${esc(f.p)}" aria-expanded="${S.menu === f.p}"`)}${S.menu === f.p ? menu(f) : ''}</span></span>`;
const item1 = (act, icon, text, f, cls = '') => `<button class="${cls}" data-act="${act}" data-p="${esc(f.p)}">${ic(icon)}${text}</button>`;
const menu = f => `<div class="menu">${item1(f.d ? 'enter' : 'open', 'eye', 'Abrir', f)}${saved(f.p) ? item1('reveal', 'folder', 'Abrir pasta', f) : item1('goto', 'folder', 'Abrir pasta', f)}${f.d ? '' : item1('save', 'save', link() ? 'Descarregar' : 'Guardar', f)}${write() ? item1('rename', 'edit', 'Mudar o nome', f) + item1('remove', 'trash', 'Apagar', f, 'bad') : ''}</div>`;
const drags = f => f.d ? '' : `draggable="true" data-drag="${esc(f.p)}"`;

const row = f => `<li ${drags(f)} class="${S.sel.has(f.p) || S.open === f.p ? 'on' : ''}">${tick(f)}<button class="grow opens" ${openAttrs(f)}>${tile(f, true)}<span class="grow"><span class="nm cut">${esc(base(f.p))}</span><span class="small dim nt cut">${where(f) ? esc(where(f)) + ' · ' : ''}${meta(f)}</span></span></button>${tag(f)}${reach(f)}${acts(f)}</li>`;
const card = f => `<li ${drags(f)} class="${S.sel.has(f.p) ? 'on' : ''} ${f.d ? 'dir' : ''}"><button class="face" ${openAttrs(f)}>${!f.d && kind(f.p) === 'image' && f.s < 6 * MB ? `<img src="${photo(f.p)}" alt="">` : `<span class="big ${f.d ? 'ok' : LOOK[kind(f.p)]}">${ic(f.d ? 'folder' : ICON[kind(f.p)])}</span>`}${!f.d && ext(f.p) ? `<span class="ext">${ext(f.p)}</span>` : ''}</button>
  ${f.d ? '' : tick(f)}<div class="foot1"><span class="grow"><span class="nm cut" title="${esc(base(f.p))}">${esc(base(f.p))}</span><span class="small dim nt cut">${where(f) ? esc(where(f)) : f.d ? meta(f) : size(f.s)}${saved(f.p) ? ' · <span class="ok">aqui</span>' : ''}</span></span>${acts(f)}</div>${reach(f)}</li>`;
const branch = (path, depth) => entries().filter(f => parent(f.p) === path).sort(cmp).map(f => { if (!f.d) return row(f);
  const on = S.opened[f.p] ?? depth < 1;
  return `<li class="node"><div class="line1">${`<button class="grow opens" data-act="fold" data-p="${esc(f.p)}" aria-expanded="${on}"><span class="turn">${ic('right')}</span>${tile(f)}<span class="grow"><span class="nm cut">${esc(base(f.p))}</span><span class="small dim nt">${meta(f)}</span></span></button>`}${acts(f)}</div>${on ? `<ul>${branch(f.p, depth + 1)}</ul>` : ''}</li>`; }).join('');

const none = () => S.q ? `<div class="card void">${ic('search')}<b>Nenhum ficheiro encontrado</b><span class="dim">Experimente outra palavra.</span>${btn('clearq', 'Limpar a pesquisa', '', 'sm')}</div>`
  : `<div class="card void">${ic('folder')}<b>Pasta vazia</b><span class="dim">${write() ? 'Arraste ficheiros para aqui, ou escolha.' : 'Ainda não há ficheiros.'}</span>${write() ? btn('send', 'Enviar ficheiros', 'upload', 'sm main') : ''}</div>`;
function listing(mode = S.view) {
  if (mode === 'tree' && !S.q) return entries().length ? `<ul class="card tree">${branch('', 0)}</ul>` : none();
  const list = shown();
  if (!list.length) return none();
  return mode === 'grid' ? `<ul class="grid1">${list.map(card).join('')}</ul>` : `<ul class="card rows files">${list.map(row).join('')}</ul>`;
}
const crumbs = () => { const parts = S.path ? S.path.split('/') : [];
  if (S.q) return `<nav class="crumbs" aria-label="Onde está"><b>Resultados em toda a ${link() ? 'partilha' : 'pasta'}</b></nav>`;
  return `<nav class="crumbs" aria-label="Onde está">${parts.length ? round('up', 'Acima', 'back', 'sm quiet') : ''}${['', ...parts].map((s, i) => { const p = parts.slice(0, i).join('/'); return i === parts.length ? `<b aria-current="page">${esc(s || rootName())}</b>` : `<button data-act="crumb" data-p="${esc(p)}">${esc(s || rootName())}</button>${ic('right')}`; }).join('')}</nav>`; };
const search = () => `<label class="field grow">${ic('search')}<input type="search" data-search value="${esc(S.q)}" placeholder="Procurar ficheiros" aria-label="Procurar ficheiros"></label>`;
const views = () => `<div class="seg views" role="group" aria-label="Como ver">${[['list', 'rows', 'Lista'], ['grid', 'grid', 'Grelha'], ['tree', 'tree', 'Árvore']].map(v => `<button data-act="view" data-key="${v[0]}" aria-selected="${S.view === v[0]}" title="${v[2]}" aria-label="${v[2]}">${ic(v[1])}<span>${v[2]}</span></button>`).join('')}</div>`;
const sorter = () => `<select data-sort aria-label="Ordenar por">${[['name', 'Por nome'], ['size', 'Por tamanho'], ['type', 'Por tipo']].map(o => `<option value="${o[0]}" ${S.sort === o[0] ? 'selected' : ''}>${o[1]}</option>`).join('')}</select>`;
const pickAll = () => { const list = shown().filter(f => !f.d); return list.length ? btn('all', list.every(f => S.sel.has(f.p)) ? 'Nenhum' : 'Escolher todos', 'check', 'sm quiet') : ''; };
const writes = () => write() ? btn('send', '<span class="say">Enviar ficheiros</span>', 'upload', 'sm main', 'aria-label="Enviar ficheiros"') + btn('mkdir', '<span class="say">Nova pasta</span>', 'newfolder', 'sm', 'aria-label="Nova pasta"') : '';
const refresh = () => link() ? `<span class="small dim auto">${ic('refresh')}Atualiza-se sozinha</span>` : round('retry', 'Atualizar', 'refresh', 'sm quiet');
const zip = () => link() && online() && files().length ? btn('zip', 'Descarregar tudo (.zip)', 'save', 'sm main') : '';
const chips = () => link() ? `<span class="chips"><span class="pill">${plural(files().length, 'ficheiro', 'ficheiros')}</span><span class="pill">${size(total(files()) || 0)}</span><span class="pill">3 descargas</span></span>` : '';
const state = () => online() ? `<span class="pill ok">${link() ? 'Disponível' : 'Ligado · direta, 12 ms'}</span>` : '<span class="pill off1">Sem ligação</span>';
const headline = () => link() ? SHARE : S.path ? base(S.path) : SHARE;
const from = () => link() ? 'Partilhado com Bindnet' : `Pasta recebida do «${OWNER}»`;
const notice = () => S.st === 'ro' ? `<p class="notice">${ic('lock')}Só para ver e copiar.</p>` : '';
const broken = () => S.st === 'gone' ? `<div class="card void bad">${ic('unlink')}<b>Link indisponível</b><span class="dim">Este link já não existe ou deixou de ser público. Peça um novo a quem o enviou.</span></div>`
  : `<div class="card void bad" role="alert">${ic('unlink')}<b>${link() ? 'O dispositivo que partilha está desligado' : `O «${OWNER}» não responde`}</b><span class="dim">${link() ? 'Os ficheiros voltam a abrir quando ele voltar.' : 'Pode estar desligado ou sem rede.'} Tentamos outra vez sozinhos.</span>${btn('retry', 'Tentar de novo', 'refresh', 'sm main')}</div>`;

// Peças das páginas públicas. Cada proposta junta-as à sua maneira.
const d = f => `data-p="${esc(f.p)}"`, orb = (look = '') => mark(!['off', 'gone'].includes(V.state), look);
const face = (f, big = '') => kind(f) === 'image' ? `<img class="face ${big}" src="${photo(f.p)}" alt="" draggable="false">` : `<span class="face c-${group(f)} ${big}">${ic(KIND[kind(f)][1])}</span>`;
const tick = f => `<button class="tick2" role="checkbox" aria-checked="${V.sel.has(f.p)}" data-act="tick" ${d(f)} aria-label="Escolher ${esc(base(f.p))}">${ic('check')}</button>`;
const note = f => f.d ? count(within(f.p)) : `${KIND[kind(f)][0]} · ${size(f.s)}`;
const bringBtn = (f, text = '', look = 'quiet') => text ? btn('bring', text, 'save', look, `${d(f)} ${out() ? 'disabled' : ''}`) : round('bring', `Descarregar ${esc(base(f.p))}`, 'save', look, d(f));
const seek = (hint = 'Procurar') => `<label class="field seek2">${ic('search')}<input type="search" data-search value="${esc(V.q)}" placeholder="${hint}" aria-label="Procurar"></label>`;
const order = () => `<select data-sort aria-label="Ordenar">${[['name', 'Por nome'], ['when', 'Mais recentes'], ['size', 'Maiores']].map(([k, t]) => `<option value="${k}" ${V.sort === k ? 'selected' : ''}>${t}</option>`).join('')}</select>`;
const views = () => `<div class="seg" role="group" aria-label="Vista">${[['list', 'Lista', 'rows'], ['grid', 'Miniaturas', 'tiles']].map(([k, t, i]) => `<button data-act="view" data-v="${k}" aria-pressed="${V.view === k}" aria-label="${t}" title="${t}">${ic(i)}</button>`).join('')}</div>`;
const trail = () => `<nav class="trail" aria-label="Caminho">${[['', SHARE], ...V.path.split('/').filter(Boolean).map((p, i, a) => [a.slice(0, i + 1).join('/'), p])].map(([p, t], i) => `${i ? ic('right') : ''}<button data-act="into" data-p="${esc(p)}" ${p === V.path ? 'aria-current="page"' : ''}>${esc(t)}</button>`).join('')}</nav>`;
const row = (f, n = 0) => `<li class="line ${V.sel.has(f.p) ? 'on' : ''}" style="--i:${Math.min(n, 12)}">${tick(f)}<button class="grow line2" data-act="${f.d ? 'into' : 'look'}" ${d(f)}>${face(f)}<span class="grow"><b class="cut">${esc(base(f.p))}</b><span class="small dim cut">${note(f)}${V.q && up(f.p) ? ' · em ' + esc(up(f.p).replaceAll('/', ' › ')) : ''}</span></span><span class="small dim hide-sm">${when(f.t)}</span></button>${bringBtn(f)}</li>`;
const tile2 = (f, n = 0) => `<li class="tile2 ${V.sel.has(f.p) ? 'on' : ''}" style="--i:${Math.min(n, 12)}">${tick(f)}<button data-act="${f.d ? 'into' : 'look'}" ${d(f)}>${face(f, 'big')}<b class="cut">${esc(base(f.p))}</b><span class="small dim cut">${note(f)}</span></button></li>`;
const nothing = () => out() ? centre('O dono está desligado', 'Os ficheiros estão no aparelho dele. Esta página abre sozinha quando ele voltar.', btn('retry', 'Tentar agora', 'history', 'main')) : V.q || V.type ? `<div class="void2">${ic('search')}<b>Nada encontrado</b>${btn('clear', 'Limpar', '', 'sm')}</div>` : centre('Ainda não há ficheiros', 'Quando o dono puser aqui algum, aparece sozinho.');
const content = () => { const list = shown(); return list.length ? V.view === 'grid' ? `<ul class="tiles2">${list.map(tile2).join('')}</ul>` : `<ul class="lines">${list.map(row).join('')}</ul>` : nothing(); };
const centre = (title, text, extra = '') => `<div class="centre2">${orb('mid')}<h1>${title}</h1><p class="dim">${text}</p>${extra}</div>`;
/** Sem entrar, não se diz sequer o nome da partilha. */
const gate = () => V.state === 'gone' ? centre('Este link já não funciona', 'O dono apagou-o. Peça-lhe um novo.') : V.state === 'lock' ? centre('Esta partilha tem senha', 'Quem lhe enviou o link tem a senha.', `<form class="pass2" data-unlock><label class="field">${ic('lock')}<input type="password" data-pass autocomplete="off" aria-label="Senha" placeholder="Senha"></label><button class="btn main">Abrir</button></form><p class="small wrong2" role="alert" hidden>A senha não está certa.</p>`) : '';
const chosenText = () => { const f = picked(); return `<b>${plural(V.sel.size, 'escolhido', 'escolhidos')}</b><span class="dim small num">${size(total(f))}${f.length > 1 ? ' · num .zip' : ''}</span>`; };
const pill = () => V.sel.size ? `<div class="pillbar" role="status"><span class="grow">${chosenText()}</span>${btn('every', 'Todos', '', 'sm quiet')}${btn('some', 'Descarregar', 'save', 'main')}${round('none', 'Largar a escolha (Esc)', 'close', 'quiet')}</div>` : '';

/** O ficheiro à vista. Um programa nunca se abre daqui. */
function seen(f) {
  const k = kind(f), play = `<button class="btn main icon playbtn" data-act="play" aria-label="${V.playing ? 'Pausa' : 'Reproduzir'}">${ic(V.playing ? 'pause' : 'play')}</button>`;
  if (k === 'image') return `<img class="view" src="${photo(f.p)}" alt="${esc(base(f.p))}">`;
  if (k === 'video') return `<div class="view film2 ${V.playing ? 'runs' : ''}"><img src="${photo(f.p)}" alt="">${play}<i class="time"></i></div>`;
  if (k === 'audio') return `<div class="view wave ${V.playing ? 'runs' : ''}">${play}<span>${Array.from({ length: 44 }, (_, i) => `<i style="--h:${18 + Math.abs(Math.sin(i * 1.7) * 78)}%;--n:${i}"></i>`).join('')}</span></div>`;
  if (k === 'pdf') return `<div class="view sheet2"><h2>${SHARE}</h2>${'<i></i><i></i><i></i><i class="half"></i>'.repeat(3)}</div>`;
  if (k === 'text') return `<pre class="view sheet2">Comece pela apresentação.\n\nAs fotografias podem ser usadas à vontade.\nA tabela de preços vale até ao fim da estação.</pre>`;
  return `<div class="view plain">${face(f, 'big')}${k === 'app' ? '<b>É um programa</b><p class="dim">Abra-o só se confia em quem lhe enviou o link.</p>' : '<p class="dim">Descarregue para o abrir.</p>'}</div>`;
}
const near = () => { const list = V.wall ?? shown(); return list.filter(f => !f.d); };
const tabBtn = f => kind(f) === 'app' || out() ? '' : btn('newtab', 'Noutro separador', 'open', '', d(f));
const arrows = () => near().length > 1 ? round('step', 'Anterior (←)', 'back', 'side', 'data-n="-1"') + round('step', 'Seguinte (→)', 'fwd', 'side next', 'data-n="1"') : '';
const showBtn = () => near().filter(f => kind(f) === 'image').length > 1 ? round('slides', V.slides ? 'Parar a apresentação' : 'Apresentar as imagens', V.slides ? 'pause' : 'play', 'quiet') : '';
const strip = f => `<div class="strip">${near().map(x => `<button data-act="look" ${d(x)} aria-label="${esc(base(x.p))}" ${x.p === f.p ? 'aria-current="true"' : ''}>${face(x)}</button>`).join('')}</div>`;
const viewer = () => { const f = named(V.look); if (!f) return ''; return `<div class="full" role="dialog" aria-modal="true" aria-label="${esc(base(f.p))}"><header class="row">${round('shut', 'Fechar (Esc)', 'close', 'quiet')}<span class="grow"><b class="cut">${esc(base(f.p))}</b><span class="small dim">${note(f)}</span></span>${showBtn()}<span class="hide-sm">${tabBtn(f)}</span>${bringBtn(f, 'Descarregar', 'main')}</header><div class="fit">${seen(f)}${arrows()}</div>${near().length > 1 ? strip(f) : ''}</div>`; };
const signed = '<p class="small dim signed">Partilhado com Bindnet</p>';

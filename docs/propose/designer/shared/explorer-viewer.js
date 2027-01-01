// Abrir um ficheiro. Só se mostra imagem, som, vídeo, PDF e texto simples; um programa nunca se abre.
const order = () => { const k = find(S.open); return entries().filter(f => !f.d && (S.q ? shown().includes(f) : parent(f.p) === parent(k.p))).sort(cmp); };
const near = d => { const list = order(), at = list.findIndex(f => f.p === S.open); return list[at + d]?.p; };
function content(f) {
  const k = kind(f.p), name = esc(base(f.p));
  if (k === 'image') return `<img src="${photo(f.p)}" alt="${name}">`;
  if (k === 'video') return `<div class="player"><img src="${photo(f.p)}" alt=""><span class="play">${ic('video')}</span><div class="track"><span class="num small">0:12</span><span class="bar"><i style="width:18%"></i></span><span class="num small">1:06</span></div></div>`;
  if (k === 'audio') return `<div class="sound">${ic('audio')}<div class="wave" aria-hidden="true">${'<i></i>'.repeat(24)}</div><div class="track"><span class="num small">0:41</span><span class="bar"><i style="width:35%"></i></span><span class="num small">1:57</span></div></div>`;
  if (k === 'pdf') return `<div class="paper"><b>${name.replace('.pdf', '')}</b>${'<i></i>'.repeat(9)}<span class="small">Página 1 de 2</span></div>`;
  if (k === 'text') return `<pre>Regar de manhã cedo.\nSemear: alface, coentros, feijão-verde.\nComprar: estacas e fio.\n\n(texto de exemplo)</pre>`;
  if (k === 'app') return `<div class="void">${ic('shield')}<b>Os programas não se abrem daqui</b><span class="dim">Por segurança, só se mostra onde está.</span>${link() ? btn('save', 'Descarregar', 'save', 'sm main', `data-p="${esc(f.p)}"`) : btn('keepReveal', 'Guardar e abrir a pasta', 'folder', 'sm main', `data-p="${esc(f.p)}"`)}</div>`;
  return `<div class="void">${ic('file')}<b>Sem pré-visualização</b><span class="dim">Este tipo de ficheiro abre-se num programa.</span>${link() ? btn('save', 'Descarregar', 'save', 'sm main', `data-p="${esc(f.p)}"`) : btn('external', 'Guardar e abrir', 'open', 'sm main', `data-p="${esc(f.p)}"`)}</div>`;
}
function pane(f, close = true) {
  const p = `data-p="${esc(f.p)}"`, can = !['app', 'other'].includes(kind(f.p));
  return `<section class="pane" aria-label="${esc(base(f.p))}"><header>${close ? round('prev', 'Anterior (←)', 'back', 'sm quiet', near(-1) ? '' : 'disabled') + round('next', 'Seguinte (→)', 'right', 'sm quiet', near(1) ? '' : 'disabled') : ''}<span class="grow"><b class="cut">${esc(base(f.p))}</b><span class="small dim cut">${size(f.s)} · ${f.when}${saved(f.p) ? ' · neste computador' : ''}</span></span>
    ${link() && can ? btn('tab', '<span class="say">Noutro separador</span>', 'open', 'sm quiet', `${p} aria-label="Abrir noutro separador"`) : ''}${btn('save', `<span class="say">${link() ? 'Descarregar' : 'Guardar'}</span>`, 'save', 'sm main', `${p} aria-label="${verb()}"`)}
    ${saved(f.p) ? btn('reveal', '<span class="say">Abrir pasta</span>', 'folder', 'sm', `${p} aria-label="Abrir pasta"`) : S.q ? btn('goto', '<span class="say">Abrir pasta</span>', 'folder', 'sm', `${p} aria-label="Abrir pasta"`) : ''}
    ${write() ? round('rename', 'Mudar o nome', 'edit', 'sm quiet', p) + round('remove', 'Apagar', 'trash', 'sm quiet', p) : ''}${close ? round('shut', 'Fechar (Esc)', 'close', 'sm', 'data-focus') : ''}</header>
    <div class="stage">${online() ? content(f) : '<div class="void"><b>Sem ligação</b></div>'}</div>${kind(f.p) === 'text' ? '<p class="small dim note">Nos ficheiros grandes mostra-se só o início (256 KB).</p>' : ''}</section>`;
}
const strip = () => `<div class="strip">${order().map(f => `<button data-act="open" data-p="${esc(f.p)}" aria-current="${f.p === S.open}" title="${esc(base(f.p))}" aria-label="${esc(base(f.p))}">${tile(f, true)}</button>`).join('')}</div>`;
// O que está a passar e o que se escolheu ficam presos ao fundo, sempre à vista.
const moving = () => S.ups.map(u => `<div class="card going"><span class="tile ${u.part < 100 ? 'blue' : 'ok'}">${ic(u.part < 100 ? u.up ? 'upload' : 'save' : 'check')}</span><span class="grow"><span class="nm cut">${esc(u.name)}</span><span class="small dim nt">${u.part < 100 ? `${u.up ? 'A enviar' : 'A guardar'} · ${Math.floor(u.part)} %` : u.up ? 'Enviado' : link() ? 'Nas transferências do navegador' : 'Guardado em Transferências'}</span><span class="bar"><i data-up="${u.id}" style="width:${u.part}%"></i></span></span>
  ${u.part < 100 ? '' : u.up ? btn('goto', 'Abrir pasta', 'folder', 'sm quiet', `data-p="${esc(u.p)}"`) : link() ? '' : btn('reveal', 'Abrir pasta', 'folder', 'sm quiet', `data-p="${esc(u.p)}"`)}${round('drop1', u.part < 100 ? 'Cancelar' : 'Tirar da lista', 'close', 'quiet sm', `data-id="${u.id}"`)}</div>`).join('');
const chosen = () => S.sel.size ? `<div class="card chosen" role="toolbar" aria-label="Escolhidos"><b class="grow">${plural(S.sel.size, 'escolhido', 'escolhidos')}</b>${btn('saveSel', link() ? 'Descarregar' : 'Guardar', 'save', 'sm main')}${write() ? btn('removeSel', '<span class="say">Apagar</span>', 'trash', 'sm danger', 'aria-label="Apagar"') : ''}${round('unpick', 'Limpar a escolha', 'close', 'sm quiet')}</div>` : '';
const dock = () => `<div class="dock">${moving()}${chosen()}</div>`;

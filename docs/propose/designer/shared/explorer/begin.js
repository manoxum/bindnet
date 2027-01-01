// Monta a página, liga os eventos e trata do arrastar e do teclado.
function begin(config) {
  X = config; S.view = X.view;
  try { document.documentElement.classList.toggle('light', localStorage.proposta === 'light'); const [v, st] = (localStorage.explorer ?? '').split(' '); if (STATES[v]?.includes(st)) Object.assign(S, { v, st }); } catch { /* sem memória */ }
  const here = document.title[9].toLowerCase();
  document.body.innerHTML = `<main id="page"></main><div class="lb"></div><div class="veil" data-act="no"></div><div class="dialog" role="alertdialog" aria-modal="true"></div><div class="toasts"></div><div class="over1" hidden></div>
    <div class="picker">${[...window.LETTERS ?? 'abcdef'].map(x => `<a href="../index.html#${x}" data-proposal="${x}" ${here === x ? 'aria-current="page"' : ''} aria-label="Proposta ${x.toUpperCase()}">${x.toUpperCase()}</a>`).join('')}<button data-act="variant" class="tog"></button><button data-act="state" class="tog"></button><button data-act="theme" aria-label="Claro ou escuro" title="Claro ou escuro">${ic('sun')}</button></div>`;
  paint = (top = false) => {
    const was = document.activeElement, key = was?.closest?.('.picker') ? null : { ...was?.dataset }, caret = was?.selectionStart;
    $('[data-act=variant]').textContent = link() ? 'Link' : 'Recebida'; $('[data-act=variant]').title = 'Trocar entre pasta recebida e link';
    $('[data-act=state]').textContent = STATE[S.st]; $('[data-act=state]').title = 'Trocar o estado';
    if (S.open && !find(S.open)) S.open = '';
    const inside = X.split && S.view === 'tree' && !S.q && innerWidth > 900;
    $('#page').innerHTML = link() && S.st === 'one' ? single() : X.view1(inside);
    if (!top) $$('.enter').forEach(x => x.classList.remove('enter'));
    const over = S.open && !inside && S.st !== 'one';
    $('.lb').innerHTML = over ? `<div class="sheet ${X.sheet}">${pane(find(S.open))}${X.strip ? strip() : ''}</div>` : '';
    inert();
    const more = $('.menu'); if (more && more.getBoundingClientRect().bottom > innerHeight - 80) more.classList.add('up');
    if (key?.search !== undefined) { const i = $('[data-search]'); i?.focus(); i?.setSelectionRange?.(caret, caret); }
    else if (key?.act) ($$(`[data-act="${key.act}"]`).find(x => x.dataset.p === key.p && x.dataset.key === key.key && x.dataset.id === key.id))?.focus({ preventScroll: true });
    if (over && !$('.lb').contains(document.activeElement)) $('.lb [data-focus]').focus();
  };
  const single = () => { const f = find('Horta em maio.jpg'); S.open = f.p; return `<div class="wrap1 enter"><header class="card head1">${mark(true, 'mid1')}<div class="grow"><h1 class="cut">${esc(base(f.p))}</h1><p class="small dim">${from()}</p></div>${state()}</header><div class="card solo">${pane(f, false)}</div></div>`; };
  paint(true);
  document.addEventListener('click', event => {
    const other = event.target.closest('[data-proposal]');
    if (other && parent !== window && location.href.startsWith('about:')) { event.preventDefault(); window.parent.postMessage({ proposal: other.dataset.proposal }, '*'); return; }
    const one = event.target.closest('[data-act]');
    if (!one) { if (S.menu && !event.target.closest('.menu')) { S.menu = ''; paint(); } if (event.target.matches('.lb .sheet')) ACT.shut(); return; }
    if (!one.disabled) ACT[one.dataset.act]?.(one);
  });
  $('.dialog').addEventListener('submit', e => { e.preventDefault(); const then = waiting, v = e.target.v?.value.trim(); unask(); then?.(v); });
  document.addEventListener('input', e => { if ('search' in e.target.dataset) { S.q = e.target.value; S.open = ''; S.menu = ''; paint(); } });
  document.addEventListener('change', e => { if ('sort' in e.target.dataset) { S.sort = e.target.value; paint(); } });
  document.addEventListener('keydown', e => {
    if (e.key === 'Escape') { if (waiting) unask(); else if (S.menu) { S.menu = ''; paint(); } else if (S.open && S.st !== 'one') ACT.shut(); return; }
    if (!waiting && S.open && S.st !== 'one' && !e.target.matches('input, select') && (e.key === 'ArrowLeft' || e.key === 'ArrowRight')) { e.preventDefault(); ACT[e.key === 'ArrowLeft' ? 'prev' : 'next'](); }
  });
  // Arrastar: ficheiros do computador enviam-se; um ficheiro de lá largado em «Neste computador» guarda-se.
  let dragged = '';
  const over = $('.over1'), outside = e => [...e.dataTransfer.types].includes('Files');
  document.addEventListener('dragstart', e => { const one = e.target.closest?.('[data-drag]'); if (!one) return; dragged = one.dataset.drag; e.dataTransfer.setData('text/plain', base(dragged)); document.body.classList.add('dragging'); });
  document.addEventListener('dragend', () => { dragged = ''; document.body.classList.remove('dragging'); });
  document.addEventListener('dragover', e => { if (outside(e)) { e.preventDefault(); over.hidden = false; over.innerHTML = `<div>${ic(write() ? 'upload' : 'lock')}<b>${write() ? `Largue para enviar para «${esc(headline())}»` : 'Aqui não se podem enviar ficheiros'}</b></div>`; } else if (dragged && e.target.closest('[data-keep]')) e.preventDefault(); });
  document.addEventListener('dragleave', e => { if (!e.relatedTarget) over.hidden = true; });
  document.addEventListener('drop', e => { e.preventDefault(); over.hidden = true; document.body.classList.remove('dragging');
    if (e.dataTransfer.files.length) { if (write()) send([...e.dataTransfer.files].map(f => f.name)); else say('Aqui não se podem enviar ficheiros'); }
    else if (dragged && e.target.closest('[data-keep]')) { const list = S.sel.has(dragged) ? [...S.sel] : [dragged]; list.forEach(p => { keep(p); transfer(base(p), p, false); }); S.sel.clear(); paint(); } dragged = ''; });
  addEventListener('resize', () => paint());
  setInterval(() => { let done = false; for (const u of S.ups) { if (u.part >= 100) continue; u.part = Math.min(100, u.part + 7); if (u.part === 100) { done = true; if (u.file) { S.all = S.all.filter(f => f.p !== u.p); S.all.push(u.file); } } }
    if (done) paint(); else S.ups.forEach(u => { const bar = $(`[data-up="${u.id}"]`); if (bar) { bar.style.width = u.part + '%'; bar.closest('.going').querySelector('.nt').textContent = u.part >= 100 ? bar.closest('.going').querySelector('.nt').textContent : `${u.up ? 'A enviar' : 'A guardar'} · ${Math.floor(u.part)} %`; } }); }, 350);
}

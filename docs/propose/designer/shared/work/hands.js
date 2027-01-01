// Teclado e arrastar.
function keys() {
  addEventListener('keydown', e => {
    const box = e.target, z = Z(), ctrl = e.ctrlKey || e.metaKey, k = e.key, stop = f => { e.preventDefault(); f(); };
    if (!$('.menu').hidden) { const all = $$('.menu button:not(:disabled)'), at = all.indexOf(document.activeElement); if (k === 'Escape') return stop(() => { shutMenu(); came?.isConnected && came.focus(); }); if (k === 'ArrowDown' || k === 'ArrowUp') return stop(() => all[(at + (k === 'ArrowDown' ? 1 : -1) + all.length) % all.length].focus()); return; }
    if (!$('.dialog').hidden) { if (k === 'Escape') stop(unask); return; }
    if (S.look) { if (k === 'Escape' || k === ' ' && !box.matches('button')) return stop(ACT.shut); if (k === 'ArrowLeft') return stop(ACT.prev); if (k === 'ArrowRight') return stop(ACT.next); return; }
    if (box.matches('[data-rename]')) { if (k === 'Enter') return stop(() => rename(z, cell(box), box.value)); if (k === 'Escape') return stop(() => { z.editing = ''; paint(); }); return; }
    if (ctrl && k.toLowerCase() === 'f') return stop(() => $('.zone.now [data-search]')?.focus()); if (box.matches('[data-search]')) { if (k === 'Escape') stop(() => { z.q = ''; paint(); }); if (k === 'ArrowDown') stop(() => $('.zone.now .item')?.focus()); return; }
    if (box.matches('input, select, textarea')) return; if (e.altKey && k === 'ArrowLeft') return stop(() => ACT.back(null, z)); if (e.altKey && k === 'ArrowRight') return stop(() => ACT.ahead(null, z));
    const picked = chosen(z), one = picked[0], low = k.toLowerCase(); if (ctrl) { const act = { a: 'all', c: 'copy', x: 'cut', v: 'paste' }[low]; if (act && !(linked() && act !== 'all')) stop(() => ACT[act](null, z)); return; }
    if (box.matches('button') && (k === 'Enter' || k === ' ')) return; if (box.matches('[role=checkbox]') && (k === ' ' || k === 'Enter')) return stop(() => box.click());
    if (k === 'Backspace') return stop(() => ACT.up(null, z)); if (k === 'Escape') return stop(() => ACT.none(null, z)); if (k === 'Enter' && e.altKey && one) return stop(() => ACT.info({ dataset: one }, z)); if (k === 'Enter' && one) return stop(() => enter(z, one));
    if (k === ' ' && one && !one.d) return stop(() => { S.look = key(one.id, one.p); look(); }); if (k === 'F2' && one && !locked(z)) return stop(() => ACT.rename({ dataset: one }, z)); if (k === 'Delete' && one) return stop(() => bin(picked));
    step(e, z, k, stop);
  });
}
/** As setas andam pela lista; nas miniaturas também para os lados, e nas colunas entram e saem das pastas. */
function step(e, z, k, stop) {
  const cols = z.view === 'cols' && !z.q && !z.type, files = shown(z), at = files.findIndex(f => key(f.id, f.p) === z.at), wide = z.view === 'grid' ? Math.max(1, getComputedStyle($('.zone.now .items')).gridTemplateColumns.split(' ').length) : 1;
  if (cols && k === 'ArrowLeft') return stop(() => ACT.up(null, z)); if (cols && k === 'ArrowRight' && files[at]?.d) return stop(() => { go(z, z.id, files[at].p); const first = shown(z)[0]; if (first) { z.at = key(first.id, first.p); z.sel = new Set([z.at]); } paint(); });
  const by = { ArrowDown: wide, ArrowUp: -wide, Home: -1e9, End: 1e9, ...(wide > 1 ? { ArrowRight: 1, ArrowLeft: -1 } : {}) }[k]; if (!by || !files.length) return;
  stop(() => { const f = files[Math.max(0, Math.min(files.length - 1, at < 0 ? 0 : at + by))]; if (!z.from) z.from = key(f.id, f.p); pick(z, f, { shiftKey: e.shiftKey }); const row = $(`.zone.now .item[tabindex="0"]`); row?.focus({ preventScroll: true }); row?.scrollIntoView({ block: 'nearest' }); });
}
function drags() {
  const clean = () => { $$('.over').forEach(x => x.classList.remove('over')); $('.ghost').hidden = true; };
  const aim = e => { const spot = e.target.closest?.('[data-place], [data-into], [data-drop]'); if (!spot) return null; const box = spot.closest('.zone'), z = box && S.zones[+box.dataset.zone], id = spot.dataset.place ?? spot.dataset.id ?? z?.id; return { spot, id, path: spot.dataset.place ? (id === 'here' ? 'Transferências' : '') : spot.dataset.into ?? z.path }; };
  const moves = (e, id) => !e.ctrlKey && !linked() && (e.shiftKey || moving?.every(f => f.id === id));
  addEventListener('dragstart', e => { const row = e.target.closest?.('.item'); if (!row) return; const z = zoneOf(row), k = key(row.dataset.id, row.dataset.p); if (!z.sel.has(k)) { z.sel = new Set([z.at = k]); $$('.item', row.closest('.zone')).forEach(x => x.setAttribute('aria-selected', x === row)); }
    moving = chosen(z); e.dataTransfer.effectAllowed = 'copyMove'; e.dataTransfer.setData('text/plain', moving.map(f => base(f.p)).join('\n')); const ghost = $('.ghost'); ghost.textContent = moving.length > 1 ? `${moving.length} itens` : base(moving[0].p); ghost.hidden = false; e.dataTransfer.setDragImage(ghost, 12, 12); setTimeout(() => ghost.hidden = true); });
  addEventListener('dragover', e => { const to = aim(e); if (!to || linked()) return; const no = !place(to.id)?.on || locked(zone(to.id)) || off(zone(to.id)) || moving?.some(f => to.path === f.p && to.id === f.id); e.preventDefault(); e.dataTransfer.dropEffect = no ? 'none' : moving && moves(e, to.id) ? 'move' : 'copy'; $$('.over').forEach(x => x !== to.spot && x.classList.remove('over')); to.spot.classList.toggle('over', !no); });
  addEventListener('drop', e => { const to = aim(e); if (!to || linked()) return; e.preventDefault(); const items = moving, move = moves(e, to.id); clean(); moving = null; items ? carry(items, to.id, to.path, move) : take([...e.dataTransfer.files], to.id, to.path); });
  addEventListener('dragend', () => { clean(); moving = null; });
}

// Monta a cena, muda de uma para outra com movimento e trata dos tempos.
let layout = null, later = 0, tour = 0, held = 0, calm = matchMedia('(prefers-reduced-motion: reduce)').matches;
/** O orbe de sempre, sem o mudar. À volta, um anel diz quanto falta; ao canto, um sinal diz o que se passa. */
const orb = (t, cls = '') => `<span class="orb1 ${cls} ${t.still ? 'still' : ''} ${t.tone ?? ''}">${t.ring == null ? '' : `<svg class="ring ${t.ring === 'spin' ? 'spin' : ''}" viewBox="0 0 100 100" aria-hidden="true"><circle cx="50" cy="50" r="47"/><circle class="go" cx="50" cy="50" r="47" pathLength="1" stroke-dasharray="1" stroke-dashoffset="${t.ring === 'spin' ? .72 : 1 - t.ring}" data-ring/></svg>`}${mark(true).replace('data-act="retry"', 'data-act="orb"').replace(/(aria-label|title)="[^"]*"/g, '$1="Bindnet"')}${t.badge ? `<span class="badge1">${ic(t.badge)}</span>` : ''}</span>`;
const clock = t => t.time ? `<p class="clock num" data-time>${time(S.left)}</p>` : '';
const toggle = (key, icon, text) => `<button class="tool" data-act="tool" data-v="${key}" aria-pressed="${!!S.on[key]}" title="${text}">${ic(icon)}<span>${text}</span></button>`;
const tool = (act, icon, text, cls = '') => `<button class="tool ${cls}" data-act="${act}" title="${text}">${ic(icon)}<span>${text}</span></button>`;
/** O que se pode fazer com a imagem aberta. */
const tools = () => S.at === 'v' ? toggle('control', 'mouse', 'Controlar') + tool('mouse', 'zap', 'Interagir') + toggle('sound', 'sound', 'Som') + tool('extra', 'extend', 'Monitor extra') + toggle('full', 'monitor', 'Ecrã inteiro') + tool('leave', 'close', 'Fechar', 'bad') : toggle('sound', 'sound', 'Som') + tool('exit', 'info', 'Como sair') + tool('leave', 'close', 'Encerrar', 'bad');
const chips = t => t.who ? `<span class="who1">${[['Eu', 'green'], ...t.who].map(w => `<i class="${w[1]}" title="${w[0]}">${w[0][0]}</i>`).join('')}</span>` : '';
const cursors = t => t.who ? t.who.map((w, i) => `<span class="cur c${i} ${w[1]}" data-n="${w[0]}" aria-hidden="true"><svg viewBox="0 0 18 22"><path d="M1 1v15l4-4 3 7 3-1-3-7h6z"/></svg>${w[0]}</span>`).join('') : '';

const remote = t => `<div class="pic ${t.pic ?? ''}" aria-hidden="true"><div class="wall1"></div><div class="awin ${t.curtain ? 'gone' : ''}"><div class="acap"><i></i>Catálogo da primavera<span>— ▢ ✕</span></div><div class="aside1">${'<b></b>'.repeat(6)}</div><div class="amain">${'<b></b>'.repeat(8)}</div>${t.curtain ? `<div class="cover">${ic('extend')}<b>Está no ${HERE}</b></div>` : ''}</div><div class="abar">${'<i></i>'.repeat(7)}<span>14:32</span></div></div>`;
const buttons1 = { linux: '<span class="wb">—</span><span class="wb">▢</span><span class="wb">✕</span>', windows: '<span>—</span><span>▢</span><span>✕</span>', mac: '<i class="r"></i><i class="y"></i><i class="g"></i>' };
/** «Ver ecrã» vive numa janela do sistema; «Projetar» ocupa o monitor todo. */
function place1(html, t) {
  const view = `<div class="view">${remote(t)}${cursors(t)}${html}</div>`;
  if (S.at !== 'v' || S.on.full) return view;
  return `<div class="home" aria-hidden="true">${S.os === 'linux' ? '<p class="top2"><span>1 jan 14:32</span></p>' : S.os === 'mac' ? '<p class="top2"><b>Bindnet</b><em>14:32</em></p><div class="dock2">' + '<i></i>'.repeat(8) + '</div>' : '<div class="task2">' + '<i></i>'.repeat(7) + '<em>14:32</em></div>'}</div><section class="frame2"><header>${S.os === 'mac' ? `<span class="ctl2">${buttons1.mac}</span>` : ''}<b>${S.k === 'gate' ? PHONE : NODE}</b>${S.os === 'mac' ? '<span class="ctl2"></span>' : `<span class="ctl2">${buttons1[S.os]}</span>`}</header>${view}</section>`;
}
function draw(fresh) {
  const t = SCENES[S.k].make(), app = $('#app');
  app.className = `${S.os} at-${S.at} ${t.size} ${t.wide ? 'wide' : ''} ${S.open ? 'open' : ''} ${fresh ? 'fresh' : ''} ${S.on.full ? 'full2' : ''}`; app.innerHTML = place1(layout(t), t);
  $$('[data-act=place]').forEach(b => b.setAttribute('aria-pressed', b.dataset.v === S.at)); $$('[data-act=os]').forEach(b => b.setAttribute('aria-pressed', b.dataset.v === S.os));
  const pick = $('[data-scene]'); app.dataset.k = S.k; if (pick.dataset.of !== S.at) { pick.dataset.of = S.at; pick.innerHTML = scenesOf(S.at).map(k => `<option value="${k}">${SCENES[k].name}</option>`).join(''); } pick.value = S.k;
}
/** Muda de cena: o mesmo elemento cresce, encolhe e anda, em vez de aparecer outro. */
function paint(fresh = false) { if (!fresh || calm || !document.startViewTransition || document.hidden) return draw(fresh); document.startViewTransition(() => draw(fresh)).finished.catch(() => {}); }
function go(k, step = '') {
  if (k === 'grant') S.os = 'mac';
  clearTimeout(later); clearInterval(held); const scene = SCENES[k]; Object.assign(S, { k, step, left: scene.count ?? 0, hold: 0, bad: false, open: false }); paint(true);
  if (scene.next && !tour) { const [to, ms] = scene.next; later = setTimeout(() => to[0] === '+' ? step || go(k, to.slice(1)) : go(to), ms); }
  if (['yes', 'no'].includes(step)) later = setTimeout(go, 2600, 'live'); if (k === 'files' && step === 'go') fill(1800, () => go('files', 'sent')); if (k === 'files' && step === 'sent') later = setTimeout(go, 2600, 'live');
}
function fill(ms, done) { clearInterval(held); const from = performance.now(); held = setInterval(() => { S.hold = Math.min(1, (performance.now() - from) / ms); ring(S.hold); if (S.hold === 1) { clearInterval(held); done(); } }, 40); }
const ring = part => $$('[data-ring]').forEach(x => x.setAttribute('stroke-dashoffset', 1 - part));
function hold(on) { if (S.k !== 'exit') return; if (on) { if (!S.hold) { S.hold = .001; paint(); fill(3000, () => go('end')); } } else if (S.hold) { clearInterval(held); S.hold = 0; paint(); } }
const check = to => { const box = $('[data-pin]'); if (!box.value) return box.focus(); if (box.value === '0000') { S.bad = true; paint(); $('[data-pin]').focus(); } else go(to); };
const ACT = {
  place: b => { S.at = b.dataset.v; S.on.full = false; go(first[S.at]); }, os: b => { S.os = b.dataset.v; paint(); }, move: b => { const all = scenesOf(S.at); go(all[(all.indexOf(S.k) + +b.dataset.v + all.length) % all.length]); },
  tour: () => { if (tour) { clearInterval(tour); tour = 0; } else { tour = setInterval(() => ACT.move({ dataset: { v: 1 } }), 2600); ACT.move({ dataset: { v: 1 } }); } $('[data-act=tour]').setAttribute('aria-pressed', !!tour); $('[data-act=tour]').textContent = tour ? 'Parar' : 'Ver tudo'; },
  theme: () => { const light = document.documentElement.classList.toggle('light'); try { localStorage.proposta = light ? 'light' : 'dark'; } catch { /* sem memória */ } },
  orb: () => { if (S.k === 'lost') return go('back'); if (SCENES[S.k].make().size === 'quiet' && S.at !== 'o') { S.open = !S.open; paint(true); } }, tool: b => { const k = b.dataset.v; S.on[k] = !S.on[k]; paint(); S.open || (S.open = false); },
  how: b => { S.how = b.dataset.v; S.bad = false; paint(); $('[data-pin]')?.focus(); }, enter: () => S.how === 'ask' ? go('wait') : check('link'), wake: () => check('link'), ways: b => { S.rule = b.dataset.v; paint(); $(`[role=radio][data-v=${S.rule}]`).focus(); }, coded: () => go('uac'), leave: () => go('end'),
  drop1: () => go('files', 'go'), askmore: () => go('wait'), there: () => go('back'), refuse: () => go('free'), holding: () => {},
  arm: () => { S.step = 'arming'; paint(); later = setTimeout(() => { S.step = 'armed'; paint(); }, 800); }, yes: () => S.step === 'armed' ? go('uac', 'yes') : nudge(), no: b => b.closest('.uac') && S.step !== 'armed' ? nudge() : go('uac', 'no') };
/** Um clique antes de «Responder» não conta: o botão chama a atenção. */
function nudge() { const b = $('[data-act=arm]'); if (!b) return; b.classList.remove('nudge'); void b.offsetWidth; b.classList.add('nudge'); b.focus(); }
function begin(look) {
  layout = look; try { document.documentElement.classList.toggle('light', localStorage.proposta === 'light'); } catch { /* sem memória */ }
  const here = document.title[9].toLowerCase(), seg = (act, all) => `<div class="seg" role="group">${Object.entries(all).map(([k, n]) => `<button data-act="${act}" data-v="${k}">${n}</button>`).join('')}</div>`;
  document.body.innerHTML = `<main id="app" aria-live="polite"></main><div class="picker">${seg('place', PLACES)}<button data-act="move" data-v="-1" aria-label="Cena anterior">${ic('back')}</button><select data-scene aria-label="Cena"></select><button data-act="move" data-v="1" aria-label="Cena seguinte">${ic('right')}</button><button data-act="tour" aria-pressed="false">Ver tudo</button>${seg('os', SYSTEMS)}<span class="letters">${[...window.LETTERS ?? 'abc'].map(x => `<a href="../index.html#${x}" data-proposal="${x}" ${here === x ? 'aria-current="page"' : ''} aria-label="Proposta ${x.toUpperCase()}">${x.toUpperCase()}</a>`).join('')}</span><button data-act="theme" aria-label="Claro ou escuro">${ic('sun')}</button></div>`;
  addEventListener('click', e => { const jump = e.target.closest('[data-proposal]'); if (jump && parent !== window) { e.preventDefault(); return parent.postMessage({ proposal: jump.dataset.proposal }, '*'); } const b = e.target.closest('[data-act]'); if (!b || b.disabled) return; (ACT[b.dataset.act] ?? (() => go(b.dataset.act)))(b); });
  addEventListener('change', e => { if (e.target.matches('[data-scene]')) go(e.target.value); });
  addEventListener('pointerdown', e => e.target.closest('[data-hold]') && hold(true)); addEventListener('pointerup', () => hold(false)); addEventListener('pointercancel', () => hold(false));
  addEventListener('keydown', e => { if (e.key === 'Enter' && e.target.matches('[data-pin]')) return $('#app .btn.main').click(); if (e.key !== 'Escape') return; if (S.at === 'p' && S.k === 'live') go('exit'); if (S.k === 'exit' && !e.repeat) hold(true); if (S.k === 'mouse') go('live'); if (S.k === 'uac' && S.step === 'armed') go('uac', 'no'); });
  addEventListener('keyup', e => e.key === 'Escape' && hold(false));
  draw(true); setInterval(() => { const all = SCENES[S.k].count; if (!all || S.step === 'yes' || S.step === 'no') return; S.left = Math.max(0, S.left - 1); if (!S.left) return go(S.k === 'ask' ? 'free' : 'end'); if (S.step !== 'arming') ring(S.left / all); const text = $('[data-time]'); if (text) text.textContent = time(S.left); }, 1000);
}

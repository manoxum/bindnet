// Monta a janela da projeção e dá vida aos passos do pedido.
let draws = null, arming = 0, ending = 0;
const marks = on => mark(on, 'tiny');
const frame = html => `<div class="frame ${S.full ? 'full' : ''}">${S.full ? '' : `<header class="tbar"><span class="ic1">${ic('extend')}</span><span class="grow cut">${NODE}</span><button data-act="full" aria-label="Ecrã inteiro" title="Ecrã inteiro">▢</button><span>✕</span></header>`}${html}</div>`;
function paint(fresh = false) {
  $('#app').innerHTML = S.scene === 'allow' ? allowing() : frame(draws(talk())); $('#app').className = `in-${S.scene} is-${S.state} ${S.step} ${S.full ? 'wide' : ''} ${fresh ? 'fresh' : ''}`;
  $$('[data-act=scene]').forEach(b => b.setAttribute('aria-pressed', b.dataset.v === S.scene)); $('[data-act=state]').textContent = CASES[S.scene][S.state]; $('[data-act=full].tog').setAttribute('aria-pressed', S.full); beat();
}
function beat() { const text = $('[data-left]'), line = $('[data-line]'); if (text) text.textContent = `${Math.floor(S.left / 60)}:${String(Math.floor(S.left % 60)).padStart(2, '0')}`; if (line) line.style.width = S.left / LIMIT * 100 + '%'; }
function set(state, step = 'seen') { clearTimeout(arming); clearTimeout(ending); Object.assign(S, { state, step, left: LIMIT, digits: '', bad: false }); paint(true); }
/** A resposta fica à vista um momento; depois a projeção volta a ocupar tudo. */
function answer(step) { clearTimeout(arming); S.step = step; paint(); ending = setTimeout(() => { $('#app').classList.add('gone1'); }, 2600); }
const ACT = {
  scene: b => { S.scene = b.dataset.v; if (S.scene === 'allow') S.how = 'no'; set(Object.keys(CASES[S.scene])[0]); },
  state: () => { const all = Object.keys(CASES[S.scene]), to = all[(all.indexOf(S.state) + 1) % all.length]; if (to === 'code' && S.how === 'no') S.how = 'near'; set(to); },
  full: () => { S.full = !S.full; paint(); }, theme: () => { const light = document.documentElement.classList.toggle('light'); try { localStorage.proposta = light ? 'light' : 'dark'; } catch { /* sem memória */ } },
  arm: () => { S.step = 'arming'; paint(); arming = setTimeout(() => { S.step = 'armed'; paint(); }, READY); },
  yes: () => S.step === 'armed' ? answer('yes') : nudge(), no1: b => b.closest('.uac') && S.step !== 'armed' ? nudge() : answer('no'),
  there: () => { S.step = 'left'; paint(); }, again: () => set('ask'), retry: () => S.state === 'lost' && set('ask'), allow: () => { S.scene = 'allow'; S.how = 'near'; set('rule'); },
  border: () => set('back'), hide: () => say('Aqui fechava-se a projeção'), how: b => { S.how = b.dataset.v; paint(); $(`[data-v="${S.how}"][role=radio]`).focus(); },
  next: () => S.how === 'no' ? say('Fica desligado: só se vê o aviso') : set('code'), back: () => set('rule'), drop: () => { S.how = 'no'; set('rule'); say('Acesso retirado'); }, try: () => { S.scene = 'uac'; set('ask'); },
  match: () => { if ($('[data-code]').value.replace(/\D/g, '') === '48271906') return set('done'); S.bad = true; S.digits = ''; paint(); $('[data-code]').focus(); } };
/** Um clique antes de tempo não conta, e diz-se porquê. */
function nudge() { const b = $('[data-act=arm]'); if (!b) return; b.classList.remove('nudge'); void b.offsetWidth; b.classList.add('nudge'); b.focus(); say('Carregue primeiro em «Responder aqui»'); }
function say(text) { const t = document.createElement('div'); t.className = 'toast'; t.setAttribute('role', 'status'); t.textContent = text; $('.toasts').replaceChildren(t); setTimeout(() => t.remove(), 3000); }
function begin(look) {
  draws = look; try { document.documentElement.classList.toggle('light', localStorage.proposta === 'light'); } catch { /* sem memória */ }
  const here = document.title[9].toLowerCase();
  document.body.innerHTML = `<main id="app" aria-live="polite"></main><div class="toasts"></div><div class="picker"><div class="seg" role="group" aria-label="Ecrã da proposta">${Object.entries(SCENES).map(([k, n]) => `<button data-act="scene" data-v="${k}">${n}</button>`).join('')}</div>${[...window.LETTERS ?? 'abc'].map(x => `<a href="../index.html#${x}" data-proposal="${x}" ${here === x ? 'aria-current="page"' : ''} aria-label="Proposta ${x.toUpperCase()}">${x.toUpperCase()}</a>`).join('')}<button data-act="state" title="Trocar o estado"></button><button data-act="full" class="tog">Ecrã inteiro</button><button data-act="theme" aria-label="Claro ou escuro" title="Claro ou escuro">${ic('sun')}</button></div>`;
  addEventListener('click', e => { const jump = e.target.closest('[data-proposal]'); if (jump && parent !== window) { e.preventDefault(); return parent.postMessage({ proposal: jump.dataset.proposal }, '*'); } const b = e.target.closest('[data-act]'); if (b && !b.disabled) ACT[b.dataset.act]?.(b); });
  addEventListener('keydown', e => { if (e.target.matches('[data-code]')) { if (e.key === 'Enter') ACT.match(); return; } if (S.scene === 'uac' && S.step === 'armed' && e.key === 'Escape') answer('no'); });
  paint(true); setInterval(() => { if (!shows()) return; S.left = Math.max(0, S.left - 1); S.left ? beat() : set('lost'); }, 1000);
}

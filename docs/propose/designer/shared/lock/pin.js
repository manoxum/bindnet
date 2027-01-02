// Escrever o PIN: com as teclas ou com o rato. Os pontos dizem quantos foram escritos, nunca quais.
const dots = () => `<div class="dots ${S.bad ? 'shake' : ''}" role="img" aria-label="${S.pin.length} escritos">${'<i class="on"></i>'.repeat(S.pin.length)}${'<i></i>'.repeat(Math.max(0, 6 - S.pin.length))}</div>`;
const pad = () => `<div class="pad" role="group" aria-label="Teclado">${[1, 2, 3, 4, 5, 6, 7, 8, 9].map(n => `<button data-act="key" data-v="${n}">${n}</button>`).join('')}<button data-act="wipe" aria-label="Apagar tudo" class="soft">${ic('close')}</button><button data-act="key" data-v="0">0</button><button data-act="rub" aria-label="Apagar o último" class="soft">${ic('back')}</button></div>`;
const padKey = () => btn('pad', S.pad ? 'Esconder teclado' : 'Mostrar teclado', '', 'quiet sm', `aria-expanded="${S.pad}"`);
function put(text, from) { S.pin = text.slice(0, 32); if (text) S.bad = false; paint(); const same = from && $(`#app [data-act=${from.dataset.act}]${from.dataset.v ? `[data-v="${from.dataset.v}"]` : ''}`); if (same) same.focus(); }
/** Um PIN só serve uma vez: apaga-se ao enviar, esteja certo ou errado. */
function send() {
  if (!S.pin) return; const bad = S.pin === '0000'; S.pin = '';
  if (!bad) { S.tries = 3; return go('check'); }
  S.tries -= 1; if (!S.tries) { S.tries = 3; return go('spent'); }
  go('pin'); S.bad = true; draw(false);
}
Object.assign(ACT, { key: b => put(S.pin + b.dataset.v, b), rub: b => put(S.pin.slice(0, -1), b), wipe: b => put('', b), send, pad: b => { S.pad = !S.pad; put(S.pin, b); }, leave: () => go('end') });
['lock', 'pin'].forEach(k => ACT[k] = () => { S.pin = ''; go(k); });
addEventListener('keydown', e => {
  if (S.k !== 'pin' || e.ctrlKey || e.altKey || e.metaKey || e.target.matches('select')) return;
  if (e.key === 'Enter' && !e.target.matches('#app button')) { e.preventDefault(); send(); } else if (e.key === 'Backspace') put(S.pin.slice(0, -1)); else if (e.key === 'Escape') ACT.lock(); else if (/^\d$/.test(e.key)) put(S.pin + e.key);
});

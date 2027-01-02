// O que acontece ao carregar no painel nativo. Cada proposta chama `begin` com a sua janela.
let paint = () => {};
const say = text => { const one = document.createElement('div'); one.className = 'toast'; one.setAttribute('role', 'status'); one.innerHTML = ic('check') + `<span>${text}</span>`; $('.toasts').append(one); setTimeout(() => one.remove(), 2600); };
let answer = null, before = null;
function ask(title, text, yes, then, bad = true) {
  answer = then; before = document.activeElement;
  $('.dialog').innerHTML = `<h2>${title}</h2><p class="dim">${text}</p><div class="row" style="justify-content:flex-end">${btn('no', 'Cancelar')}${btn('yes', yes, '', bad ? 'danger' : 'main')}</div>`;
  $('.dialog').classList.add('on'); $('.veil').classList.add('on'); $('.dialog .btn').focus();
}
function unask() { $('.dialog').classList.remove('on'); $('.veil').classList.remove('on'); before?.focus?.(); answer = null; }

function give(key, id, value) {
  const r = N.rules.find(x => x.key === key), had = N.given[id][key], set = () => { N.given[id][key] = value; N.since[id + key] = 'agora mesmo'; paint(); say(value ? `${me(id).name}: permitido` : 'Retirado, já não pode'); };
  // Alargar o que é de administrador pede a pessoa à frente do Windows; reduzir vale logo.
  if (r.front && value > had) { ask('Confirmar neste Windows', `O Windows vai pedir a sua autorização e o código que aparece em ${me(id).name}.${r.risk ? ' <b>Quem controlar esse computador fica a poder fazer tudo neste, à distância.</b>' : ''}`, 'Continuar', set, r.risk); paint(); } else set();
}
const go = (page, node = '') => { Object.assign(N, { page, node }); paint(true); };
const ACT = {
  yes: () => { const then = answer; unask(); then?.(); }, no: unask,
  theme: () => { const on = document.documentElement.classList.toggle('light'); try { localStorage.proposta = on ? 'light' : ''; } catch { /* sem memória */ } },
  os: () => { N.os = N.os === 'linux' ? 'windows' : 'linux'; paint(true); },
  go: b => go(b.dataset.key), back: () => go(N.from ?? 'nodes'), side: b => { N.side = b.dataset.key; paint(); },
  node: b => { N.from = N.page; N.side = b.dataset.side ?? 'here'; go(N.page, b.dataset.id); },
  control: b => { const n = me(b.dataset.id); n.live = 'A controlar'; paint(); say(`A controlar ${n.name}`); },
  stop: b => { me(b.dataset.id).live = ''; paint(); say('Encerrado'); }, wake: () => say('Sinal enviado. Costuma demorar um minuto.'),
  extend: b => say(`${me(b.dataset.id).name} passa a ser mais um ecrã daqui`), project: b => say(`A mostrar o ecrã de ${me(b.dataset.id).name}`), send: () => say('Abria a escolha dos ficheiros'), paste: b => say(`Colado em ${me(b.dataset.id).name}`),
  ask: b => say(`Pedido enviado: ${b.dataset.what.toLowerCase()}`), pair: () => say('Abria: procurar na rede, por ID ou por QR'),
  give: b => give(b.dataset.rule, b.dataset.id, b.getAttribute('aria-checked') === 'true' ? 0 : 1),
  allow: b => give(b.dataset.rule, b.dataset.id, 1),
  accept: b => { const a = N.asks.find(x => x.id === b.dataset.id); N.asks = []; N.given[a.node].mic = 1; paint(); say('Permitido'); }, refuse: () => { N.asks = []; paint(); say('Recusado'); },
  power: () => { const flip = () => { N.on = !N.on; paint(); }; N.on ? ask('Parar o Bindnet?', 'Ninguém chega a este computador enquanto estiver parado. Também pode parar só uma parte: controle remoto ou hotspot.', 'Parar', flip) : flip(); },
  out: b => { const o = N.outs.find(x => x.id === b.dataset.id); o.on = !o.on; paint(); }, to: b => { N.to[b.dataset.id] = !N.to[b.dataset.id]; paint(); }, opt2: () => { N.sound = !N.sound; paint(); },
  mic: () => { N.micOn = !N.micOn; paint(); say(N.micOn ? 'Microfone a captar' : 'Microfone desligado'); }, micTo: b => { N.micTo[b.dataset.id] = !N.micTo[b.dataset.id]; paint(); },
  opt: b => { N.opts[b.dataset.key] = b.getAttribute('aria-checked') !== 'true'; paint(); }, channel: b => { const c = N.channels.find(x => x[0] === b.dataset.key); c[2] = !c[2]; paint(); },
  folder: b => { const f = N.folders.find(x => x.id === b.dataset.id); f.on = !f.on; paint(); }, eject: () => { N.pens = []; paint(); say('Pode retirar a pen'); }, share: () => say('Abria a escolha da pasta e de quem a vê'),
  mute: () => { N.muted = !N.muted; paint(); }, clean: () => { N.saved = []; paint(); }, openIt: b => say(`Abria: ${b.dataset.what}`), reveal: b => say(`Abria no gestor de ficheiros: ${b.dataset.what}`), open: () => say('Abria: escolher o que partilhar e até quando'),
  unmirror: () => say('Janelas repostas'), past: () => say('Abria o histórico'), all: () => ask('Encerrar tudo?', 'Acaba com todas as sessões de controle e de ecrã.', 'Encerrar tudo', () => { N.nodes.forEach(n => { n.live = ''; }); paint(); say('Tudo encerrado'); }),
  none: () => ask('Retirar a todos?', 'Nenhum computador responde mais a pedidos de administrador neste. Para voltar a dar, é preciso estar à frente dele.', 'Retirar a todos', () => { N.rules.filter(r => r.front).forEach(r => N.nodes.forEach(n => { N.given[n.id][r.key] = 0; })); paint(); say('Retirado a todos'); }),
  takeFile: () => { N.saved.unshift({ id: 's' + Date.now(), name: N.inbox[0].name, note: `De ${N.inbox[0].who}, agora mesmo` }); N.inbox = []; paint(); say('Guardado em Transferências'); }, dropFile: () => { N.inbox = []; paint(); say('Recusado'); }, cancel: () => { N.moving = []; paint(); say('Envio cancelado'); },
  grant: b => { Object.assign(N.system[N.os][+b.dataset.i], { 2: 'Ativa', 3: 1 }); paint(); say('Ativado'); }, users: () => say('Abria os utilizadores remotos'), panel: () => say('Abria o painel no navegador'), restart: () => say('A reiniciar…'), address: () => say('Abria o endereço e o ID'), projects: () => say('Abria os projetos a correr'), leave: () => say('Terminava a sessão'), quit: () => say('O Bindnet continua a funcionar sem este programa'),
  revoke: () => ask('Revogar o emparelhamento?', 'Acessos, pastas e serviços param já, e o outro é avisado.', 'Revogar', () => go('nodes')),
  menu: () => { N.menu = !N.menu; paint(); },
};

function drag() {
  let from = null;
  document.addEventListener('pointerdown', e => { const cell = e.target.closest('.cell.full'); if (cell) { from = cell; cell.firstElementChild.classList.add('lift'); e.preventDefault(); } });
  document.addEventListener('pointermove', e => { if (from) $$('.cell').forEach(c => c.classList.toggle('over', c === document.elementFromPoint(e.clientX, e.clientY)?.closest('.cell'))); });
  document.addEventListener('pointerup', e => { if (!from) return; const a = from.dataset.cell, to = document.elementFromPoint(e.clientX, e.clientY)?.closest('.cell')?.dataset.cell; from = null;
    if (to === undefined) return paint(); if (to === a) { const id = N.cells[a]; if (id !== 'me') { N.from = N.page; N.side = 'use'; go(N.page, id); } return paint(); }
    const was = N.cells[to]; N.cells[to] = N.cells[a]; if (was) N.cells[a] = was; else delete N.cells[a]; paint(); });
}
const chrome = (title, lead = '', cls = '') => `<header class="bar1 ${cls}"><div class="lead">${lead}</div><div class="mid"><span class="ic logo">${ICONS.nodes}</span><b>${title}</b></div><div class="ctl" aria-hidden="true"><span class="win-only">–</span><span class="win-only">▢</span><span>✕</span></div></header>`;

function begin(view) {
  try { document.documentElement.classList.toggle('light', localStorage.proposta === 'light'); } catch { /* sem memória */ }
  const here = document.title[9].toLowerCase();
  document.body.innerHTML = `<main id="page"></main><div class="veil" data-act="no"></div><div class="dialog" role="alertdialog" aria-modal="true"></div><div class="toasts"></div>
    <div class="picker">${[...window.LETTERS ?? 'abcdefgh'].map(x => `<a href="../index.html#${x}" data-proposal="${x}" ${here === x ? 'aria-current="page"' : ''} aria-label="Proposta ${x.toUpperCase()}"><span class="hide-sm">Proposta</span> ${x.toUpperCase()}</a>`).join('')}<button class="os" data-act="os"></button><button data-act="theme" aria-label="Claro ou escuro" title="Claro ou escuro">${ic('sun')}</button></div>`;
  paint = (top = false) => {
    const at = top ? 0 : $('.body')?.scrollTop ?? 0, key = document.activeElement?.dataset ?? {};
    document.documentElement.classList.toggle('linux', N.os === 'linux'); document.documentElement.classList.toggle('windows', N.os === 'windows');
    $('.os').innerHTML = N.os === 'linux' ? 'Linux' : 'Windows'; $('.os').title = 'Trocar entre Windows e Linux';
    $('#page').innerHTML = `<div class="desk">${view()}</div>`; if (!top) $$('.enter').forEach(x => x.classList.remove('enter')); if (!top) $('.win')?.style.setProperty('animation', 'none'); if ($('.body')) $('.body').scrollTop = at;
    if (key.act) $$(`[data-act="${key.act}"]`).find(x => x.dataset.id === key.id && x.dataset.key === key.key && x.dataset.rule === key.rule)?.focus({ preventScroll: true });
  };
  paint(true); drag();
  document.addEventListener('click', event => {
    const other = event.target.closest('[data-proposal]');
    if (other && parent !== window && location.href.startsWith('about:')) { event.preventDefault(); parent.postMessage({ proposal: other.dataset.proposal }, '*'); return; }
    const one = event.target.closest('[data-act]'); if (one && !one.disabled) ACT[one.dataset.act]?.(one);
  });
  document.addEventListener('change', event => { const d = event.target.dataset; if (d.rule) give(d.rule, d.id, +event.target.value); if ('mic' in d) { N.mic = event.target.value; paint(); say('Entrada trocada'); } });
  document.addEventListener('keydown', event => { if (event.key === 'Escape') answer ? unask() : N.menu && ACT.menu(); });
  setInterval(() => { for (const f of N.moving) f.part = f.part >= 99 ? 12 : f.part + 1; $$('[data-part]').forEach(x => { x.textContent = N.moving[0]?.part; }); $$('.bar i').forEach(x => { x.style.width = N.moving[0]?.part + '%'; }); }, 700);
}

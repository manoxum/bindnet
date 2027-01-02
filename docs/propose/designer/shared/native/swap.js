// Passar de um nó para outro sem sair dos detalhes. Cada proposta escolhe uma das três formas em `SWAP`.
// Fica-se no mesmo separador e no mesmo sítio da página; Alt+← e Alt+→ fazem o mesmo pelas teclas.
const plainHero = V.hero, beside = (id, step) => { const at = N.nodes.findIndex(n => n.id === id), all = N.nodes.length; return N.nodes[(at + step + all) % all]; };
const arrow = (n, step) => { const to = beside(n.id, step); return `<button class="btn icon sm quiet" data-act="swap" data-id="${to.id}" data-step="${step}" aria-label="${step < 0 ? 'Nó anterior' : 'Nó seguinte'}: ${to.name}" title="${to.name}  (Alt+${step < 0 ? '←' : '→'})">${ic(step < 0 ? 'back' : 'right')}</button>`; };
const light = n => `<i class="lamp ${n.live ? 'busy' : n.on ? 'on' : ''}"></i>`;
const acts = n => plainHero(n).replace(/^[\s\S]*?(?=<div class="acts">)/, '');
const FORMS = {
  // Todos os nós numa fila, sempre à vista.
  row: n => `<div class="fleet" role="tablist" aria-label="Nós">${N.nodes.map(x => `<button role="tab" data-act="swap" data-id="${x.id}" aria-selected="${x.id === n.id}" title="${x.name}"><span class="ic">${ICONS[x.icon]}</span><span class="cut">${x.name}</span>${light(x)}</button>`).join('')}</div>` + plainHero(n),
  // O nome do nó é um botão que abre a lista.
  name: n => plainHero(n).replace(/<h1>[\s\S]*?<\/h1>/, `<div class="pickname"><button data-act="names" aria-expanded="${!!N.names}" aria-haspopup="true" title="Mudar de nó"><h1 class="cut">${n.name}</h1><span class="ic turnd">${ICONS.right}</span></button>${N.names ? `<div class="menu names" role="menu">${N.nodes.map(x => `<button role="menuitem" data-act="swap" data-id="${x.id}" class="${x.id === n.id ? 'at' : ''}">${face(x.icon, x.live ? 'ok' : x.on ? 'blue' : '')}${two(x.name, state(x))}${x.id === n.id ? ic('check') : ''}</button>`).join('')}</div>` : ''}</div>`).replace('</div></div>\n', `</div><span class="steps">${arrow(n, -1)}${arrow(n, 1)}</span></div>\n`),
  // O nó ao meio e os vizinhos aos lados: carrega-se no do lado e ele vem para o meio.
  wheel: n => { const a = beside(n.id, -1), b = beside(n.id, 1), peek = (x, step) => `<button class="peek" data-act="swap" data-id="${x.id}" data-step="${step}" aria-label="${step < 0 ? 'Nó anterior' : 'Nó seguinte'}: ${x.name}" title="${x.name}">${step < 0 ? ic('back') : ''}<span><span class="ball">${ic(x.icon)}${light(x)}</span><span class="small cut">${x.name}</span></span>${step > 0 ? ic('right') : ''}</button>`;
    return `<div class="wheel">${peek(a, -1)}<div class="mid1"><span class="orb ${n.on ? '' : 'rest'}">${ic(n.icon)}</span><h1>${n.name}</h1><p class="small dim">${n.os} · ${state(n)}</p><p class="beads">${N.nodes.map(x => `<button data-act="swap" data-id="${x.id}" aria-label="${x.name}" title="${x.name}" aria-current="${x.id === n.id}"></button>`).join('')}</p></div>${peek(b, 1)}</div>` + acts(n); },
};
V.hero = n => FORMS[SWAP](n);
const swap = (id, step) => { if (id === N.node) { N.names = false; return paint(); } const was = N.nodes.findIndex(n => n.id === N.node), to = N.nodes.findIndex(n => n.id === id); N.names = false; N.node = id; paint(); const way = +step || to - was; $('.hero, .wheel')?.classList.add(way < 0 ? 'from-l' : 'from-r'); $$('.pair > div').forEach(x => x.classList.add('fresh1')); $('.fleet [aria-selected=true]')?.scrollIntoView({ block: 'nearest', inline: 'nearest' }); };
Object.assign(ACT, { swap: b => { const { id, step } = b.dataset; swap(id, step); ($(`[data-act=swap][data-step="${step}"]`) ?? $(`.fleet [data-id="${id}"]`) ?? $('[data-act=names]'))?.focus({ preventScroll: true }); }, names: () => { N.names = !N.names; paint(); if (N.names) $('.names .at').focus(); } });
addEventListener('click', e => { if (N.names && !e.target.closest('.pickname')) { N.names = false; paint(); } });
addEventListener('keydown', e => {
  if (e.key === 'Escape' && N.names) { N.names = false; paint(); return $('[data-act=names]').focus(); }
  const step = { ArrowLeft: -1, ArrowRight: 1 }[e.key]; if (step && e.altKey && N.node && N.shown) { e.preventDefault(); swap(beside(N.node, step).id, step); }
  const line = { ArrowUp: -1, ArrowDown: 1 }[e.key]; if (line && N.names) { e.preventDefault(); const all = $$('.names button'); all[(all.indexOf(document.activeElement) + line + all.length) % all.length].focus(); }
});
// A roda com a lista no centro: os vizinhos ao lado, todos ao carregar no do meio.
FORMS.pick = n => FORMS.wheel(n).replace(/<div class="mid1">([\s\S]*?)<h1>([\s\S]*?)<\/h1>([\s\S]*?<\/p>)/, (_, orb, name, rest) => `<div class="mid1 pickname"><button class="core1" data-act="names" aria-expanded="${!!N.names}" aria-haspopup="true" title="Ver todos os nós">${orb}<span class="called"><h1 class="cut">${name}</h1><span class="ic turnd">${ICONS.right}</span></span>${rest}</button>${N.names ? `<div class="menu names" role="menu">${N.nodes.map(x => `<button role="menuitem" data-act="swap" data-id="${x.id}" class="${x.id === n.id ? 'at' : ''}">${face(x.icon, x.live ? 'ok' : x.on ? 'blue' : '')}${two(x.name, state(x))}${x.id === n.id ? ic('check') : ''}</button>`).join('')}</div>` : ''}`)
  // Com muitos nós, as bolinhas não cabem: diz-se só em qual se está.
  .replace(/<p class="beads">[\s\S]*?<\/p>/, all => N.nodes.length > 7 ? `<p class="small dim">${N.nodes.indexOf(n) + 1} de ${N.nodes.length}</p>` : all);
Object.assign(N, { mode: 'wide', last: 'wide', node: 'laptop', from: 'nodes', asks: [] });

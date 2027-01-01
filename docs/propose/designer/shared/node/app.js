// O que acontece ao carregar. Cada proposta chama `start` com a sua página.
let draw = () => {};
const allPerms = () => S.perms.flatMap(g => g.items);
const granted = g => g.items.filter(i => i.choice ? i.value !== (g.native ? 0 : 2) : i.on).length;
const LIVE = {
  ms: () => S.ms + ' ms', up: () => S.up.toFixed(1).replace('.', ',') + ' Mbit/s', down: () => S.down.toFixed(1).replace('.', ',') + ' Mbit/s',
  time: () => { const s = Math.floor((Date.now() - S.started) / 1000); return s < 3600 ? `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}` : `${Math.floor(s / 3600)} h`; },
  seen: () => Math.floor(Date.now() / 1000) % 14 + 1,
  local: () => S.local ? 'Ligado: os nomes aparecem sozinhos' : 'Desligado', ssh: () => S.ssh ? `${S.name} pode entrar` : 'Não oferecido',
  sessions: () => S.asked.some(a => !a.mine) ? 'Um pedido à espera da sua resposta' : S.sessions.some(s => s.live) ? 'Controle a decorrer' : S.sessions.length ? plural(S.sessions.length, 'acordo', 'acordos') + ' em vigor' : 'Nada em vigor',
  perms: () => { const all = S.perms.filter(g => !g.native), on = all.reduce((n, g) => n + (g.on ? granted(g) : 0), 0), most = all.reduce((n, g) => n + g.items.length, 0); return on === most ? 'Tudo o que é comum está permitido' : on ? `${on} de ${most} permitidas` : 'Não pode fazer nada aqui'; },
  sites: () => `${S.sites.length} para usar, ${S.offered.length} oferecidos`, access: () => S.access.length ? plural(S.access.length, 'senha', 'senhas') + ' de acesso' : 'Sem senhas',
  channels: () => `${S.channels.filter(c => c.open).length} de ${S.channels.length} canais ligados`, system: () => { const n = S.system.filter(s => !s.on).length; return n ? plural(n, 'por autorizar', 'por autorizar') : 'Tudo autorizado'; },
};
for (const { key } of S.perms) LIVE['perm-' + key] = () => { const g = S.perms.find(x => x.key === key); return !g.on ? 'Não permitido' : g.native && !granted(g) ? 'Não permitido; pede confirmação no Windows' : granted(g) === g.items.length ? 'Tudo permitido' : `${granted(g)} de ${g.items.length} permitidas`; };

function spark() {
  // Devolve os dois traçados: a área e a linha.
  const top = Math.max(8, ...S.history), at = (v, i) => `${(i / (S.history.length - 1) * 300).toFixed(1)} ${(46 - v / top * 38).toFixed(1)}`, line = 'M' + S.history.map(at).join(' L');
  return [`${line} L300 50 L0 50Z`, line];
}
function refresh() {
  $$('[data-live]').forEach(one => { const now = LIVE[one.dataset.live](); if (one.textContent !== String(now)) one.textContent = now; });
  for (const g of S.perms) $$(`[data-tile="${g.key}"]`).forEach(one => one.classList.toggle('ok', g.on && granted(g) > 0));
  // Muda só o traçado, para a animação não recomeçar a cada medida.
  const [area, line] = spark(), stroke = '<path fill="none" stroke="currentColor" stroke-width="2" vector-effect="non-scaling-stroke"/>';
  $$('.spark').forEach(one => {
    if (!one.children.length) one.innerHTML = '<path fill="currentColor" opacity=".12"/>' + stroke + (one.classList.contains('flow') ? stroke : '');
    [...one.children].forEach((path, i) => path.setAttribute('d', i ? line : area));
  });
}
function part(name) { $$(`[data-part="${name}"]`).forEach(one => { one.innerHTML = name === 'sites' ? P.sites(+one.dataset.limit || 99, 'fav' in one.dataset) : P[name](); }); refresh(); }
const say = text => { const one = document.createElement('div'); one.className = 'toast'; one.setAttribute('role', 'status'); one.innerHTML = ic('check') + `<span>${text}</span>`; $('.toasts').append(one); setTimeout(() => one.remove(), 2600); };

let answer = null, before = null;
function ask(head, text, yes, then, bad = true) {
  answer = then; before = document.activeElement;
  $('.dialog').innerHTML = `<h2>${head}</h2><p class="dim">${text}</p><div class="row" style="justify-content:flex-end">${btn('no', 'Cancelar')}${btn('yes', yes, '', bad ? 'danger' : 'main')}</div>`;
  $('.dialog').classList.add('on'); $('.veil.high').classList.add('on'); $('.dialog .btn').focus();
}
function unask() { $('.dialog').classList.remove('on'); $('.veil.high').classList.remove('on'); before?.focus?.(); answer = null; }
function drawer(html) { before = document.activeElement; $('.drawer').innerHTML = html; $('.drawer').classList.add('on'); $('.veil').classList.add('on'); refresh(); $('.drawer button')?.focus(); }
function undrawer() { $('.drawer').classList.remove('on'); $('.veil').classList.remove('on'); before?.focus?.(); }
const closeMenus = () => $$('.menu').forEach(one => one.remove());

const ACT = {
  yes: () => { const then = answer; unask(); then?.(); }, no: unask, shut: undrawer,
  theme: () => { const on = document.documentElement.classList.toggle('light'); try { localStorage.proposta = on ? 'light' : ''; } catch { /* sem memória */ } },
  back: () => say('Voltava à lista de nós'), displays: () => say('Abria a página Ecrãs'), project: () => say(`A projetar o ${S.name} neste monitor`), send: () => say('Escolha os ficheiros a enviar'),
  control: () => { const had = S.sessions.find(s => s.key === 'control'); if (!had) S.sessions.unshift({ key: 'control', name: 'Controle remoto', icon: 'mouse', detail: 'Nos dois sentidos, com ecrã e som', live: true }); else had.live = true; S.started = Date.now(); part('sessions'); say(`A controlar ${S.name}`); },
  extend: () => { if (S.sessions.some(s => s.key === 'display')) return say(`A estender para ${S.name}`); if (!S.asked.some(a => a.mine)) S.asked.push({ key: 'display', name: 'Pediu ecrã externo', icon: 'extend', detail: `À espera da resposta de ${S.name}`, mine: true }); part('sessions'); say('Pedido enviado'); },
  end: b => { const one = S.sessions.find(s => s.key === b.dataset.key); ask(`Encerrar ${one.name.toLowerCase()}?`, 'Para já, dos dois lados. Para voltar, é preciso novo acordo.', 'Encerrar', () => { S.sessions = S.sessions.filter(s => s !== one); part('sessions'); say('Acordo encerrado'); }); },
  accept: b => { const a = S.asked.find(x => x.key === b.dataset.key); S.asked = S.asked.filter(x => x !== a); S.ssh = true; $$('[data-act=ssh]').forEach(x => x.setAttribute('aria-checked', true)); part('sessions'); say('Aceite: o terminal ficou oferecido'); },
  refuse: b => { S.asked = S.asked.filter(x => x.key !== b.dataset.key); part('sessions'); say('Pedido fechado'); },
  pick: () => say('Abria a escolha dos serviços com nome *.local.com'), who: () => say('Abria a escolha de quem entra no terminal'),
  allow: b => { const c = S.channels.find(x => x.key === b.dataset.channel), u = b.dataset.use, on = c.allow.includes(u); if (on && S.channels.filter(x => x.allow.includes(u)).length === 1) return say('Tem de ficar pelo menos um canal'); c.allow = on ? c.allow.filter(x => x !== u) : [...c.allow, u]; $$(`[data-channel="${c.key}"][data-use="${u}"]`).forEach(x => x.setAttribute('aria-pressed', !on)); },
  fold: b => { const on = b.getAttribute('aria-expanded') !== 'true'; b.setAttribute('aria-expanded', on); b.closest('.group').querySelector('.fold').classList.toggle('on', on); },
  group: b => { const g = S.perms.find(x => x.key === b.dataset.key); g.on = !g.on; b.setAttribute('aria-checked', g.on); const box = b.closest('.group'); box.classList.toggle('off', !g.on); $$('.fold .sw', box).forEach(x => { x.disabled = !g.on; }); },
  perm: b => { const i = allPerms().find(x => x.key === b.dataset.key); i.on = !i.on; b.setAttribute('aria-checked', i.on); },
  admin: b => { const i = allPerms().find(x => x.key === b.dataset.key); if (i.on) { i.on = false; b.setAttribute('aria-checked', false); return say('Acesso retirado'); } ask('Continuar no Windows', `«${i.name}» só se dá à frente deste computador. O Windows vai pedir a sua confirmação e mostrar o código a comparar.`, 'Continuar', () => { i.on = true; b.setAttribute('aria-checked', true); refresh(); say('Autorizado no Windows'); }, false); },
  grant: b => { S.system.find(x => x.key === b.dataset.key).on = true; part('system'); say('Autorizado'); },
  restore: b => { S.restore = !S.restore; b.setAttribute('aria-checked', S.restore); }, local: b => { S.local = !S.local; b.setAttribute('aria-checked', S.local); }, ssh: b => { S.ssh = !S.ssh; b.setAttribute('aria-checked', S.ssh); },
  addAccess: () => { S.access.push({ id: Date.now(), name: `Acesso ${S.access.length + 1}`, detail: 'Só PIN · sem som' }); part('access'); say('Acesso criado'); }, edit: () => say('Abria a edição deste acesso'),
  drop: b => { const a = S.access.find(x => x.id === +b.dataset.id); ask(`Apagar «${esc(a.name)}»?`, 'Quem o usava passa a precisar da sua autorização.', 'Apagar', () => { S.access = S.access.filter(x => x !== a); part('access'); say('Acesso apagado'); }); },
  open: b => say(`Abria https://${b.dataset.host}`), fav: b => { const s = S.sites.find(x => x.host === b.dataset.host); s.fav = !s.fav; part('sites'); say(s.fav ? 'Junto aos favoritos' : 'Retirado dos favoritos'); },
  only: b => { S.onlyFav = !S.onlyFav; b.setAttribute('aria-pressed', S.onlyFav); b.classList.toggle('main', S.onlyFav); part('sites'); },
  offer: () => { const next = S.mine.find(x => !S.offered.includes(x)); if (!next) return say('Já oferece todos'); S.offered.push(next); part('offer'); say(`${next} oferecido`); }, unoffer: b => { S.offered = S.offered.filter(x => x !== b.dataset.name); part('offer'); },
  boost: () => say('A procurar um caminho melhor…'), routes: () => say('Abria as rotas'), cert: () => say('Certificado válido até novembro'), copy: () => say('Copiado'),
  revoke: () => ask('Revogar o emparelhamento?', `Deixa de valer já: acessos, pastas e serviços param, e ${S.name} é avisado.`, 'Revogar', () => say('Na página verdadeira, voltava à lista')),
  more: b => { if ($('.menu', b.parentNode)) return closeMenus(); closeMenus(); b.parentNode.insertAdjacentHTML('beforeend', `<div class="menu">${[['boost', 'Reforçar canal', 'pulse'], ['routes', 'Rotas', 'route'], ['cert', 'Certificado', 'cert']].map(m => `<button data-act="${m[0]}">${ic(m[2])}${m[1]}</button>`).join('')}<button class="bad" data-act="revoke">${ic('unlink')}Revogar emparelhamento</button></div>`); return 'keep'; },
};

function start(page, more = {}) {
  Object.assign(ACT, more);
  try { document.documentElement.classList.toggle('light', localStorage.proposta === 'light'); } catch { /* sem memória */ }
  const here = document.title[9].toLowerCase(), nav = [['nodes', 'Ligados'], ['folder', 'Pastas'], ['monitor', 'Ecrãs'], ['sound', 'Som'], ['terminal', 'Terminal'], ['phone', 'Celular'], ['cam', 'Câmara e micro']], root = document.documentElement.dataset, all = [...window.LETTERS ?? root.all ?? 'abcd'];
  if ('users' in root) nav.splice(1, 0, ['users', 'Utilizadores remotos']);
  draw = () => { $('#page').innerHTML = page(); refresh(); };
  document.body.innerHTML = `<div class="shell"><div class="top"><nav aria-hidden="true">${nav.map((n, i) => `<span ${i === +(root.nav ?? 0) ? 'class="at"' : ''}>${ic(n[0])}${n[1]}</span>`).join('')}</nav></div><main id="page"></main></div>
    <div class="veil" data-act="shut"></div><aside class="drawer" role="dialog" aria-label="Detalhes"></aside><div class="veil high" data-act="no"></div><div class="dialog" role="alertdialog" aria-modal="true"></div><div class="toasts"></div>
    <div class="picker">${all.map(x => `<a href="../index.html#${x}" data-proposal="${x}" ${here === x ? 'aria-current="page"' : ''} aria-label="Proposta ${x.toUpperCase()}"><span class="hide-sm">Proposta</span> ${x.toUpperCase()}</a>`).join('')}<button data-act="theme" aria-label="Claro ou escuro">${ic('sun')}</button></div>`;
  draw();
  // No index.html vivem todas num só ficheiro: quem troca é a página de fora.
  document.addEventListener('click', event => { const other = event.target.closest('[data-proposal]'); if (other && parent !== window && location.href.startsWith('about:')) { event.preventDefault(); parent.postMessage({ proposal: other.dataset.proposal }, '*'); } const b = event.target.closest('[data-act]'); if (!b || ACT[b.dataset.act]?.(b) !== 'keep') closeMenus(); refresh(); });
  document.addEventListener('input', event => { if (event.target.matches('[data-search]')) { S.query = event.target.value; part('sites'); } });
  document.addEventListener('change', event => { const key = event.target.dataset.choice; if (key) { allPerms().find(i => i.key === key).value = event.target.selectedIndex; refresh(); say('Guardado'); } });
  document.addEventListener('keydown', event => { if (event.key === 'Escape') $('.dialog.on') ? unask() : $('.drawer.on') ? undrawer() : closeMenus(); });
  setInterval(() => { S.ms = 2 + Math.floor(Math.random() * 4); S.up = 1.2 + Math.random(); S.down = Math.random() * .6; S.history = [...S.history.slice(1), S.ms]; refresh(); }, 1200);
}

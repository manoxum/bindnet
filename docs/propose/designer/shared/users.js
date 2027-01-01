// Utilizadores remotos deste computador, e o acordo de cada um. Dados inventados.
const PENS = ['Nunca', 'Decidir em cada uma', 'Sempre'], ADMIN = ['Não', 'Só na rede local', 'Também pela internet'];
const RULES = [
  { key: 'files', name: 'Ficheiros', icon: 'file', items: [{ key: 'f1', name: 'Enviar ficheiros para aqui' }, { key: 'f2', name: 'Usar a área de transferência' }, { key: 'f3', name: 'Ver os ficheiros partilhados aqui' }] },
  { key: 'folders', name: 'Pastas e pens', icon: 'folder', items: [{ key: 'd1', name: 'Oferecer pastas' }, { key: 'd2', name: 'Usar as pens daqui', note: 'Nunca o disco do sistema.', choice: PENS }] },
  { key: 'control', name: 'Controle e ecrã', icon: 'mouse', items: [{ key: 'c1', name: 'Mexer no rato e no teclado' }, { key: 'c2', name: 'Ver o ecrã e ouvir o som' }, { key: 'c3', name: 'Usar este ecrã como monitor' }] },
  { key: 'admin', name: 'Administrador do Windows', icon: 'shield', native: true, items: [{ key: 'a1', name: 'Responder a pedidos de administrador (UAC)', choice: ADMIN }, { key: 'a2', name: 'Mexer em janelas de administrador' }, { key: 'a3', name: 'Desbloquear o ecrã' }] },
  { key: 'ssh', name: 'Terminal SSH', icon: 'terminal', items: [{ key: 't1', name: 'Abrir uma linha de comandos' }] },
];
// O acordo padrão do nó. `own` guarda só o que um utilizador tem de diferente; `null` segue o padrão.
const STD = { f1: 1, f2: 1, f3: 1, d1: 0, d2: 0, c1: 1, c2: 1, c3: 0, a1: 0, a2: 0, a3: 0, t1: 0 };
const NODES = ['Escritório', 'Portátil da sala', 'Loja'];
let USERS = [
  { id: 'u1', name: 'Marta', on: true, pin: true, pass: true, from: [], own: null, seen: 'Entrou hoje às 09:12, pelo Escritório' },
  { id: 'u2', name: 'Suporte técnico', on: true, pin: false, pass: true, from: ['Escritório'], own: { c3: 1, d2: 1, f3: 0, t1: 1 }, seen: 'Entrou há 3 dias, pelo Escritório' },
  { id: 'u3', name: 'Visitante', on: false, pin: true, pass: false, from: ['Portátil da sala'], own: { f1: 0, f2: 0, c1: 0 }, seen: 'Nunca entrou' },
];
const user = id => USERS.find(u => u.id === id), rule = key => RULES.find(g => g.key === key), one = key => RULES.flatMap(g => g.items).find(i => i.key === key);
const worth = (who, key) => user(who)?.own?.[key] ?? STD[key];
const differs = (who, key) => who !== 'std' && worth(who, key) !== STD[key];
const changes = (who, items = RULES.flatMap(g => g.items)) => items.filter(i => differs(who, i.key)).length;
const word = (i, v) => i.choice ? i.choice[v].toLowerCase() : v ? 'permitido' : 'não permitido';
const followers = () => USERS.filter(u => !u.own).length;
const mode = u => !u.pin && !u.pass ? 'Falta o PIN ou a senha' : !u.own ? 'Segue o acordo padrão' : `Acordo específico · ${plural(changes(u.id), 'diferença', 'diferenças')}`;
const keys = u => u.pin && u.pass ? 'PIN e senha' : u.pin ? 'Só PIN, só por perto' : u.pass ? 'Só senha' : 'Sem PIN nem senha: não entra';
const where = u => u.from.length ? u.from.join(', ') : 'Qualquer nó emparelhado';
const face2 = u => `<span class="who ${u.on ? '' : 'off'}">${esc(u.name.slice(0, 1).toUpperCase())}</span>`;

const control = (who, g, i) => { const v = worth(who, i.key), at = `data-who="${who}" data-key="${i.key}"`; return i.choice
  ? `<select data-pick ${at} aria-label="${i.name}">${i.choice.map((c, n) => `<option ${n === v ? 'selected' : ''}>${c}</option>`).join('')}</select>` : sw('rule', v, i.name, at); };
// O acordo, grupo a grupo. Num utilizador assinala o que foge ao padrão e deixa repô-lo.
const agreement = who => RULES.map(g => {
  const on = g.items.filter(i => worth(who, i.key)).length, n = changes(who, g.items), tile = on ? 'style="background:hsl(var(--primary) / .14);color:hsl(var(--primary))"' : '';
  const note = on === g.items.length ? 'Tudo permitido' : on ? `${on} de ${g.items.length}${n ? '' : ' permitidas'}` : g.native ? 'Não permitido; pede confirmação no Windows' : 'Não permitido', mark = n ? `<span class="pill diff hide-sm">${plural(n, 'diferente', 'diferentes')}</span>` : '';
  return g.items.length === 1 ? plain(g.icon, g.name, n ? `${note} · padrão: ${word(g.items[0], STD[g.items[0].key])}` : note, mark + control(who, g, g.items[0]), tile)
    : item(`rule:${who}/${g.key}`, g.icon, g.name, note + (n ? `<span class="differ show-sm"> · ${plural(n, 'diferente', 'diferentes')}</span>` : ''), mark + (g.native ? '' : sw('rules', on, g.name, `data-who="${who}" data-key="${g.key}"`)), tile);
}).join('');
const INSIDE = {
  rule: path => { const [who, key] = path.split('/'), g = rule(key); return `<ul class="list">${g.items.map(i => `<li class="wrap"><div class="grow" style="min-width:10rem"><div>${i.name}</div>${differs(who, i.key) ? `<div class="small differ">Padrão: ${word(i, STD[i.key])} · <button data-act="same" data-who="${who}" data-key="${i.key}">repor</button></div>` : i.note ? `<div class="small dim">${i.note}</div>` : ''}</div>${control(who, g, i)}</li>`).join('')}</ul>${g.native ? '<p class="small dim">Só se dá à frente deste computador: o Windows pede a sua confirmação.</p>' : ''}`; },
  key: path => { const [id, kind] = path.split('/'), u = user(id), pin = kind === 'pin'; return `<div class="row wrap"><label class="field grow" style="min-width:11rem">${ic('key')}<input data-secret type="text" ${pin ? 'inputmode="numeric" maxlength="12"' : ''} autocomplete="off" placeholder="${pin ? '4 a 12 algarismos' : 'Pelo menos 8 caracteres'}" aria-label="${pin ? 'Novo PIN' : 'Nova senha'}"></label>${btn('secret', 'Guardar', '', 'sm main', `data-who="${id}" data-key="${kind}"`)}${u[kind] ? btn('unsecret', 'Retirar', '', 'sm quiet', `data-who="${id}" data-key="${kind}"`) : ''}</div>`; },
  from: id => { const u = user(id); return `<ul class="list"><li><span class="grow">Qualquer nó emparelhado</span>${sw('anywhere', !u.from.length, 'Qualquer nó emparelhado', `data-who="${id}"`)}</li>${NODES.map(n => `<li><span class="grow">${n}</span>${sw('from', !u.from.length || u.from.includes(n), n, `data-who="${id}" data-key="${n}"`)}</li>`).join('')}</ul>`; },
};
// Como entra: PIN, senha e de onde.
const entry = u => item(`key:${u.id}/pin`, 'key', 'PIN', u.pin ? 'Definido · só serve por perto' : 'Não definido') + item(`key:${u.id}/pass`, 'lock', 'Senha', u.pass ? 'Definida · serve de qualquer lado' : 'Não definida') + item(`from:${u.id}`, 'server', 'De onde pode entrar', where(u));
const which = u => `<div class="seg" role="group" aria-label="Acordo de ${esc(u.name)}"><button data-act="follow" data-who="${u.id}" aria-pressed="${!u.own}">Acordo padrão</button><button data-act="specific" data-who="${u.id}" aria-pressed="${!!u.own}">Acordo específico</button></div>`;

let paint = () => {};
const put = (who, key, v) => { if (who === 'std') STD[key] = v; else { const u = user(who); u.own = { ...u.own }; if (v === STD[key]) delete u.own[key]; else u.own[key] = v; } };
// Dar acesso de administrador passa sempre pelo Windows; retirá-lo é imediato.
const change = (who, key, v) => { const go = () => { put(who, key, v); paint(); }; if (RULES.find(g => g.native).items.some(i => i.key === key) && v > worth(who, key)) { ask('Continuar no Windows', `«${one(key).name}» só se dá à frente deste computador. O Windows vai pedir a sua confirmação.`, 'Continuar', () => { go(); say('Autorizado no Windows'); }, false); paint(); } else go(); };
const USER_ACTS = {
  rule: b => change(b.dataset.who, b.dataset.key, +!worth(b.dataset.who, b.dataset.key)),
  rules: b => { const { who, key } = b.dataset, items = rule(key).items, on = items.some(i => worth(who, i.key)); items.forEach(i => put(who, i.key, on ? 0 : i.choice ? 1 : 1)); paint(); },
  same: b => { put(b.dataset.who, b.dataset.key, STD[b.dataset.key]); paint(); },
  follow: b => { const u = user(b.dataset.who), go = () => { u.own = null; paint(); say(`${esc(u.name)} segue o acordo padrão`); }; if (!u.own) return; changes(u.id) ? ask('Voltar ao acordo padrão?', `${plural(changes(u.id), 'diferença', 'diferenças')} de ${esc(u.name)} deixam de valer.`, 'Voltar ao padrão', go) : go(); },
  specific: b => { const u = user(b.dataset.who); u.own ??= {}; paint(); },
  enable: b => { const u = user(b.dataset.who); u.on = !u.on; paint(); say(u.on ? `${esc(u.name)} pode entrar` : `${esc(u.name)} suspenso`); },
  secret: b => { const { who, key } = b.dataset, v = b.parentNode.querySelector('input').value; if (key === 'pin' ? !/^\d{4,12}$/.test(v) : v.length < 8) return say(key === 'pin' ? 'O PIN tem de 4 a 12 algarismos' : 'A senha tem pelo menos 8 caracteres'); user(who)[key] = true; open.clear(); paint(); say('Guardado'); },
  unsecret: b => { user(b.dataset.who)[b.dataset.key] = false; paint(); say('Retirado'); },
  anywhere: b => { const u = user(b.dataset.who); u.from = u.from.length ? [] : [NODES[0]]; paint(); },
  from: b => { const u = user(b.dataset.who), n = b.dataset.key, now = u.from.length ? u.from : NODES, next = now.includes(n) ? now.filter(x => x !== n) : [...now, n]; if (!next.length) return say('Escolha pelo menos um nó, ou suspenda o utilizador'); u.from = next.length === NODES.length ? [] : next; paint(); },
};
const create = () => { const u = { id: 'u' + Date.now(), name: `Utilizador ${USERS.length + 1}`, on: true, pin: false, pass: false, from: [], own: null, seen: 'Nunca entrou' }; USERS.push(u); return u; };
const erase = (id, then) => { const u = user(id); ask(`Apagar «${esc(u.name)}»?`, 'Deixa de poder entrar neste computador. O que estiver a fazer agora termina.', 'Apagar', () => { USERS = USERS.filter(x => x !== u); then(); say('Utilizador apagado'); }); };
// Redesenha sem repetir a entrada e sem perder o foco.
const steady = () => { const f = document.activeElement, d = f?.dataset, same = d?.act && `#page [data-act="${d.act}"]${d.who ? `[data-who="${d.who}"]` : ''}${d.key ? `[data-key="${d.key}"]` : ''}`; draw(); $$('.enter').forEach(x => x.classList.remove('enter')); if (same) $(same)?.focus({ preventScroll: true }); };
document.addEventListener('change', event => { const t = event.target; if (t.matches('[data-pick]')) change(t.dataset.who, t.dataset.key, t.selectedIndex); if (t.matches('[data-name]')) { user(t.dataset.name).name = t.value.trim() || 'Sem nome'; paint(); } });

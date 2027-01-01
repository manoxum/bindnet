// O hotspot na proposta D: ligar e desligar a rede e tratar de cada cliente. Dados inventados.
draw('wifi', '<path d="M2.5 9a14 14 0 0 1 19 0M6 12.7a9 9 0 0 1 12 0M9.3 16.2a4 4 0 0 1 5.4 0"/><path d="M12 20h.01"/>');
draw('ban', '<circle cx="12" cy="12" r="9"/><path d="M5.8 5.8l12.4 12.4"/>');
const PROFILES = [['usual', 'Padrão', 'Sem limites'], ['family', 'Família', 'Até 20 Mbps'], ['guest', 'Visitas', '2 horas por dia'], ['kids', 'Crianças', 'Conteúdo filtrado, 3 horas por dia']];
const profile = c => PROFILES.find(p => p[0] === c.profile);
// state: on (ligado), cut (ligado, sem internet), off (conhecido, ausente), ban (bloqueado).
N.air = { on: true, ssid: 'Casa da Praia', pass: 'mar-azul-2027', seen: false, tab: 'on', open: '', find: '', fresh: false, clients: [
  { id: 'c1', name: 'Celular da Ana', icon: 'phone', ip: '10.0.0.12', bars: 3, rate: '4,2 Mbps', used: '640 MB hoje', profile: 'family', state: 'on' },
  { id: 'c2', name: 'Portátil da Marta', icon: 'monitor', ip: '10.0.0.15', bars: 3, rate: '11 Mbps', used: '1,8 GB hoje', profile: 'usual', state: 'on' },
  { id: 'c3', name: 'Tablet do Tiago', icon: 'phone', ip: '10.0.0.21', bars: 2, rate: '0,3 Mbps', used: '210 MB hoje', profile: 'kids', left: 'Faltam 45 minutos', state: 'on' },
  { id: 'c4', name: 'Aparelho novo', icon: 'phone', ip: '10.0.0.34', bars: 1, rate: '0', used: '12 MB hoje', profile: 'guest', left: 'Falta 1 hora e 50', state: 'cut' },
  { id: 'c5', name: 'TV da sala', icon: 'monitor', seen: 'Ontem às 22:40', profile: 'family', state: 'off' },
  { id: 'c6', name: 'Celular do Rui', icon: 'phone', seen: '28 de dezembro', profile: 'guest', left: 'Sem tempo hoje', state: 'off' },
  { id: 'c7', name: 'Sem nome', icon: 'phone', seen: '30 de dezembro', profile: 'usual', state: 'ban' },
] };
const client = b => N.air.clients.find(c => c.id === b.dataset.id);
const inside = c => c.state === 'on' || c.state === 'cut';
const KINDS = [['on', 'Ligados', inside], ['off', 'Ausentes', c => c.state === 'off'], ['ban', 'Bloqueados', c => c.state === 'ban']];
const connected = () => N.air.on ? N.air.clients.filter(inside).length : 0;
const about = c => c.state === 'ban' ? 'Não consegue entrar' : c.state === 'off' ? `Visto: ${c.seen.toLowerCase()} · ${profile(c)[1]}` : `<span class="bars ${c.bars === 1 ? 'weak' : ''}" aria-label="Sinal ${['', 'fraco', 'médio', 'forte'][c.bars]}">${[1, 2, 3].map(i => `<i class="${i <= c.bars ? 'lit' : ''}"></i>`).join('')}</span>${c.state === 'cut' ? '<span class="bad">Sem internet</span>' : c.rate} · ${profile(c)[1]}`;

const more = c => `<div class="more1 ${N.air.fresh ? '' : 'still'}">
  ${c.state === 'ban' ? '' : `<div class="line3"><span class="grow"><span class="nm">Perfil</span><span class="small dim nt">${profile(c)[2]}${c.left ? ` · ${c.left.toLowerCase()}` : ''}</span></span><select data-profile="${c.id}" aria-label="Perfil de ${c.name}">${PROFILES.map(p => `<option value="${p[0]}" ${p[0] === c.profile ? 'selected' : ''}>${p[1]}</option>`).join('')}</select></div>`}
  ${inside(c) ? `<div class="line3">${two('Internet', c.state === 'cut' ? 'Cortada. Continua ligado à rede' : 'Cortar não o tira da rede')}${sw('airCut', c.state === 'on', 'Internet', `data-id="${c.id}"`)}</div>` : ''}
  <div class="line3"><span class="small dim grow">${inside(c) ? `${c.ip} · ${c.used}` : `Visto: ${c.seen.toLowerCase()}`}</span></div>
  <div class="row wrap">${btn('airName', 'Mudar o nome', 'edit', 'sm', `data-id="${c.id}"`)}${c.left ? btn('airTime', 'Dar mais 1 hora', 'clock', 'sm', `data-id="${c.id}"`) : ''}${btn('airPanel', 'Mais no painel', 'open', 'sm quiet', `data-id="${c.id}"`)}${c.state === 'ban' ? btn('airForget', 'Esquecer', '', 'sm quiet', `data-id="${c.id}"`) : btn('airBan', 'Bloquear', 'ban', 'sm danger', `data-id="${c.id}"`)}</div></div>`;
const row = c => { const open = N.air.open === c.id;
  return `<li class="cli ${inside(c) ? '' : 'off'} ${open ? 'open1' : ''}"><div class="line2"><button class="who" data-act="airOpen" data-id="${c.id}" aria-expanded="${open}">${face(c.state === 'ban' ? 'ban' : c.icon, c.state === 'on' ? 'ok' : c.state === 'cut' ? 'warn' : c.state === 'ban' ? 'bad' : '')}${two(c.name, about(c))}</button>${inside(c) ? btn('airDrop', 'Desligar', '', 'sm', `data-id="${c.id}"`) : c.state === 'ban' ? btn('airFree', 'Desbloquear', '', 'sm', `data-id="${c.id}"`) : btn('airJoin', 'Ligar', '', 'sm', `data-id="${c.id}"`)}<span class="chev dim">${ic('right')}</span></div>${open ? more(c) : ''}</li>`; };

const air = () => `<div class="card air"><div class="top3">${face('wifi', N.air.on ? 'ok' : '')}${two(N.air.ssid, N.air.on ? `Ligado · ${plural(connected(), 'aparelho', 'aparelhos')} · 2,4 GHz` : 'Desligado')}${sw('airPower', N.air.on, 'Hotspot')}</div>
  <div class="facts"><span class="key1"><span class="small dim">Senha</span><span class="mono small">${N.air.seen ? N.air.pass : '••••••••'}</span>${btn('airSee', N.air.seen ? 'Esconder' : 'Mostrar', '', 'sm quiet')}</span>${btn('airEdit', 'Mudar a rede', 'edit', 'sm')}${btn('airJoin', 'Ligar um aparelho', 'plus', 'sm')}</div></div>`;
const people = () => { const kind = KINDS.find(k => k[0] === N.air.tab), all = N.air.clients.filter(kind[2]), some = all.filter(c => c.name.toLowerCase().includes(N.air.find.toLowerCase()));
  return `<div class="seg" role="tablist">${KINDS.map(k => `<button role="tab" data-act="airTab" data-key="${k[0]}" aria-selected="${k[0] === kind[0]}">${k[1]} (${N.air.on || k[0] !== 'on' ? N.air.clients.filter(k[2]).length : 0})</button>`).join('')}</div>
  ${N.mode !== 'wide' && all.length < 6 ? '' : `<input class="find1" type="search" placeholder="Procurar um aparelho" aria-label="Procurar um aparelho" value="${N.air.find}">`}
  ${kind[0] === 'on' && !N.air.on ? '<p class="card dim">O hotspot está desligado. Ligue-o para os aparelhos entrarem.</p>' : some.length ? `<ul class="card rows">${some.map(row).join('')}</ul>` : `<p class="card dim">${N.air.find ? 'Nenhum aparelho com esse nome' : kind[0] === 'ban' ? 'Ninguém bloqueado' : 'Nenhum aparelho aqui'}</p>`}`; };
const airPage = () => air() + people();
// O modo rápido só mostra o estado e leva aos clientes.
const airQuick = () => list([`<li><button class="who" data-act="airGo">${face('wifi', N.air.on ? 'ok' : '')}${two('Hotspot', N.air.on ? plural(connected(), 'aparelho ligado', 'aparelhos ligados') : 'Desligado')}</button>${sw('airPower', N.air.on, 'Hotspot')}${round('airGo', 'Ver os clientes', 'right', 'quiet sm')}</li>`]);

RAIL.splice(3, 0, ['hotspot', 'wifi', 'Hotspot']); WIDE.hotspot = () => `<h1>Hotspot</h1>${airPage()}`; PART.hotspot = airPage;
V.opts = () => list([['boot', 'zap', 'Abrir ao iniciar'], ['copy', 'copy', 'Copiar sozinho o que chega para colar']].map(o => li(o[1], N.opts[o[0]] ? 'ok' : '', o[2], '', sw('opt', N.opts[o[0]], o[2], `data-key="${o[0]}"`))));
const to = (c, state, said) => { c.state = state; N.air.open = ''; paint(); say(said); };
const fake = Array.from({ length: 441 }, (_, i) => { const x = i % 21, y = i / 21 | 0, corner = (x < 8 || x > 12) && y < 8 || x < 8 && y > 12, a = x > 12 ? x - 14 : x, b = y > 12 ? y - 14 : y; const edge = Math.max(Math.abs(a - 3), Math.abs(b - 3)); return corner ? edge < 2 || edge === 3 : (i * 7 + x * y * 3) % 11 < 5 ? `<rect x="${x}" y="${y}" width="1" height="1"/>` : ''; }).join('');
Object.assign(ACT, {
  airGo: () => morph(() => { N.node = ''; N.mode = N.last; N.page = 'hotspot'; fit(); }), airTab: b => { Object.assign(N.air, { tab: b.dataset.key, open: '', find: '' }); paint(); }, airSee: () => { N.air.seen = !N.air.seen; paint(); },
  airOpen: b => { N.air.open = N.air.open === b.dataset.id ? '' : b.dataset.id; N.air.fresh = true; paint(); N.air.fresh = false; }, airPanel: b => say(`Abria ${client(b).name} no painel`),
  airPower: () => { const flip = () => { N.air.on = !N.air.on; paint(); say(N.air.on ? 'Hotspot ligado' : 'Hotspot desligado'); }; N.air.on ? ask('Desligar o hotspot?', `${plural(connected(), 'aparelho fica', 'aparelhos ficam')} sem rede.`, 'Desligar', flip) : ask('Ligar o hotspot?', 'A placa Wi-Fi deste computador passa a criar a rede.', 'Ligar', flip, false); },
  airDrop: b => { const c = client(b); ask(`Desligar ${c.name}?`, 'Sai da rede agora, mas pode voltar a entrar. Para não voltar, bloqueie-o.', 'Desligar', () => { c.seen = 'Agora mesmo'; to(c, 'off', `${c.name} saiu da rede`); }); },
  airBan: b => { const c = client(b); ask(`Bloquear ${c.name}?`, 'Sai da rede e não volta a entrar até o desbloquear.', 'Bloquear', () => { c.seen = 'Agora mesmo'; to(c, 'ban', `${c.name} bloqueado`); }); },
  airFree: b => to(client(b), 'off', 'Desbloqueado. Já pode entrar'), airForget: b => { N.air.clients = N.air.clients.filter(c => c !== client(b)); paint(); say('Esquecido'); },
  airCut: b => { const c = client(b); c.state = c.state === 'cut' ? 'on' : 'cut'; paint(); say(c.state === 'cut' ? 'Internet cortada' : 'Internet reposta'); },
  airTime: b => { client(b).left = 'Mais 1 hora, dada agora'; paint(); say('Mais 1 hora'); },
  airName: b => { const c = client(b); ask('Mudar o nome', `<input id="nm" maxlength="40" aria-label="Nome" value="${c.name}">`, 'Guardar', () => { const text = $('#nm').value.replace(/[<>&"]/g, '').trim(); if (text) { c.name = text; paint(); say('Nome guardado'); } }, false); },
  airJoin: b => ask(b.dataset.id ? `Ligar ${client(b).name}` : 'Ligar um aparelho', `Aponte a câmara do aparelho a este código, ou escolha a rede <b>${N.air.ssid}</b>.<span class="qr1"><svg viewBox="0 0 21 21" shape-rendering="crispEdges" fill="#0B2B24" aria-label="Código de exemplo">${fake}</svg></span>O aparelho é que tem de entrar: daqui não se pode obrigar.`, 'Feito', () => { const c = client(b); if (c && N.air.on) Object.assign(c, { ip: '10.0.0.40', bars: 2, rate: '0,1 Mbps', used: '1 MB hoje' }), N.air.tab = 'on', to(c, 'on', `${c.name} entrou`); }, false),
  airEdit: () => ask('Mudar a rede', `Os aparelhos ligados caem e têm de voltar a entrar.<br><br><input id="nm" maxlength="32" aria-label="Nome da rede" value="${N.air.ssid}"><br><br><input id="pw" aria-label="Senha" value="${N.air.pass}">`, 'Guardar', () => { const clean = text => text.replace(/[<>&"]/g, '').trim(); if (!clean($('#nm').value) || clean($('#pw').value).length < 8) return say('A senha precisa de 8 caracteres'); N.air.ssid = clean($('#nm').value); N.air.pass = clean($('#pw').value); paint(); say('Rede guardada'); }, false),
});
document.addEventListener('change', e => { const id = e.target.dataset?.profile; if (!id) return; const c = N.air.clients.find(x => x.id === id); c.profile = e.target.value; c.left = { guest: 'Faltam 2 horas', kids: 'Faltam 3 horas' }[c.profile]; paint(); say(`${c.name}: perfil ${profile(c)[1]}`); });
document.addEventListener('input', e => { if (!e.target.matches('.find1')) return; N.air.find = e.target.value.replace(/[<>&"]/g, ''); paint(); const box = $('.find1'); box.focus(); box.setSelectionRange(99, 99); });

// O ícone junto ao relógio e o seu menu. Só aparece o que se pode fazer agora.
const icon = ({ on = true, wait = 0, live = false, mic = false }) => `<span class="icon ${on ? '' : 'rest'}"><img src="${LOGO}" alt="">${wait ? `<span class="num1">${wait}</span>` : ''}${mic || live ? `<span class="low ${mic ? 'mic' : ''}"></span>` : ''}</span>`;
const now = () => ({ on: N.on, wait: N.on ? N.asks.length + N.inbox.length : 0, live: N.on && N.nodes.some(n => n.live), mic: N.on && N.micOn });
const told = () => { const s = now(), live = N.nodes.filter(n => n.live); return !s.on ? 'Parado' : [s.wait && plural(s.wait, 'espera resposta', 'esperam resposta'), s.mic && 'microfone a captar', live.length && `a controlar ${live.map(n => n.name).join(', ')}`].filter(Boolean).join(' · ') || `${plural(N.nodes.filter(n => n.on).length, 'computador ligado', 'computadores ligados')}`; };

const line = (act, pic, text, cls = '', data = '', note = '') => `<button role="menuitem" data-act="${act}" data-in class="${cls}" ${data}><span class="ic">${pic ? ICONS[pic] : ''}</span><span>${text}${note ? `<small>${note}</small>` : ''}</span></button>`;
const tick = (act, text, on, data = '') => `<button role="menuitemcheckbox" aria-checked="${!!on}" data-act="${act}" data-keep ${data}><span class="ic">${on ? ICONS.check : ''}</span><span>${text}</span></button>`;
const sub = (key, pic, text, rows) => `<div class="entry"><button role="menuitem" aria-haspopup="menu" aria-expanded="${N.sub === key}" data-act="sub" data-keep data-key="${key}"><span class="ic">${ICONS[pic]}</span><span>${text}</span><span class="ic more">${ICONS.right}</span></button>${N.sub === key ? `<div class="sub" role="menu">${rows.join('')}</div>` : ''}</div>`;

function admin() {
  const edge = N.nodes.filter(n => n.os !== 'Android'), has = edge.filter(n => N.given[n.id].edge);
  if (N.os === 'linux') return edge.filter(n => n.os === 'Windows').map(n => line('print', 'finger', n.name, '', `data-id="${n.id}"`, 'Ver a impressão a comparar lá'));
  return [...has.map(n => line('edgeOff', 'close', `Retirar a ${n.name}`, 'bad', `data-id="${n.id}"`, `Permitido desde ${N.since[n.id + 'edge'] ?? 'hoje, 18:20'}`)),
    ...edge.filter(n => !N.given[n.id].edge && N.given[n.id].control).map(n => line('edgeOn', 'shield', `Permitir a ${n.name}…`, '', `data-id="${n.id}"`, 'Confirma-se neste Windows')), has.length > 1 ? line('none', 'lock', 'Retirar a todos…', 'bad') : '', line('access', 'sliders', 'Permissões na projeção…')];
}
function tray() {
  const on = N.nodes.filter(n => n.on), live = on.filter(n => n.live), still = N.seenMenu ? 'still' : ''; N.seenMenu = true;
  return `<div class="tray ${still}" role="menu" aria-label="Menu do Bindnet"><div class="told">${told()}</div>${line('show', 'nodes', 'Abrir o Bindnet', 'first')}${sub('mode', N.mode, 'Modo de ver', MODE.map(m => tick('pick', m[1], N.mode === m[0], `data-key="${m[0]}"`)))}${!N.on ? `<hr>${line('power', 'start', 'Iniciar')}` : `
    ${N.asks.length || N.inbox.length || live.length ? '<hr>' : ''}${N.asks.length ? line('show', 'bell' in ICONS ? 'bell' : 'shield', `Ver pedidos (${N.asks.length})`, 'wait', 'data-key="nodes"') : ''}${N.inbox.length ? line('show', 'file', `Ver ficheiros recebidos (${N.inbox.length})`, 'wait', 'data-key="files"') : ''}${live.map(n => line('stop', 'close', `Encerrar ${n.name}`, 'bad', `data-id="${n.id}"`)).join('')}<hr>
    ${sub('control', 'mouse', 'Controlar', on.filter(n => !n.live).map(n => line('control', n.icon, n.name, '', `data-id="${n.id}"`, `${n.way} · ${n.ms} ms`)))}${sub('view', 'monitor', 'Ver o ecrã', on.map(n => line('project', n.icon, n.name, '', `data-id="${n.id}"`)))}${sub('send', 'send', 'Enviar ficheiros', [...on.map(n => line('send', n.icon, n.name, '', `data-id="${n.id}"`)), line('open', 'share', 'Link para qualquer pessoa')])}<hr>
    ${tick('mic', 'Microfone', N.micOn)}${tick('mute', 'Silenciar o som enviado', N.muted)}${tick('calm', 'Não incomodar', N.calm)}<hr>
    ${sub('admin', 'shield', N.os === 'linux' ? 'Administrador noutros Windows' : 'Administrador e ecrã bloqueado', admin())}${line('unmirror', 'unlink', 'Desfazer espelho de janelas')}${sub('service', 'sliders', 'Serviço', [tick('remote', 'Controle ligado', N.remote !== false), tick('opt', 'Hotspot', N.opts.hot, 'data-key="hot"'), line('restart', 'history', 'Reiniciar…'), line('power', 'pause', 'Parar…', 'bad')])}`}
    ${line('panel', 'open', 'Painel no navegador')}<hr>${line('quit', '', 'Sair')}</div>`;
}
// Os sinais do ícone, explicados onde se está a olhar para ele.
const states = () => `<ul class="card states">${[[{}, 'Tudo bem'], [{ wait: 2 }, 'Há pedidos ou ficheiros à espera'], [{ live: true }, 'A controlar, ou a ser controlado'], [{ mic: true }, 'O microfone está a captar'], [{ on: false }, 'Parado']].map(s => `<li>${icon(s[0])}<span>${s[1]}</span></li>`).join('')}</ul>`;

const shut = () => { N.menu = false; N.sub = ''; N.seenMenu = false; };
Object.assign(ACT, {
  menu: () => { const open = N.menu; shut(); N.menu = !open; if (N.mode === 'quick') N.shown = false; paint(); }, sub: b => { N.sub = N.sub === b.dataset.key ? '' : b.dataset.key; paint(); },
  show: b => { N.shown = true; if (b.dataset.key) { N.node = ''; N.page = b.dataset.key; } paint(true); }, pick: b => { shut(); N.shown = true; morph(() => setMode(b.dataset.key)); },
  access: () => { N.shown = true; N.node = ''; N.mode = N.last; N.page = 'access'; fit(); paint(true); }, print: b => ask(`Impressão para ${me(b.dataset.id).name}`, '<span class="mono">7C41 · 09BE · D2F6</span><br>Tem de ser igual à que aparece nesse Windows quando lá permitir.', 'Percebi', () => {}, false),
  edgeOn: b => give('edge', b.dataset.id, 1), edgeOff: b => give('edge', b.dataset.id, 0), remote: () => { N.remote = N.remote === false; paint(); say(N.remote ? 'Controle remoto ligado' : 'Controle remoto parado'); },
});
// Botão direito, ou toque demorado, abre o menu; carregar fora ou escolher fecha-o.
document.addEventListener('contextmenu', e => { if (e.target.closest('[data-act=icon]')) { e.preventDefault(); if (!N.menu) ACT.menu(); } });
document.addEventListener('click', e => { if (!N.menu || e.target.closest('[data-keep], [data-act=menu], .dialog, .veil, .picker')) return; const inside = e.target.closest(".tray"); if (inside && !e.target.closest('[data-in]')) return; shut(); paint(); });

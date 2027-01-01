// Peças comuns: desenham texto HTML a partir de S. O que muda depois atualiza-se em `refresh`.
const $ = (one, from = document) => from.querySelector(one), $$ = (one, from = document) => [...from.querySelectorAll(one)];
const esc = text => String(text).replace(/[&<>"]/g, c => `&#${c.charCodeAt(0)};`);
const ic = name => `<span class="ic">${ICONS[name]}</span>`;
const btn = (act, text, icon = '', look = '', extra = '') => `<button class="btn ${look}" data-act="${act}" ${extra}>${icon && ic(icon)}${text}</button>`;
const round = (act, label, icon, look = '', extra = '') => `<button class="btn icon ${look}" data-act="${act}" aria-label="${label}" title="${label}" ${extra}>${ic(icon)}</button>`;
const sw = (act, on, label, extra = '') => `<button class="sw" role="switch" aria-checked="${!!on}" aria-label="${esc(label)}" data-act="${act}" ${extra}></button>`;
const title = (icon, text, side = '') => `<div class="title">${ic(icon)}<h2>${text}</h2>${side}</div>`;
const live = key => `<span data-live="${key}"></span>`;
const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`;

const P = {
  channels: () => `<table class="matrix"><thead><tr><th>Canal</th>${S.uses.map(u => `<th>${u[1]}</th>`).join('')}<th></th></tr></thead><tbody>${S.channels.map(c => `<tr>
    <td><div class="row"><span class="tile ${c.open ? 'ok' : ''} hide-sm">${ic(c.icon)}</span><div><div>${c.name}</div><div class="small ${c.key === 'p2p' ? 'ok' : 'dim'}">${c.open ? c.note : `<details class="why"><summary>Sem ligação agora</summary>${c.why}</details>`}</div></div></div></td>
    ${S.uses.map(u => `<td><button class="tick" data-act="allow" data-channel="${c.key}" data-use="${u[0]}" aria-pressed="${c.allow.includes(u[0])}" aria-label="${u[1]} por ${c.name}">${ic('check')}</button></td>`).join('')}
    <td class="num">${c.open ? (c.key === 'p2p' ? live('ms') : c.ms + ' ms') : '<span class="dim">—</span>'}</td></tr>`).join('')}</tbody></table>
    <p class="small dim" style="margin-top:.8rem">Usa-se sempre o canal mais rápido que os dois lados aceitem.</p>`,

  perms: (open = '') => S.perms.map(g => `<div class="group ${g.on ? '' : 'off'}" data-group="${g.key}"><div class="head">
    <button class="open" data-act="fold" aria-expanded="${open === g.key}"><span class="tile" data-tile="${g.key}">${ic(g.icon)}</span><span class="grow"><span>${g.name}</span><span class="small dim cut">${live('perm-' + g.key)}</span></span><span class="turn">${ic('right')}</span></button>
    ${g.native ? '' : sw('group', g.on, g.name, `data-key="${g.key}"`)}</div>
    <div class="fold ${open === g.key ? 'on' : ''}"><div><ul class="list">${g.items.map(i => `<li><div class="grow"><div>${i.name}</div>${i.note ? `<div class="small dim">${i.note}</div>` : ''}</div>${i.choice
      ? `<select data-choice="${i.key}" aria-label="${i.name}">${i.choice.map((c, n) => `<option ${n === i.value ? 'selected' : ''}>${c}</option>`).join('')}</select>`
      : sw(i.native ? 'admin' : 'perm', i.on, i.name, `data-key="${i.key}" ${g.on ? '' : 'disabled'}`)}</li>`).join('')}</ul></div></div></div>`).join(''),

  system: () => `<ul class="list">${S.system.map(s => `<li><span class="tile ${s.on ? 'ok' : 'warn'}">${ic(s.on ? 'check' : 'info')}</span><div class="grow"><div>${s.name}</div><div class="small dim">${s.note}</div></div>${s.on ? '<span class="small dim">Autorizado</span>' : btn('grant', 'Autorizar', '', 'sm', `data-key="${s.key}"`)}</li>`).join('')}</ul>`,

  asked: () => S.asked.length ? `<ul class="list asked">${S.asked.map(a => `<li class="wrap"><span class="tile warn">${ic(a.icon)}</span><div class="grow" style="min-width:11rem"><div>${a.name}</div><div class="small dim">${a.detail}</div></div><div class="row">${a.mine ? btn('refuse', 'Cancelar pedido', '', 'sm', `data-key="${a.key}"`) : btn('accept', 'Aceitar', '', 'sm main', `data-key="${a.key}"`) + btn('refuse', 'Recusar', '', 'sm', `data-key="${a.key}"`)}</div></li>`).join('')}</ul>` : '',

  sessions: () => P.asked() + (S.sessions.length ? `<ul class="list">${S.sessions.map(s => `<li class="wrap"><span class="tile ${s.live ? 'ok' : ''}">${ic(s.icon)}</span><div class="grow" style="min-width:11rem"><div class="row wrap" style="gap:.5rem">${s.name}${s.live ? `<span class="pill ok">a decorrer há ${live('time')}</span>` : ''}</div><div class="small dim">${s.detail}</div></div>
    <div class="row">${s.live ? btn('displays', 'Abrir', '', 'sm') : btn('project', 'Projetar', '', 'sm')}${btn('end', 'Encerrar', '', 'sm danger', `data-key="${s.key}"`)}</div></li>`).join('')}</ul>` : '<p class="dim">Nenhum acordo em vigor. Carregue em «Controlar» ou «Estender» para propor um.</p>'),

  access: () => `<ul class="list">${S.access.map(a => `<li><span class="tile warn">${ic('key')}</span><div class="grow"><div>${esc(a.name)}</div><div class="small dim">${a.detail}</div></div>${round('edit', 'Editar ' + esc(a.name), 'edit', 'quiet sm', `data-id="${a.id}"`)}${round('drop', 'Apagar ' + esc(a.name), 'trash', 'quiet sm', `data-id="${a.id}"`)}</li>`).join('') || '<li class="dim">Nenhum PIN ou senha: cada acesso pede a sua autorização.</li>'}</ul>`,

  restore: () => `<div class="row"><div class="grow"><div>Retomar sozinho depois de uma falha</div><div class="small dim">O que estava aberto volta quando o outro computador responder.</div></div>${sw('restore', S.restore, 'Retomar sozinho')}</div>`,

  sites: (limit = 99, fav = false) => {
    const found = S.sites.filter(s => (!fav && !S.onlyFav || s.fav) && (limit < 99 || s.host.includes(S.query.toLowerCase())));
    return found.slice(0, limit).map(s => `<div class="site"><button data-act="open" data-host="${s.host}" title="Abrir ${s.host}"><span class="tile blue">${ic('globe')}</span><span class="grow"><span class="cut">${s.name}</span><span class="small dim cut">${s.host}</span></span></button><button class="fav" data-act="fav" data-host="${s.host}" aria-pressed="${s.fav}" aria-label="Favorito: ${s.host}">${ic('star')}</button></div>`).join('') || '<p class="dim">Nenhum serviço encontrado.</p>';
  },
  finder: () => `<div class="row wrap" style="margin-bottom:.9rem"><label class="field grow" style="min-width:13rem">${ic('search')}<input data-search placeholder="Procurar em ${S.sites.length} serviços" aria-label="Procurar serviços"></label>${btn('only', 'Favoritos', 'star', 'sm', `aria-pressed="${S.onlyFav}"`)}</div>`,
  local: () => `<div class="row"><div class="grow"><div>Abrir também como *.local.com</div><div class="small dim">${live('local')}</div></div>${btn('pick', 'Escolher', '', 'sm quiet')}${sw('local', S.local, 'Nomes *.local.com')}</div>`,
  offer: () => S.offered.length ? `<ul class="list">${S.offered.map(o => `<li><span class="tile ok">${ic('share')}</span><span class="grow">${o}</span>${round('unoffer', 'Deixar de oferecer ' + o, 'close', 'quiet sm', `data-name="${o}"`)}</li>`).join('')}</ul>` : `<p class="dim">Ainda não partilha nenhum serviço com ${S.name}.</p>`,

  facts: () => `<dl class="facts"><dt>Emparelhado desde</dt><dd>${S.since}</dd><dt>Código de verificação</dt><dd><span class="mono">${S.code}</span> <span class="small dim">igual no outro painel</span></dd><dt>Último contacto</dt><dd>há ${live('seen')} s</dd><dt>Identidade</dt><dd class="mono">${S.id}</dd><dt>Domínios</dt><dd>${S.domains.join('<br>')}</dd><dt>Endereços</dt><dd class="mono">192.0.2.170:8531<br>https://gateway.exemplo.com</dd></dl>
    <div class="row wrap" style="margin-top:1.1rem">${btn('boost', 'Reforçar canal', 'pulse', 'sm')}${btn('routes', 'Rotas', 'route', 'sm')}${btn('cert', 'Certificado', 'cert', 'sm')}${btn('copy', 'Copiar tudo', 'copy', 'sm quiet')}</div>`,
  ssh: () => `<div class="row"><span class="tile">${ic('terminal')}</span><div class="grow"><div>Terminal SSH</div><div class="small dim">${live('ssh')}</div></div>${btn('who', 'Quem entra', '', 'sm quiet')}${sw('ssh', S.ssh, 'Terminal SSH')}</div>`,
};

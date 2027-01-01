// As páginas públicas de uma pasta e de um ficheiro: dados inventados, estados e peças.
// Quem a abre não tem conta: só vê e descarrega. Nunca aparecem nomes de computadores nem caminhos.
const SHARE = 'Catálogo da primavera';
FS.share = tree(`Fotografias/|2
Fotografias/Bastidores/|5
Textos/|1
Vídeo/|5
Apresentação.pdf|9100|1
Tabela de preços.xlsx|120|0
Leia-me primeiro.txt|3|0
Tudo para impressão.zip|148000|1
Fotografias/Montra principal.jpg|5200|2
Fotografias/Mesa de jantar.jpg|4800|2
Fotografias/Cadeiras ao sol.jpg|4700|2
Fotografias/Jarra azul.jpg|3900|2
Fotografias/Flores do campo.jpg|4100|3
Fotografias/Loja por dentro.jpg|5600|3
Fotografias/Cesto de vime.jpg|3300|3
Fotografias/Toalha às riscas.jpg|3600|4
Fotografias/Bastidores/Montagem da montra.jpg|4400|5
Fotografias/Bastidores/Equipa.jpg|4900|5
Textos/Descrição dos produtos.docx|88|1
Textos/Legendas das fotografias.txt|4|1
Vídeo/Apresentação da coleção.mp4|212000|5
Vídeo/Música.mp3|7400|5`);
// Três ecrãs na mesma proposta. Cada um guarda o que lá se estava a fazer.
const SCREENS = {
  app: { name: 'Explorador', icon: 'two', places: [...PLACES], states: { normal: 'Normal', off: 'Sem ligação', ro: 'Só ver', empty: 'Pasta vazia' } },
  folder: { name: 'Link de pasta', icon: 'dir', states: { normal: 'Normal', empty: 'Pasta vazia', off: 'Dono desligado', lock: 'Com senha', gone: 'Link apagado' } },
  file: { name: 'Link de ficheiro', icon: 'doc', states: { image: 'Imagem', video: 'Vídeo', audio: 'Som', pdf: 'PDF', text: 'Texto', app: 'Programa', off: 'Dono desligado', lock: 'Com senha', gone: 'Link apagado' } } };
const shares = [{ id: 'share', name: 'Partilha', icon: 'dir', note: '', write: false, on: true }];
Object.assign(SCREENS.folder, { places: shares, zones: [zone('share', '', innerWidth < 760 ? 'list' : 'cols')] }); Object.assign(SCREENS.file, { places: shares, zones: [zone('share')] });
function screen(name) {
  const was = SCREENS[S.screen ?? 'app'], to = SCREENS[name]; Object.assign(was, { zones: S.zones, now: S.now, jobs: S.jobs, kept: S.state, stars: S.stars });
  PLACES.splice(0, PLACES.length, ...to.places); for (const k of Object.keys(STATES)) delete STATES[k]; Object.assign(STATES, to.states);
  Object.assign(S, { screen: name, link: name !== 'app', zones: to.zones ?? S.zones, now: to.now ?? 0, jobs: to.jobs ?? [], stars: to.stars ?? [], state: to.kept ?? Object.keys(to.states)[0], look: null }); look(); paint(true);
  $$('[data-act=screen]').forEach(b => b.setAttribute('aria-pressed', b.dataset.name === name));
}
const all = () => S.state === 'empty' ? [] : FS.share.filter(f => !f.d), sum = files => files.reduce((a, f) => a + f.s, 0);
const count = () => `${plural(all().length, 'ficheiro', 'ficheiros')}${all().length ? ` · ${size(sum(all()))}` : ''}`;
const whole = (text = 'Descarregar tudo', look = 'main') => all().length ? btn('zip', text, 'save', look, S.state === 'off' ? 'disabled' : '') : '';
const fresh = () => S.state === 'off' ? '' : '<span class="pill ok">Disponível</span>', by = '<p class="by small dim">Partilhado com Bindnet · só para ver e descarregar</p>';
/** Um ou vários: um ficheiro vem tal como é; vários, ou uma pasta, vêm num .zip. */
function bring(files) {
  if (S.state === 'off') return say('O dono está sem ligação', 'info'); if (!files.length) return; const one = files.length === 1 && files[0];
  say(one ? `A descarregar «${base(one.p)}${one.d ? '.zip' : ''}»` : `A descarregar ${files.length} num .zip`, 'save'); for (const z of S.zones) z.sel.clear(); paint();
}
const inApp = { ...ACT }; // o que os mesmos botões fazem no explorador
Object.assign(ACT, { screen: b => screen(b.dataset.name), zip: () => bring([{ p: SHARE, d: true }]), fetch: (b, z) => linked() ? bring([S.screen === 'file' ? SAMPLE() : cell(b)]) : inApp.fetch(b, z), fetchall: (b, z) => chosen(z).length ? bring(chosen(z)) : ACT.zip(),
  retry: (b, z) => { if (!linked()) return inApp.retry(b, z); if (S.state === 'off') { S.state = Object.keys(STATES)[0]; paint(true); say('Ligado outra vez'); } else say('Está atualizada'); },
  unlock: () => { const box = $('[data-pass]'); if (!box.value) return box.focus(); if (box.value === 'errada') { $('.wrong').hidden = false; return box.select(); } S.state = Object.keys(STATES)[0]; paint(true); },
  slides: () => { const f = shown(Z()).find(x => kind(x) === 'image'); if (!f) return; S.look = key(f.id, f.p); look(); slide(); },
  share: b => { const dir = find(b.dataset.id, b.dataset.p)?.d;
    dialog(`Criar link de «${esc(base(b.dataset.p))}»`, `<p class="dim">Quem tiver o link vê e descarrega. Não muda nada aqui.</p><label class="row"><span class="grow">Abrir também fora desta rede<span class="small dim cut">Sem isto, só abre em quem está na rede do Bindnet</span></span><input type="checkbox" class="check"></label><label class="row"><span class="grow">Pedir senha</span><input type="checkbox" class="check"></label><label class="row"><span class="grow">Vale durante</span><select><option>Até eu o apagar</option><option>1 dia</option><option>7 dias</option></select></label>`, [['yes', 'Copiar link', 'main'], ['see', 'Ver como fica', '']], v => v === 'see' ? screen(dir ? 'folder' : 'file') : say('Link copiado', 'link2')); } });
let show1 = 0; const slide = () => { clearInterval(show1); show1 = setInterval(() => { if (!S.look || $('.look').hidden) return clearInterval(show1); let n = 0; do near(1); while (kind({ p: split(S.look)[1] }) !== 'image' && ++n < 40); }, 2600); };
addEventListener('keydown', e => { if (e.target.matches?.('[data-pass]') && e.key === 'Enter') ACT.unlock(); });

const centre = (icon, title, text, extra = '') => `<div class="centre enter">${mark(!['off', 'gone'].includes(S.state), 'mid')}<h1>${title}</h1><p class="dim">${text}</p>${extra}${by}</div>`;
/** Os estados em que não há pasta para mostrar: iguais para pasta e ficheiro, e sem dizer o nome da partilha a quem não pode entrar. */
function instead() {
  if (S.state === 'gone') return centre('unlink', 'Este link já não funciona', 'Foi apagado ou deixou de ser público.<br>Peça um novo a quem lho enviou.');
  if (S.state === 'lock') return centre('lock', 'Esta partilha tem senha', 'Quem lhe enviou o link também lhe deu a senha.', `<div class="pass"><label class="field">${ic('lock')}<input type="password" data-pass autocomplete="off" aria-label="Senha" placeholder="Senha"></label>${btn('unlock', 'Abrir', '', 'main')}</div><p class="wrong small" role="alert" hidden>A senha não está certa.</p>`);
  return '';
}
const away = () => S.state === 'off' ? `<div class="away" role="status">${ic('unlink')}<span class="grow"><b>O dono ${S.screen === 'file' ? 'do ficheiro' : 'da pasta'} está sem ligação</b><span class="small dim cut">Volta a abrir sozinha quando ele voltar.</span></span>${btn('retry', 'Tentar', '', 'sm')}</div>` : '';

// A página de um só ficheiro: vê-se logo, e há um botão grande.
const SAMPLES = { video: 'Vídeo/Apresentação da coleção.mp4', audio: 'Vídeo/Música.mp3', pdf: 'Apresentação.pdf', text: 'Leia-me primeiro.txt' };
const SAMPLE = () => S.state === 'app' ? { p: 'Instalar catálogo.exe', s: 64 * MB, t: 1, id: 'share' } : { ...find('share', SAMPLES[S.state] ?? 'Fotografias/Montra principal.jpg'), id: 'share' };
function filePage() {
  const no = instead(); if (no) return no; const f = SAMPLE(), out = S.state === 'off', risky = S.state === 'app';
  return `<div class="single enter"><header class="hero2">${mark(!out, 'big2')}<h1 class="wrapname">${esc(base(f.p))}</h1><p class="dim">${KIND[kind(f)][0]} · ${size(f.s)}</p></header>${away()}${out ? '' : risky ? `<div class="away">${ic('shield')}<span class="grow"><b>É um programa</b><span class="small dim cut">Abra-o só se conhece e confia em quem lhe enviou este link.</span></span></div>` : preview(f)}
    <div class="row wrap middle">${btn('fetch', 'Descarregar', 'save', 'main tall', `${data(f)} ${out ? 'disabled' : ''}`)}${out || risky ? '' : btn('newtab', 'Noutro separador', 'open', 'tall', data(f))}</div>${by}</div>`;
}
/** A página de uma pasta: o mesmo explorador, só para ver e descarregar. */
function folderPage() {
  const z = Z(), no = instead(); if (no) return no; const pics = shown(z).some(f => kind(f) === 'image');
  return `<header class="row title1">${mark(S.state !== 'off', 'big2')}<div class="grow"><h1>${SHARE}</h1><p class="dim cut">${count()} · só para ver e descarregar</p></div>${fresh()}${whole(innerWidth < 760 ? 'Tudo' : 'Descarregar tudo', 'main tall')}</header>${away()}
    ${section(0, `<div class="tools">${nav(z)}${crumbs(z)}<div class="seek">${finder(z)}</div>${pics ? round('slides', 'Apresentar as imagens', 'play', 'quiet sm') : ''}${round('filtering', 'Filtrar', 'filter', 'quiet sm', `aria-pressed="${!!z.filtering}"`)}${views(z)}</div>${filters(z)}<div class="fill">${S.state === 'off' ? `<div class="void">${ic('unlink')}<b>À espera do dono da pasta</b><p class="dim">Os ficheiros estão no computador dele.</p></div>` : body(z)}</div>${bar(z)}`)}`;
}

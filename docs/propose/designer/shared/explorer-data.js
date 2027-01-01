// Dados inventados e estado do explorador. Nada aqui vem de um computador verdadeiro.
const draw = (key, body) => { ICONS[key] = ICONS.file.replace(/>[\s\S]*<\/svg>/, `>${body}</svg>`); };
draw('start', '<path d="M12 3v9M6.5 7a8 8 0 1 0 11 0"/>'); draw('save', '<path d="M12 3v12M7 10l5 5 5-5M4 17v3h16v-3"/>'); draw('upload', '<path d="M12 16V4M7 9l5-5 5 5M4 17v3h16v-3"/>');
draw('refresh', '<path d="M3 12a9 9 0 0 1 15.5-6.2L21 8M21 3v5h-5M21 12a9 9 0 0 1-15.5 6.2L3 16M3 21v-5h5"/>'); draw('rows', '<path d="M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01"/>');
draw('tree', '<path d="M4 4v14h6M4 9h6M13 7h8v4h-8zM13 16h8v4h-8z"/>'); draw('image', '<rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-4-4L6 21"/>');
draw('video', '<rect x="3" y="5" width="18" height="14" rx="2"/><path d="m10 9 5 3-5 3z"/>'); draw('audio', '<path d="M9 18V5l12-2v13"/><circle cx="6" cy="18" r="3"/><circle cx="18" cy="16" r="3"/>');
draw('app', '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18M8 14h8"/>'); draw('newfolder', '<path d="M3 19V5h6l2 2h10v12zM12 10v6M9 13h6"/>');

const KINDS = { image: 'jpg jpeg png gif webp', video: 'mp4 webm mov', audio: 'mp3 wav ogg flac m4a', pdf: 'pdf', text: 'txt md csv json sh log', app: 'exe msi apk bat' };
const ext = p => (p.split('/').pop().match(/\.([^.]+)$/) ?? [, ''])[1].toLowerCase();
const kind = p => Object.keys(KINDS).find(k => KINDS[k].split(' ').includes(ext(p))) ?? 'other';
const LOOK = { image: 'blue', video: 'warn', audio: 'ok', pdf: 'bad', text: '', app: '', other: '' };
const ICON = { image: 'image', video: 'video', audio: 'audio', pdf: 'file', text: 'file', app: 'app', other: 'file' };
const MB = 1048576, size = n => n >= 1024 * MB ? `${(n / 1024 / MB).toFixed(1).replace('.', ',')} GB` : n >= MB ? `${(n / MB).toFixed(1).replace('.', ',')} MB` : `${Math.max(1, Math.round(n / 1024))} KB`;
// Fotografias de faz de conta: desenhos simples, sempre os mesmos para o mesmo nome.
const photo = p => { const h = [...p].reduce((a, c) => (a * 31 + c.charCodeAt(0)) % 360, 7);
  return 'data:image/svg+xml,' + encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 300" preserveAspectRatio="xMidYMid slice"><rect width="400" height="300" fill="hsl(${h},55%,72%)"/><circle cx="${90 + h % 220}" cy="80" r="34" fill="hsl(${(h + 40) % 360},90%,86%)"/><path d="M0 230 110 120l90 90 60-55 140 120v25H0z" fill="hsl(${(h + 150) % 360},35%,36%)"/><path d="M0 270q120-60 220-10t180-15v55H0z" fill="hsl(${(h + 170) % 360},40%,26%)"/></svg>`); };

const ENTRIES = [['Colheita/', 0], ['Receitas/', 0], ['Faturas/', 0], ['Colheita/Vindima/', 0],
  ['Horta em maio.jpg', 3.4 * MB, 'ontem'], ['Canteiro novo.jpg', 2.1 * MB, 'há 2 dias'], ['Passeio ao moinho.mp4', 184 * MB, 'há 5 dias'], ['Cantiga da avó.mp3', 4.8 * MB, 'em março'],
  ['Calendário de sementeiras.pdf', 820 * 1024, 'em março'], ['Lista de compras.txt', 2048, 'hoje'], ['Instalar impressora.exe', 31 * MB, 'em janeiro'], ['Contas do mercado.xlsx', 96 * 1024, 'há 3 dias'],
  ['Colheita/Tomates.jpg', 1.9 * MB, 'hoje'], ['Colheita/Abóboras no telheiro.jpg', 2.7 * MB, 'há 2 dias'], ['Colheita/Pesos.csv', 12 * 1024, 'há 2 dias'], ['Colheita/Vindima/Uvas.jpg', 3.1 * MB, 'em setembro'], ['Colheita/Vindima/Lagar.mp4', 96 * MB, 'em setembro'],
  ['Receitas/Doce de abóbora.pdf', 210 * 1024, 'em outubro'], ['Receitas/Sopa de urtigas.txt', 3100, 'em abril'], ['Faturas/Adubo.pdf', 140 * 1024, 'em fevereiro']];
const fresh = () => ENTRIES.map(([p, s, when]) => p.endsWith('/') ? { p: p.slice(0, -1), d: true } : { p, s, when });

const OWNER = 'Computador do Atelier', SHARE = 'Fotos da horta';
const S = { v: 'node', st: 'normal', path: '', q: '', sort: 'name', view: 'list', sel: new Set(), open: '', menu: '', all: fresh(), opened: {}, ups: [], side: 'there',
  saved: [{ p: 'Colheita/Tomates.jpg', s: 1.9 * MB }, { p: 'Calendário de sementeiras.pdf', s: 820 * 1024 }] };
const STATES = { node: ['normal', 'ro', 'empty', 'off'], link: ['normal', 'empty', 'off', 'one', 'gone'] };
const STATE = { normal: 'Normal', ro: 'Só leitura', empty: 'Vazia', off: 'Sem ligação', one: 'Um ficheiro', gone: 'Link apagado' };
const link = () => S.v === 'link', online = () => S.st !== 'off' && S.st !== 'gone', write = () => !link() && S.st !== 'ro' && online();
const entries = () => S.st === 'empty' ? S.all.filter(f => f.added) : S.all;
const base = p => p.split('/').pop(), parent = p => p.split('/').slice(0, -1).join('/'), find = p => S.all.find(f => f.p === p);
const files = (under = '') => entries().filter(f => !f.d && (!under || f.p.startsWith(under + '/')));
const total = list => list.reduce((a, f) => a + (f.s ?? 0), 0);
const saved = p => !link() && S.saved.some(f => f.p === p);
const cmp = (a, b) => (!!b.d - !!a.d) || (S.sort === 'size' ? (b.s ?? 0) - (a.s ?? 0) : S.sort === 'type' ? ext(a.p).localeCompare(ext(b.p)) : 0) || base(a.p).localeCompare(base(b.p), 'pt', { numeric: true });
// Com pesquisa procura-se em toda a partilha; sem ela, só na pasta aberta.
const shown = () => entries().filter(f => S.q ? base(f.p).toLocaleLowerCase('pt').includes(S.q.toLocaleLowerCase('pt')) : parent(f.p) === S.path).sort(cmp);

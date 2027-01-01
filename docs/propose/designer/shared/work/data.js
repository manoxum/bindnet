// Explorador de trabalho: dados inventados e o que se sabe de cada ficheiro. Nada vem de um computador verdadeiro.
const draw = (key, body) => { ICONS[key] = ICONS.file.replace(/>[\s\S]*<\/svg>/, `>${body}</svg>`); };
draw('save', '<path d="M12 3v12M7 10l5 5 5-5M4 17v3h16v-3"/>'); draw('upload', '<path d="M12 16V4M7 9l5-5 5 5M4 17v3h16v-3"/>'); draw('rows', '<path d="M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01"/>');
draw('cols', '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M9 4v16M15 4v16"/>'); draw('tiles', '<rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/>');
draw('image', '<rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-4-4L6 21"/>'); draw('video', '<rect x="3" y="5" width="18" height="14" rx="2"/><path d="m10 9 5 3-5 3z"/>'); draw('audio', '<path d="M9 18V5l12-2v13"/><circle cx="6" cy="18" r="3"/><circle cx="18" cy="16" r="3"/>');
draw('doc', '<path d="M14 3H6v18h12V7zM14 3v4h4M9 12h6M9 16h6"/>'); draw('app', '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18M8 14h8"/>'); draw('newfolder', '<path d="M3 19V5h6l2 2h10v12zM12 10v6M9 13h6"/>'); draw('dir', '<path d="M3 19V5h6l2 2h10v12z"/>');
draw('up', '<path d="M12 19V5M5 12l7-7 7 7"/>'); draw('fwd', '<path d="M5 12h14M12 5l7 7-7 7"/>'); draw('pen', '<rect x="7" y="9" width="10" height="12" rx="2"/><path d="M9 9V3h6v6M11 6h.01M13 6h.01"/>'); draw('pc', '<rect x="3" y="4" width="18" height="12" rx="2"/><path d="M8 20h8M12 16v4"/>');
draw('tel', '<rect x="7" y="2" width="10" height="20" rx="2"/><path d="M11 18h2"/>'); draw('two', '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M12 4v16"/>'); draw('pause', '<path d="M8 5v14M16 5v14"/>'); draw('play', '<path d="m7 4 12 8-12 8z"/>'); draw('dots', '<path d="M12 5h.01M12 12h.01M12 19h.01"/>');
draw('filter', '<path d="M4 5h16l-6 8v6l-4-2v-4z"/>'); draw('link2', '<path d="M10 14a5 5 0 0 0 7 0l3-3a5 5 0 0 0-7-7l-1 1M14 10a5 5 0 0 0-7 0l-3 3a5 5 0 0 0 7 7l1-1"/>'); draw('swap', '<path d="M7 7h13M16 3l4 4-4 4M17 17H4M8 13l-4 4 4 4"/>'); draw('clock2', '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>'); draw('starf', '<path d="m12 3 2.7 5.8 6.3.7-4.7 4.3 1.3 6.2L12 16.9 6.4 20l1.3-6.2L3 9.5l6.3-.7z"/>');

const KINDS = { image: 'jpg png gif webp', video: 'mp4 webm mov', audio: 'mp3 wav ogg flac', pdf: 'pdf', text: 'txt md csv json log', office: 'xlsx docx odt', zip: 'zip 7z tar', app: 'exe msi apk' };
const KIND = { dir: ['Pasta', 'dir', 'blue'], image: ['Imagem', 'image', 'blue'], video: ['Vídeo', 'video', 'warn'], audio: ['Som', 'audio', 'ok'], pdf: ['PDF', 'doc', 'bad'], text: ['Texto', 'doc', ''], office: ['Documento', 'doc', 'ok'], zip: ['Arquivo', 'app', 'warn'], app: ['Programa', 'app', 'bad'], other: ['Ficheiro', 'doc', ''] };
const base = p => p.split('/').pop(), up = p => p.split('/').slice(0, -1).join('/'), join = (a, b) => a ? `${a}/${b}` : b;
const ext = p => (base(p).match(/\.([^.]+)$/) ?? [, ''])[1].toLowerCase();
const kind = f => f.d ? 'dir' : Object.keys(KINDS).find(k => KINDS[k].split(' ').includes(ext(f.p))) ?? 'other';
const KB = 1024, MB = KB * 1024, GB = MB * 1024, num = (n, d = 1) => n.toFixed(d).replace('.', ',').replace(/,0$/, '');
const size = n => n >= GB ? `${num(n / GB)} GB` : n >= MB ? `${num(n / MB)} MB` : `${Math.max(1, Math.round(n / KB))} KB`;
const when = t => t < 1 ? 'hoje' : t < 2 ? 'ontem' : t < 30 ? `há ${Math.floor(t)} dias` : t < 60 ? 'há 1 mês' : t < 365 ? `há ${Math.floor(t / 30)} meses` : 'há mais de 1 ano';
const photo = p => { const h = [...base(p)].reduce((a, c) => (a * 31 + c.charCodeAt(0)) % 360, 7);
  return 'data:image/svg+xml,' + encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 300" preserveAspectRatio="xMidYMid slice"><rect width="400" height="300" fill="hsl(${h},55%,72%)"/><circle cx="${90 + h % 220}" cy="80" r="34" fill="hsl(${(h + 40) % 360},90%,86%)"/><path d="M0 230 110 120l90 90 60-55 140 120v25H0z" fill="hsl(${(h + 150) % 360},35%,36%)"/><path d="M0 270q120-60 220-10t180-15v55H0z" fill="hsl(${(h + 170) % 360},40%,26%)"/></svg>`); };

const PLACES = [
  { id: 'here', name: 'Neste computador', icon: 'pc', note: '212 GB livres', write: true, on: true },
  { id: 'atelier', name: 'Computador do Atelier', icon: 'pc', note: 'USB · <1 ms', write: true, on: true },
  { id: 'oficina', name: 'Portátil da Oficina', icon: 'pc', note: 'Wi-Fi · 4 ms', write: false, on: true },
  { id: 'phone', name: 'Telefone da Rita', icon: 'tel', note: 'Sem ligação', write: true, on: false },
  { id: 'pen', name: 'PEN AZUL', icon: 'pen', note: '11 GB livres', write: true, on: true, eject: true }];
const tree = lines => lines.trim().split('\n').map(l => { const [p, s, t] = l.trim().split('|'); return p.endsWith('/') ? { p: p.slice(0, -1), d: true, t: +s || 3 } : { p, s: +s * KB, t: +t }; });
const FS = {
  here: tree(`Documentos/|1
Fotografias/|4
Transferências/|0
Trabalho/|0
Trabalho/Loja nova/|0
Lista de compras.txt|2|0
Trabalho/Orçamento.xlsx|96|3
Trabalho/Proposta final para a direção, versão revista em dezembro.pdf|840|1
Trabalho/Loja nova/Planta.pdf|2400|0
Trabalho/Loja nova/Montra.jpg|3100|2
Documentos/Contrato.pdf|410|40
Documentos/Notas da reunião.md|6|1
Fotografias/Praia.jpg|4200|90
Fotografias/Serra ao fim da tarde.jpg|3900|92
Transferências/Manual da impressora.pdf|5200|0
Transferências/Fontes.zip|18400|6`),
  atelier: tree(`Catálogo/|0
Catálogo/Primavera/|2
Filmagens/|5
Modelos/|20
Montra.jpg|3600|0
Logótipo.png|180|12
Tabela de preços.xlsx|120|0
Vídeo de apresentação.mp4|412000|3
Música de fundo.mp3|7400|30
Leia-me.txt|3|60
Instalar plotter.exe|64000|200
Catálogo/Capa.jpg|5200|1
Catálogo/Página 1.jpg|4800|1
Catálogo/Página 2.jpg|4700|1
Catálogo/Página 3.jpg|4900|0
Catálogo/Textos.docx|88|0
Catálogo/Primavera/Flores.jpg|3800|2
Catálogo/Primavera/Mesa.jpg|4100|2
Filmagens/Entrevista.mp4|1840000|5
Filmagens/Bastidores.mp4|920000|5
Modelos/Cadeira.zip|22000|20`),
  oficina: tree(`Recibos/|8
Recibos/Novembro.pdf|210|30
Recibos/Dezembro.pdf|230|1
Inventário.csv|44|0
Bancada.jpg|2900|14`),
  phone: [], pen: tree(`Apresentação.pdf|9100|2
Cópia antiga/|120
Cópia antiga/Logótipo.png|176|400`) };
const place = id => PLACES.find(x => x.id === id), list = id => FS[id], find = (id, p) => FS[id].find(f => f.p === p);
const inside = (id, p) => FS[id].filter(f => f.p === p || f.p.startsWith(p + '/')), weight = (id, f) => f.d ? inside(id, f.p).reduce((a, x) => a + (x.s ?? 0), 0) : f.s;

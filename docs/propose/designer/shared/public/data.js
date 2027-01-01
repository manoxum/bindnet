// O que está na partilha inventada, e o que se sabe de cada ficheiro. Nunca há nomes de nós nem caminhos do dono.
draw('start', '<path d="M12 3v9M6.3 6.8a8 8 0 1 0 11.4 0"/>'); draw('unlink', '<path d="m3 3 18 18M9 5l1-1a5 5 0 0 1 7 7l-1.5 1.5M15 19l-1 1a5 5 0 0 1-7-7l1.5-1.5"/>');
const SHARE = 'Catálogo da primavera';
const ALL = tree(`Apresentação.pdf|9100|1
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
const APP = { p: 'Instalar catálogo.exe', s: 64 * MB, t: 1 };
const GROUPS = [['image', 'Imagens', 'image', ['image']], ['video', 'Vídeos', 'video', ['video']], ['audio', 'Sons', 'audio', ['audio']], ['doc', 'Documentos', 'doc', ['pdf', 'office', 'text']], ['rest', 'Outros', 'app', ['zip', 'app', 'other']]];
const group = f => f.d ? 'dir' : GROUPS.find(g => g[3].includes(kind(f)))[0];
const SCREENS = { folder: { name: 'Link de pasta', states: { normal: 'Normal', empty: 'Pasta vazia', off: 'Dono desligado', lock: 'Com senha', gone: 'Link apagado' } },
  file: { name: 'Link de ficheiro', states: { image: 'Imagem', video: 'Vídeo', audio: 'Som', pdf: 'PDF', text: 'Texto', zip: 'Sem imagem', app: 'Programa', off: 'Dono desligado', lock: 'Com senha', gone: 'Link apagado' } } };
const SAMPLE = { video: 'Vídeo/Apresentação da coleção.mp4', audio: 'Vídeo/Música.mp3', pdf: 'Apresentação.pdf', text: 'Leia-me primeiro.txt', zip: 'Tudo para impressão.zip' };
const V = { screen: 'folder', state: 'normal', path: '', q: '', type: '', sort: 'name', view: 'list', tab: 'kind', sel: new Set(), from: '', look: '', slides: false, playing: false };
const named = p => p === APP.p ? APP : ALL.find(f => f.p === p), alone = () => V.state === 'app' ? APP : named(SAMPLE[V.state] ?? 'Fotografias/Montra principal.jpg');
const files = () => ['empty', 'off', 'lock', 'gone'].includes(V.state) ? [] : ALL, out = () => V.state === 'off', total = list => list.reduce((a, f) => a + f.s, 0);
const folders = (path = '') => [...new Set(files().filter(f => !path || f.p.startsWith(path + '/')).map(f => f.p.slice(path ? path.length + 1 : 0)).filter(p => p.includes('/')).map(p => join(path, p.split('/')[0])))].map(p => ({ p, d: true, t: Math.min(...within(p).map(f => f.t)), s: total(within(p)) }));
const within = p => files().filter(f => f.p.startsWith(p + '/'));
const ORDER = { name: (a, b) => base(a.p).localeCompare(base(b.p), 'pt', { numeric: true }), size: (a, b) => b.s - a.s, when: (a, b) => a.t - b.t };
/** O que se vê agora. Procurar ou escolher um tipo olha também para dentro das pastas. */
function shown() {
  const q = V.q.trim().toLocaleLowerCase('pt'), deep = q || V.type;
  const some = deep ? files().filter(f => (!V.path || f.p.startsWith(V.path + '/')) && (!V.type || group(f) === V.type) && base(f.p).toLocaleLowerCase('pt').includes(q)) : [...folders(V.path), ...files().filter(f => up(f.p) === V.path)];
  return some.sort((a, b) => !!b.d - !!a.d || ORDER[V.sort](a, b));
}
const count = list => `${plural(list.length, 'ficheiro', 'ficheiros')}${list.length ? ' · ' + size(total(list)) : ''}`;
const picked = () => { const all = new Map; for (const p of V.sel) for (const f of named(p) ? [named(p)] : within(p)) all.set(f.p, f); return [...all.values()]; };

// O painel nativo com dados inventados. `os` troca entre a janela do Windows e a do Linux.
const MODES = ['Não', 'Só na rede local', 'Também pela internet'];
const N = {
  os: 'windows', page: 'nodes', node: '', side: 'use', open: '', on: true, since: {}, menu: false,
  nodes: [
    { id: 'office', name: 'Escritório', os: 'Windows', icon: 'monitor', on: true, ms: 2, way: 'Rede local', live: '', dir: 'Nos dois sentidos', code: '4821 9037' },
    { id: 'laptop', name: 'Portátil da Marta', os: 'Linux', icon: 'monitor', on: true, ms: 11, way: 'Internet direta', live: 'A controlar', dir: 'Nos dois sentidos', code: '1160 5528' },
    { id: 'phone', name: 'Celular da Ana', os: 'Android', icon: 'phone', on: true, ms: 4, way: 'USB', live: '', dir: 'Só daqui para lá', code: '7305 1184' },
    { id: 'store', name: 'Servidor da loja', os: 'Linux', icon: 'server', on: false, ms: 0, way: '', seen: 'Visto ontem às 18:20', live: '', dir: 'Nos dois sentidos', code: '2094 6613' },
  ],
  asks: [{ id: 'a1', node: 'office', icon: 'mic', text: 'pede para ouvir o seu microfone' }],
  // O que cada um faz aqui. `front`: só se confirma à frente deste computador.
  rules: [
    { key: 'control', icon: 'mouse', name: 'Rato e teclado', note: 'Controlar este computador' },
    { key: 'view', icon: 'monitor', name: 'Ver o ecrã e ouvir o som' },
    { key: 'files', icon: 'file', name: 'Enviar-me ficheiros', note: 'Cada um espera que o aceite' },
    { key: 'folders', icon: 'folder', name: 'Pastas e pens partilhadas' },
    { key: 'mic', icon: 'mic', name: 'Ouvir o meu microfone', note: 'Há sempre um sinal enquanto capta' },
    { key: 'edge', icon: 'lock', name: 'Administrador e ecrã bloqueado, pela borda', front: true, on: 'windows', needs: 'control', note: 'Só com o rato a passar pela borda. Não vale na projeção' },
    { key: 'uac', icon: 'shield', name: 'Responder a pedidos de administrador, na projeção', modes: true, front: true, on: 'windows', needs: 'control', note: 'A pergunta «Deseja permitir…?» aparece na imagem' },
    { key: 'admin', icon: 'key', name: 'Usar janelas de administrador, na projeção', modes: true, front: true, on: 'windows', needs: 'uac', risk: true, note: 'Quem o tiver pode fazer tudo neste computador' },
  ],
  given: {
    office: { control: 1, view: 1, files: 1, folders: 1, mic: 0, edge: 1, uac: 0, admin: 0 }, laptop: { control: 1, view: 1, files: 1, folders: 0, mic: 0, uac: 0, admin: 0 },
    phone: { control: 0, view: 0, files: 1, folders: 0, mic: 0, uac: 0, admin: 0 }, store: { control: 0, view: 0, files: 1, folders: 1, mic: 0, uac: 0, admin: 0 },
  },
  there: {
    office: [['mouse', 'Controlar', 'Pode, com ecrã e som', 1], ['extend', 'Usar como ecrã', 'Ainda não pode', 0], ['folder', 'Pastas', '2 pastas ligadas', 1], ['shield', 'Pedidos de administrador', 'Pode, só na rede local', 1], ['terminal', 'Terminal SSH', 'Pode abrir', 1]],
    laptop: [['mouse', 'Controlar', 'Pode, com ecrã e som', 1], ['extend', 'Usar como ecrã', 'Pode', 1], ['folder', 'Pastas', 'Ainda não pode', 0], ['terminal', 'Terminal SSH', 'Ainda não pode', 0]],
    phone: [['mouse', 'Controlar', 'Pode', 1], ['extend', 'Usar como ecrã', 'Pode', 1], ['cam', 'Câmara e microfone', 'Pode, com aviso no celular', 1]],
    store: [['mouse', 'Controlar', 'Ainda não pode', 0], ['folder', 'Pastas', '1 pasta ligada', 1], ['terminal', 'Terminal SSH', 'Pode abrir', 1]],
  },
  channels: [['net', 'Rede local', true], ['usb', 'USB', true], ['bt', 'Bluetooth', false], ['zap', 'Internet direta', true], ['globe', 'Internet pelo gateway', true]],
  outs: [{ id: 'o1', name: 'Colunas', note: 'Placa deste computador', on: true, icon: 'sound' }, { id: 'o2', name: 'Auscultadores', note: 'Nada ligado agora', off: true, icon: 'headset' }, { id: 'o3', name: 'TV da sala (HDMI)', note: 'Placa deste computador', on: false, icon: 'monitor' }],
  to: { office: true, laptop: false, phone: false }, sound: true,
  mics: [{ id: 'm1', name: 'Microfone do portátil' }, { id: 'm2', name: 'Microfone dos auscultadores', off: true }, { id: 'm3', name: 'Stereo Mix', loop: true, on: 'windows' }], mic: 'm1', micOn: false, micTo: { laptop: true },
  cells: { 6: 'office', 7: 'me', 8: 'laptop', 12: 'phone' },
  moving: [{ id: 'f1', name: 'Relatório de dezembro.pdf', who: 'Escritório', part: 64 }], inbox: [{ id: 'i1', name: 'Fotografias.zip', who: 'Celular da Ana', size: '48 MB' }],
  saved: [{ id: 's1', name: 'Contrato assinado.pdf', note: 'De Escritório, hoje às 11:02' }], muted: false,
  folders: [{ id: 'd1', name: 'Documentos da equipa', note: 'Daqui para Escritório', on: true }, { id: 'd2', name: 'Arquivo', note: 'De Servidor da loja', on: false }], pens: [{ id: 'p1', name: 'Pen de 32 GB', note: 'Ligada neste computador', on: true }],
  users: 2, opts: { boot: true, copy: false, hot: false },
  system: { windows: [['shield', 'Ajudante do Windows', 'Instalado e pronto', 1], ['net', 'Firewall', 'Deixa passar o Bindnet', 1]], linux: [['monitor', 'Partilha de ecrã', 'Autorizada', 1], ['hand', 'Extensão do GNOME', 'Falta ativar: as bordas ainda não funcionam', 0]] },
};
Object.assign(ICONS, {
  mic: ICONS.sound.replace(/>[\s\S]*<\/svg>/, '><rect x="9" y="2" width="6" height="12" rx="3"/><path d="M5 10v1a7 7 0 0 0 14 0v-1M12 18v4"/></svg>'),
  headset: ICONS.sound.replace(/>[\s\S]*<\/svg>/, '><path d="M4 15v-3a8 8 0 0 1 16 0v3"/><rect x="2.5" y="14" width="4.5" height="7" rx="2"/><rect x="17" y="14" width="4.5" height="7" rx="2"/></svg>'),
  pause: ICONS.sound.replace(/>[\s\S]*<\/svg>/, '><path d="M8 5v14M16 5v14"/></svg>'),
});

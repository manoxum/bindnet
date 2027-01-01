// Dados inventados, com a forma dos verdadeiros.
const S = {
  name: 'Escritório', since: '12 de dezembro', code: '482 915', id: '7f3a91c04e5d8b26', ms: 3, up: 1.8, down: 0.2, history: [4, 3, 3, 5, 3, 2, 3, 4, 3, 3, 2, 3, 3, 4, 3, 3, 2, 3, 4, 3], started: Date.now() - 754e3,
  uses: [['services', 'Serviços', 'grid'], ['control', 'Controle', 'mouse'], ['display', 'Ecrã', 'monitor']],
  channels: [
    { key: 'p2p', name: 'Internet direta', icon: 'zap', open: true, ms: 3, note: 'Em uso agora', allow: ['services', 'control', 'display'] },
    { key: 'gateway', name: 'Internet pelo gateway', icon: 'globe', open: true, ms: 376, note: 'De reserva', allow: ['services', 'control'] },
    { key: 'lan', name: 'Rede local', icon: 'net', why: 'Os dois computadores não estão na mesma rede.', allow: ['services', 'control', 'display'] },
    { key: 'usb', name: 'USB', icon: 'usb', why: 'Não há um cabo entre os dois.', allow: ['services', 'control', 'display'] },
    { key: 'bt', name: 'Bluetooth', icon: 'bt', why: 'O outro computador não está ao alcance.', allow: ['services', 'control', 'display'] },
  ],
  sessions: [
    { key: 'control', name: 'Controle remoto', icon: 'mouse', detail: 'Nos dois sentidos, com ecrã e som', live: true },
    { key: 'display', name: 'Ecrã externo', icon: 'extend', detail: 'Nos dois sentidos', live: false },
  ],
  asked: [{ key: 'clip', name: 'Pede acesso ao terminal', icon: 'terminal', detail: 'Chegou há 2 minutos', mine: false }],
  domains: ['exemplo.com', 'loja.exemplo.com', 'portal.exemplo.com'],
  perms: [
    { key: 'files', name: 'Ficheiros', icon: 'file', on: true, items: [
      { key: 'f1', name: 'Receber ficheiros deste nó', note: 'Cada um continua à espera de ser aceite.', on: true },
      { key: 'f2', name: 'Receber na área de transferência', on: true },
      { key: 'f3', name: 'Ver os ficheiros partilhados aqui', note: 'Os que marcou como visíveis para os outros nós.', on: true }] },
    { key: 'folders', name: 'Pastas e pens', icon: 'folder', on: true, items: [
      { key: 'd1', name: 'Oferecer-me pastas', note: 'As que já aceitou continuam até as encerrar.', on: true },
      { key: 'd2', name: 'Montar aqui as pens dele', note: 'Aparecem quando ele as liga e saem quando as retira.', on: true },
      { key: 'd3', name: 'Partilhar as daqui ao ligá-las', note: 'Nunca o disco do sistema.', choice: ['Decidir em cada uma', 'Sempre', 'Nunca'], value: 0 }] },
    { key: 'control', name: 'Controle e ecrã', icon: 'mouse', on: true, items: [
      { key: 'c1', name: 'Pedir controle', note: 'Também com senha ou PIN.', on: true },
      { key: 'c2', name: 'Pedir ecrã externo', note: 'Também com senha ou PIN.', on: true }] },
    { key: 'admin', name: 'Administrador do Windows', icon: 'shield', on: true, native: true, items: [
      { key: 'a1', name: 'Responder a pedidos de administrador (UAC)', note: 'O Windows confirma consigo, neste computador.', choice: ['Não', 'Só na rede local', 'Também pela internet'], value: 0 },
      { key: 'a2', name: 'Mexer em janelas de administrador', note: 'O Windows confirma consigo, neste computador.', on: false, native: true },
      { key: 'a3', name: 'Desbloquear o ecrã', note: 'Ele passa a poder escrever o seu PIN ou a sua senha.', on: false, native: true }] },
  ],
  system: [{ key: 's1', name: 'Rato e teclado', note: 'Para este computador ser controlado.', on: true }, { key: 's2', name: 'Ver o ecrã', note: 'Para projetar ou mostrar este ecrã.', on: true }, { key: 's3', name: 'Avisos', note: 'Para saber quando alguém pede para entrar.', on: false }],
  restore: true,
  access: [{ id: 1, name: 'Senha do escritório', detail: 'PIN e senha · com ecrã e som' }],
  sites: ['admin.loja', 'api.loja', 'app.portal', 'arquivo', 'chat', 'contas', 'cliente.loja', 'dados', 'documentos', 'faturas', 'fluxo', 'formularios', 'gestao', 'imagens', 'mapas', 'notas', 'painel', 'portal', 'registos', 'relatorios', 'stock', 'tarefas', 'vendas', 'video', 'wiki'].map((one, i) => ({ name: one, host: one + '.exemplo.com', fav: [0, 7, 9, 17].includes(i) })),
  local: true, offered: [], mine: ['agenda.local.com', 'biblioteca.local.com', 'camera.local.com'], ssh: false, query: '', onlyFav: false,
};

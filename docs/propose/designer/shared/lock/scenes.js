// Desbloquear um Windows a partir da projeção: só as cenas deste assunto. Dados inventados; o PIN 0000 mostra o erro.
['grant', 'ask', 'seen', 'curtain', 'free', 'mouse', 'only', 'extra', 'crowd', 'busy', 'files', 'late', 'stuck', 'black', 'lost', 'uac', 'secret', 'deny', 'odd', 'unsure', 'rule', 'code', 'gate', 'fail', 'enter', 'wait', 'back'].forEach(k => delete SCENES[k]);
Object.keys(PLACES).forEach(k => delete PLACES[k]);
Object.assign(S, { k: 'lock', pin: '', tries: 3, pad: false }); first.p = 'lock';
const safe = () => `<p class="safe small dim">${ic('shield')}<span>Confirmado · <b class="ok">${WORD}</b> · vai cifrado e não se guarda</span></p>`;
const there = (text = 'Percebi') => btn('lock', text, '', 'main');
Object.assign(SCENES, {
  lock: { in: 'p', name: 'Está bloqueado', make: () => ({ size: 'card', pic: 'dim', still: true, badge: 'lock', h: 'Está bloqueado', p: `O ${NODE} espera pelo PIN do Windows.`, acts: btn('proof', 'Desbloquear', '', 'main') + btn('live', 'Ir lá com o rato', '', 'quiet') }) },
  pin: { in: 'p', name: 'Escrever o PIN', make: () => ({ size: 'card', pin: true, pic: 'dim', still: true, badge: 'lock', h: 'PIN do Windows, só algarismos', p: S.bad ? `<span class="wrong" role="alert">Não desbloqueou. ${S.tries === 1 ? 'Resta 1 tentativa' : `Restam ${S.tries} tentativas`}.</span>` : `O ecrã do ${NODE} fica à vista de quem lá estiver.`, acts: btn('send', 'Desbloquear', '', 'main', S.pin ? '' : 'disabled') + btn('lock', 'Cancelar', '', 'quiet') }) },
  check: { in: 'p', name: 'A desbloquear', next: ['open', 1700], make: () => ({ size: 'card', pic: 'dim', ring: 'spin', h: 'A desbloquear…', p: NODE }) },
  open: { in: 'p', name: 'Desbloqueado', next: ['live', 2200], make: () => ({ size: 'note', tone: 'good', badge: 'check', h: 'Desbloqueado', p: 'A imagem voltou' }) },
  spent: { in: 'p', name: 'Tentativas gastas', make: () => ({ size: 'card', pic: 'dim', tone: 'bad', still: true, badge: 'lock', h: 'Não há mais tentativas daqui', p: `Desbloqueie no próprio ${NODE}.`, acts: there() }) },
  word: { in: 'p', name: 'Sem PIN de algarismos', make: () => ({ size: 'card', pic: 'dim', still: true, badge: 'key', h: 'Só com PIN de algarismos', p: `Este Windows pede outra coisa. Desbloqueie no próprio ${NODE}.`, acts: there() }) },
  taken: { in: 'p', name: 'Alguém mexeu lá', make: () => ({ size: 'card', pic: 'dim', still: true, badge: 'user', h: 'Há alguém no computador', p: 'Não se escreveu mais nada.', acts: btn('proof', 'Escrever outra vez', '', 'main') + btn('lock', 'Deixar', '', 'quiet') }) },
  unsure: { in: 'p', name: 'Ligação cortada', make: () => ({ size: 'card', pic: 'dim', tone: 'warn', still: true, badge: 'info', h: 'Não se sabe se desbloqueou', p: `A ligação caiu a meio. Veja como ficou o ${NODE}; esta tentativa pode ter contado.`, acts: there() }) },
  far: { in: 'p', name: 'Fora da rede', make: () => ({ size: 'card', pic: 'dim', still: true, badge: 'shield', h: 'Só na mesma rede', p: 'Está ligado pela internet. Daqui não se pode desbloquear.', acts: there() }) },
  deny: { in: 'p', name: 'Sem autorização', make: () => ({ size: 'card', pic: 'dim', still: true, badge: 'shield', h: 'Falta autorizar', p: `O ${NODE} ainda não deixa desbloquear daqui. Vá lá e autorize, uma só vez.`, acts: btn('code', 'Já lá estou', '', 'main') + btn('live', 'Ir lá com o rato', '', 'quiet') }) },
  proof: { in: 'p', name: 'A confirmar', next: ['pin', 1100], make: () => ({ size: 'card', pic: 'dim', ring: 'spin', h: 'A confirmar…', p: `Para ter a certeza de que é mesmo o ${NODE}.` }) },
  code: { in: 'p', name: 'Autorizar', make: () => ({ size: 'card', pic: 'none', badge: 'key', h: 'Escreva isto no Windows', p: `No ${NODE}, já desbloqueado. Vale só na rede local e fica no acordo.`, body: '<p class="digits num">4827 1906</p>', acts: btn('pin', 'Já escrevi', '', 'main') + btn('deny', 'Voltar', '', 'quiet') }) } });
// A ordem por que se contam: primeiro o caminho normal, depois o que pode correr mal.
const ORDER = ['lock', 'proof', 'pin', 'check', 'open', 'live', 'spent', 'word', 'taken', 'unsure', 'far', 'deny', 'code', 'exit', 'link', 'end'];
ORDER.forEach(k => { const one = SCENES[k]; delete SCENES[k]; SCENES[k] = one; });

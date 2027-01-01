// O pedido de administrador visto na projeção: dados inventados e passos comuns às três propostas.
const NODE = 'Portátil da Oficina', WORD = 'girassol', LIMIT = 120;
const ASK = { app: 'Instalar plotter', by: 'Oficina Exemplo, Lda.', from: 'Disco rígido neste computador' };
ICONS.start = ICONS.lock; // parado: o outro lado não deixa ver
const SCENES = { uac: 'Pedido UAC', lock: 'Ecrã bloqueado', allow: 'Autorizar' };
const CASES = {
  uac: { ask: 'Chegou um pedido', secret: 'Pede senha', lost: 'Sem resposta', changed: 'Identidade mudou', none: 'Sem autorização' },
  lock: { shut: 'Bloqueado', back: 'Desbloqueado' },
  allow: { rule: 'Escolher', code: 'Código', done: 'Autorizado' } };
const S = { scene: 'uac', state: 'ask', step: 'seen', full: false, left: LIMIT, how: 'no', digits: '', bad: false };
const READY = 800; // o que passa entre «Responder aqui» e o primeiro clique que vale

/** O Windows do outro lado, tal como a projeção o mostra. */
const desk = (dim = false) => `<div class="desk ${dim ? 'dim1' : ''}" aria-hidden="true"><div class="win"><div class="cap1"><i></i>Catálogo<span>— ▢ ✕</span></div><div class="side1">${'<b></b>'.repeat(5)}</div><div class="main1">${'<b></b>'.repeat(8)}</div></div><div class="bar1">${'<i></i>'.repeat(6)}<span>14:32</span></div></div>`;
/** O pedido do Windows: é a imagem que o ajudante envia, por isso carrega-se nela e não em botões nossos. */
const prompt1 = () => { const live = S.step === 'armed', pass = S.state === 'secret';
  return `<div class="uac ${live ? 'live' : ''}" role="group" aria-label="Pedido de administrador do Windows"><p class="uh">Controlo de Conta de Utilizador</p><h3>Deseja permitir que esta aplicação faça alterações no seu dispositivo?</h3>
    <div class="ua"><span>${ic('wand')}</span><b>${ASK.app}</b></div><p>Editor verificado: ${ASK.by}<br>Origem do ficheiro: ${ASK.from}</p>${pass ? '<p class="upass">Senha do administrador<i></i></p>' : ''}
    <div class="ub"><button data-act="yes" ${pass ? 'disabled' : ''}>Sim</button><button data-act="no1">Não</button></div></div>`; };
const proof = () => `<span class="proof">${ic('shield')}<span><b>Confirmado</b> · a sua palavra: <b class="word">${WORD}</b></span></span>`;
const clock = () => '<span class="num small dim" data-left></span>';

/** O que se diz em cada passo: título, explicação e botões. Cada proposta só escolhe onde o põe. */
function talk() {
  const say1 = (h, p, acts = '', tone = '') => ({ h, p, acts, tone }), there = btn('there', 'Respondo lá', '', 'quiet');
  if (S.scene === 'lock') return S.state === 'back' ? say1('Desbloqueado', 'A projeção continua onde estava.', '', 'good')
    : say1(`O ${NODE} está bloqueado`, 'Desbloqueie-o no próprio computador. A projeção volta sozinha.', btn('border', 'Ir lá pela borda', 'mouse', 'main') + btn('hide', 'Fechar a projeção', '', 'quiet'));
  if (S.step === 'yes') return say1('Permitido', `O «${ASK.app}» vai abrir. A janela dele só se controla pela borda.`, '', 'good');
  if (S.step === 'no') return say1('Recusado', 'Nada mudou no outro computador.', '', 'good');
  if (S.step === 'left') return say1('À espera de resposta lá', `Responda no próprio ${NODE}. A projeção volta logo a seguir.`, btn('again', 'Afinal, aqui', '', ''));
  if (S.state === 'lost') return say1('Não se sabe o resultado', 'A ligação falhou a meio do pedido. Veja no outro computador se ainda lá está.', btn('again', 'Tentar de novo', 'history', 'main'), 'warn');
  if (S.state === 'changed') return say1('Não dá para confirmar este pedido', `A identidade do ${NODE} mudou, por isso não se mostra a imagem. Se reinstalou o Windows, autorize outra vez.`, btn('allow', 'Autorizar outra vez', 'key', 'main') + there, 'bad');
  if (S.state === 'none') return say1('Há um pedido de administrador à espera', `Responda no ${NODE}. Daqui só pode recusar.`, btn('no1', 'Recusar', 'close', 'danger') + btn('allow', 'Permitir responder daqui', 'key', ''), 'warn');
  if (S.state === 'secret') return say1('Este pedido quer uma senha', `Escreva-a no próprio ${NODE}. As senhas nunca se escrevem aqui.`, btn('no1', 'Recusar', 'close', 'danger') + there, 'warn');
  if (S.step === 'armed') return say1('Carregue em «Sim» ou «Não» na imagem', 'Confira o nome do programa antes de aceitar.', btn('no1', 'Recusar', 'close', 'danger'), 'go');
  if (S.step === 'arming') return say1('A preparar…', 'Um instante, para nenhum clique distraído contar.', '', 'go');
  return say1(`O ${NODE} pede autorização`, 'Veja primeiro o nome do programa. Só conta o que carregar depois de «Responder aqui».', btn('arm', 'Responder aqui', 'check', 'main') + there);
}
const shows = () => S.scene === 'uac' && ['ask', 'secret'].includes(S.state) && ['seen', 'arming', 'armed'].includes(S.step);
const calm = () => S.step === 'yes' || S.step === 'no' || S.state === 'back'; // o pedido já saiu

/** Autorizar: só se faz uma vez, à frente do Windows, e é igual nas três. */
function allowing() {
  const ways = [['no', 'Não', 'Só vê o aviso e responde lá'], ['near', 'Só na rede local', 'Cabo, USB, hotspot ou a mesma rede'], ['far', 'Também pela internet', 'De qualquer sítio. Quem controlar este computador manda naquele Windows']];
  if (S.state === 'done') return `<div class="panel enter">${mark(true, 'mid')}<h1>Já pode responder daqui</h1><p class="dim">${S.how === 'far' ? 'Na rede local e pela internet.' : 'Só na rede local.'} Retira-se quando quiser, num dos dois computadores.</p><div class="row wrap middle">${btn('try', 'Ver um pedido', '', 'main')}${btn('drop', 'Retirar o acesso', 'trash', 'danger')}</div></div>`;
  if (S.state === 'code') return `<div class="panel enter">${mark(true, 'mid')}<h1>Escreva este código no Windows</h1><p class="dim">Na janela de administrador que se abriu no ${NODE}.</p><p class="code num" aria-label="Código">4827 1906</p>
    <div class="there"><p class="small dim">No ${NODE}</p><div class="row wrap middle"><label class="field">${ic('key')}<input data-code inputmode="numeric" maxlength="9" placeholder="8 algarismos" aria-label="Código de 8 algarismos" value="${S.digits}"></label>${btn('match', 'Confirmar', '', 'main')}</div><p class="wrong small" role="alert" ${S.bad ? '' : 'hidden'}>Não é igual. Por segurança, recomece.</p></div>${btn('back', 'Voltar', 'back', 'quiet sm')}</div>`;
  return `<div class="panel enter">${mark(true, 'mid')}<h1>Ver e responder a pedidos de administrador</h1><p class="dim">No acordo com o ${NODE}. Está desligado até o permitir.</p><div class="ways" role="radiogroup" aria-label="Por onde">${ways.map(w => `<button role="radio" data-act="how" data-v="${w[0]}" aria-checked="${S.how === w[0]}"><span class="dot1"></span><span><b>${w[1]}</b><span class="small dim">${w[2]}</span></span></button>`).join('')}</div>
    ${btn('next', S.how === 'no' ? 'Deixar desligado' : 'Continuar', '', 'main tall')}<p class="small dim">O ecrã bloqueado, os PIN e as senhas ficam sempre de fora.</p></div>`;
}

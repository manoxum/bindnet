# Controlo remoto do UAC, das janelas de administrador e do ecrã bloqueado no Windows

Estado (2027-01-01): UAC (fase 1), janelas de administrador e ecrã bloqueado escritos e verificados por testes (no
Linux) e pela verificação de tipos para Windows; **nunca correram num Windows**. A janela nativa do Windows (C#) nem
sequer foi compilada.

## O que faz

- O controlo passa **pela borda**, com o ecrã do Windows **à vista da pessoa**: não há imagem remota do UAC nem do
  ecrã bloqueado (escreve-se às cegas se o ecrã não estiver à vista).
- Num **UAC** respondem o rato e três teclas (Enter, Escape, Tab); nas **janelas de administrador** e no **ecrã
  bloqueado**, o rato e o teclado inteiro.
- Desligado por omissão. Liga-se em cada Windows, à frente dele, com UAC, para os computadores escolhidos.
- **Fora:** início de sessão (depois de reiniciar ou terminar a sessão), Ctrl+Alt+Del, celular como controlador,
  «Ver ecrã». Não se usa `uiAccess`, que exigiria assinar o agente e instalá-lo em Program Files: ele é grande, fala
  com a rede e vive numa pasta escrevível.
- **Aviso a quem vê** (`hub/blocked/unseen.rs`): enquanto o ecrã seguro está à frente, as janelas que mostram este
  computador dizem que há uma autorização à espera e que se responde nele. Não leva nada do que o UAC mostra. Repete-se a
  cada segundo e sai sozinho 4 s depois do último. Também com o acesso ligado (o ajudante trata do UAC sem
  `Input::Blocked`). O celular ainda não o mostra. É uma faixa ao cimo, que não tapa a imagem, com «Encerrar projeção»; na janela própria do Windows é a folha da doca, na base.
- **«Abortar pedido»** (`hub/uac/refuse.rs`): nessa faixa, quem pode controlar o Windows e tem lá a chave autorizada recusa o
  UAC. A janela só diz `UAC_REFUSE`; o agente assina um Escape, que no UAC é «Não», e nenhum outro gesto. O Windows
  (`uac_refusals`) só aceita isso de quem não tem o rato lá. Nunca aprova, nem serve no bloqueio ou nas janelas de
  administrador. Sem autorização da chave **deste** controlador não se oferece o botão, e a faixa diz para
  autorizar lá este computador; um gesto que chegue na mesma não passa ao ajudante. Fica ativo 1 s depois de aparecer; sem efeito em 3 s, a faixa diz que o pedido continua aberto.
- **Fase 2 (decidida, por escrever):** ver e responder ao UAC dentro da projeção, em [`uac-view.md`](uac-view.md).

## Janelas de administrador

Autorizam-se **à parte** (`enable-windows`): quem só responde aos UAC não chega a elas. Quem é autorizado pode fazer
nesse Windows tudo o que um administrador faz.

- O serviço mantém pronto um ajudante em `winsta0\Default`. Com uma janela de administrador em foco ou debaixo do
  cursor, e sem um arrasto a meio, ele abre `\\.\pipe\bindnet-uac-window` e envia um desafio (primeiro byte 3, e não 1).
- O controlador passa a assinar o que vai pela borda: rato e **teclado inteiro** (códigos de varrimento). O domínio da
  assinatura é outro: um gesto feito para uma janela nunca aprova um UAC, mesmo que o agente troque os desafios.
- Cada gesto só entra na secretária da pessoa, desbloqueada. A sessão acaba 1 s depois de a janela sair do foco e de
  debaixo do cursor (não com algo premido), logo que apareça um UAC ou o bloqueio, e ao fim de 1 hora; vem outra a seguir.
- **Nada fica preso:** o ajudante repete a tecla (o Windows não repete as injetadas) e larga tudo se passarem 1,5 s sem
  a confirmação assinada (`Hold`), ou quando quem controla sai, cai ou é mandado para casa.
- **Quem não está autorizado** não fica sem rato: o agente vê a assinatura nas chaves de HKLM, deixa de lhe pedir que
  assine e valem as regras de `remote-control.md` (clicar noutra janela). Quem decide é sempre o ajudante.
- **Só pela borda.** Dentro de «Ver ecrã», e a partir do celular, as janelas de administrador continuam fechadas.

## Ecrã bloqueado

Decisão do dono (2027-01-01): revoga-se a exclusão anterior do bloqueio. Mantém-se a autorização explícita.

- Autoriza-se **à parte** (`enable-full`), numa só elevação que inclui UAC e janelas de administrador. A pergunta
  mostra a impressão da chave, diz que o outro computador poderá escrever o PIN ou a senha e abrir a sessão, e tem
  «Não» por omissão. `enable` e `enable-windows` **retiram** o bloqueio à mesma chave.
- O serviço lança o ajudante `lock` em `winsta0\Winlogon` da sessão da consola só quando há chaves em «Lock» e o
  Windows diz com certeza que a sessão está bloqueada (`WTSSessionInfoEx`, `SessionFlags == 0`). Na dúvida, não.
- Antes de cada gesto: secretária «Winlogon», sessão bloqueada e **nenhum** `consent.exe` genuíno. Um UAC e o
  bloqueio usam a mesma secretária, por isso nenhum dos dois modos serve no outro (`consent`, `unlocked`, `locked`).
- O desafio tem a marca 4 e o domínio de assinatura é «lock»: um gesto assinado para um modo nunca serve noutro,
  mesmo que o agente troque a marca do desafio. Vida de 1 hora, e nada se carrega nos primeiros 200 ms.
- Ao desbloquear, o ajudante sai e larga o que estiver premido, já na secretária que passou a receber.
- Canal `\\.\pipe\bindnet-uac-lock`, com as mesmas permissões dos outros.
- Sem ninguém com sessão iniciada (ecrã de entrada) o ajudante não é lançado. Enquanto espera, só consulta o estado
  da sessão (200 ms) e a lista de HKLM (1 s); a verificação completa faz-se antes de cada gesto. Se não se conseguir
  saber se há um `consent.exe`, o bloqueio recusa (e o UAC também).
- **Quem não está autorizado** (ou é um nó antigo) volta a casa, como antes: o agente compara a chave que o nó disse
  ter com a lista de HKLM e só a esse pede que assine. Quem decide é sempre o ajudante, pela assinatura.
- Não se regista o que se escreve, nem no agente nem no ajudante: só quando, quem (impressão) e quantos gestos.

## Ligar sem linha de comandos

1. O controlador diz a sua chave **pública** para aquele nó na apresentação já autenticada (`uac_key`, só a um
   Windows que pode controlar). O controlado só a guarda (em memória, por nó) se forem 64 algarismos hexadecimais e
   se o acordo o deixar mexer aqui.
2. O programa de computador mostra, por nó, as impressões: no controlador, «Para este computador mexer em X,
   autorize lá»; no Windows controlado, «Permitir que X responda ao UAC e ao ecrã bloqueado DESTE computador…», ou que X já
   está autorizado (só com a chave nas três listas). Está no menu da bandeja (Windows; no Linux só
   a impressão), na janela local («Nós») e na janela nativa do Windows. Não está no painel web. «Retirar o acesso»
   aparece nos três sítios enquanto HKLM tiver alguma chave, mesmo sem nenhum nó ligado.
3. O programa lança `%ProgramFiles%\Bindnet\app\bin\bindnet-uac.exe enable-full <chave>` (ou `disable`, que retira
   **todos**). A janela só diz de que nó se trata; a chave vem do agente **deste** computador. Nada se liga sozinho: é
   o `bindnet-uac` que pede elevação e pergunta.

**Encerrar o acordo não retira a chave.** Ela fica em HKLM até «Retirar o acesso», `bindnet-uac disable` ou a
desinstalação. Sem acordo não há ligação e o agente não entrega gestos desse computador; mas o ajudante só confere a
assinatura, não o acordo: quem ainda tenha a chave privada e um programa na conta da pessoa que lhe sirva de
transporte continuaria a ser aceite. E se o mesmo computador voltar a emparelhar com a mesma chave, tem o acesso sem
nova pergunta. Para retirar a confiança, encerrar **e** «Retirar o acesso».

A chave recebida não vale nada sozinha. Um programa na conta da pessoa pode mostrar outra: **a defesa é comparar a
impressão** com a que o computador do controlador mostra. A linha de comandos continua a funcionar (`uac/<nó>.txt`).

## Ameaças

O adversário é um programa na conta da pessoa controlada, incluindo código injetado no agente. Quer aprovar um UAC ou
abrir a sessão.

| Ameaça | Defesa |
| --- | --- |
| Fabricar um clique ou uma tecla | cada gesto é assinado (ed25519); a chave pública está em HKLM, só de administradores |
| Repetir um gesto ou uma sessão | sessão ao acaso, contador que só sobe, vida limitada |
| Entregar só alguns gestos, para compor outra coisa | contador sem buracos e um só fluxo por sessão: faltando um, ou vindo de outro fluxo, larga-se tudo e começa outra sessão |
| Usar num modo o gesto feito para outro | um domínio de assinatura por modo |
| Usar num computador o gesto feito para outro | o controlador tem uma chave por computador controlado |
| Um clique a caminho quando o ecrã muda | nos primeiros 800 ms (UAC) ou 200 ms nada se carrega |
| Usar o ajudante fora do seu ecrã | condições conferidas antes de cada gesto (no bloqueio, o estado é visto há menos de 50 ms; a secretária, sempre) |
| Outra janela por cima do pedido de UAC (Ctrl+Alt+Del, bloqueio) | um clique exige a janela do pedido debaixo do cursor, e uma tecla exige-a em foco (`observe/aim.rs`); mexer o rato e largar passam sempre |
| Chave hostil vinda do outro nó | só 64 hex, reescrita a partir dos bytes, e impressão a comparar |
| Nó trancado pelo PIN do Bindnet, ou que só vê | os gestos assinados dele são recusados |
| Atacar o ajudante (corre como SYSTEM) | mensagens de tamanho fixo, sem chave privada, só `ring`; 16 erradas fecham |
| Canal falso, criado por um programa da pessoa antes do ajudante, para receber o PIN | o agente só fala com um canal cujo dono é o SYSTEM; na dúvida, recusa. O canal falso ainda pode impedir o ajudante de criar o seu (nada se controla, e nada se entrega) |
| Trocar o executável do serviço | só se liga a partir de Program Files |

Só nas janelas de administrador: um programa na conta da pessoa não fabrica teclas, mas pode trazer uma janela de
administrador já aberta para a frente enquanto o controlador escreve, ou tapá-la com outra. A pessoa vê o ecrã e é o
mesmo risco de escrever no próprio teclado. Com o ecrã seguro do UAC desligado no Windows, o pedido aparece na
secretária da pessoa e quem tem `enable-windows` responde-lhe sem a espera de 800 ms. Com dois controladores
autorizados ao mesmo tempo, mexe o primeiro.

**Riscos próprios do ecrã bloqueado, que se aceitam ao ligar:**

- **O PIN ou a senha passam pelo agente.** Os gestos são assinados, não cifrados até ao ajudante: um programa malicioso
  que se injete no agente (conta da pessoa) pode **ler** o que se escreve no ecrã bloqueado, coisa que a secretária
  segura do Windows impede no teclado local. Não pode fabricar nem trocar teclas. Fechar isto exige cifrar do
  controlador ao ajudante, com a identidade do ajudante fixada no controlador (por fazer).
- A rede não os lê (o canal entre nós é cifrado e autenticado), mas o computador do controlador sim.
- Quem controlar o computador do controlador abre a sessão do controlado sem ninguém lá, e torna-se administrador se a
  conta o for. Bloquear o ecrã deixa de proteger contra quem tenha essa chave.
- Quem vir o monitor do controlado vê os pontos do PIN a aparecer e o que se faz a seguir.

**O que não se defende:** quem controla o computador do controlador (tem a chave); quem já é administrador no
controlado; um programa que pede o seu próprio UAC à espera que o aprovem (a pessoa vê o ecrã verdadeiro e
decide); o agente atrasar ou reter gestos; engenharia social ao ligar.

## Peças

- **`bindnet-uac.exe`** (`services/bindnet-remote/uac/`): serviço `BindnetUac` (`LocalSystem`) e, lançados por ele na
  sessão da consola, os ajudantes do UAC e do bloqueio (`winsta0\Winlogon`) e das janelas de administrador
  (`winsta0\Default`). O serviço `Bindnet` não ganha direitos. Canais `\\.\pipe\bindnet-uac`, `-window` e `-lock`: só
  SYSTEM e o utilizador da sessão, sem clientes da rede, uma instância cada. O dono é o SYSTEM, e o agente confere-o ao abrir.
- **Agente controlado:** com chaves em HKLM, liga-se ao canal que houver e só transporta (`UAC`, `UAC_GESTURE`). Sem
  ajudante de UAC em 3 s, avisa como sempre (`remote-control.md`, «Janelas de administrador»). Ao bloquear, o nó
  continua ligado e na grelha.
- O ajudante larga o premido, em vez de o repetir, logo que as condições do gesto deixem de valer. O que o controlador
  tinha premido quando o ecrã bloqueou volta a largar-se depois de desbloquear.
- **Agente controlador:** assina o que passa pela borda (de um visor, só o Escape de «Abortar pedido»). Uma chave por computador em
  `<pasta do agente>/uac/<nó>.key` (0600 no Linux), com o comando para a autorizar em `<nó>.txt`.

## Fluxo

1. **Ligar** (uma vez): pela janela ou pelo menu (ver «Ligar sem linha de comandos»), ou, no Windows, com
   `bindnet-uac enable <chave>`: pede elevação, mostra a impressão (SHA-256) da chave, que se compara com a do
   controlador, e só com «Sim» (omissão: Não) grava em `HKLM\SOFTWARE\Bindnet\Uac` e cria o serviço.
2. **UAC:** o ajudante confere as condições, abre o canal e envia o desafio (sessão). O agente passa-o a quem
   controla e se apresentou capaz (`signs_uac`). O que estava premido larga-se.
3. Cada gesto vai assinado; o ajudante confere assinatura, contador e condições e faz `SendInput`.
4. O UAC sai ou passam 2 minutos: o ajudante larga o premido e acaba. O seguinte é outra sessão.
5. **Janelas de administrador:** o mesmo com `bindnet-uac enable-windows <chave>`, que inclui os UAC.
6. **Ecrã bloqueado:** o mesmo com `bindnet-uac enable-full <chave>`, que inclui os dois anteriores. Bloqueada a
   sessão, o controlador autorizado continua ou volta a entrar, carrega numa tecla para abrir o ecrã de entrada e
   escreve o PIN; desbloqueada, volta o controlo normal.
7. **Desligar:** `bindnet-uac disable`, para tudo, ou a desinstalação.

Registo (`Program Files\Bindnet\uac.log`): ligar, desligar, abertura, impressão de quem controlou e contagens.
**Nunca** teclas, posições nem chaves.

## Instalador, versões e nós antigos

- O pacote de Windows leva `app\bin\bindnet-uac.exe` e **não** cria o serviço. Atualizar para-o e volta a arrancá-lo;
  desinstalar retira o serviço e as chaves.
- Sem certificado de assinatura de código: a confiança vem de estar em Program Files; o UAC mostra «editor
  desconhecido» ao ligar.
- `MIN_COMPATIBLE`: sem alteração. `signs_uac`, `signs_windows`, `signs_lock` e o campo `uac_key` são aditivos e
  opcionais: um nó antigo não os diz nem os lê. Controlador antigo com Windows novo: no bloqueio volta a casa, como
  antes, e não há botão (liga-se pela linha de comandos). Windows antigo: não recebe nada de novo.
- O modo de um `bindnet-uac` antigo não conhece `enable-full`: o agente e o ajudante vão juntos no mesmo instalador.

## Limites

- **Início de sessão depois de reiniciar ou de terminar a sessão fica de fora:** o agente corre na sessão da pessoa;
  sem ela não há ligação.
- Se a política do Windows exigir Ctrl+Alt+Del para desbloquear, não se consegue (`SendInput` não o produz).
- Só a sessão da consola. Um computador suspenso não está ligado. Com um UAC pendente na altura do bloqueio, o modo de
  bloqueio espera que ele desista (cerca de 2 minutos).

## O que falta para ver o ecrã seguro

Desenho em [`uac-view.md`](uac-view.md) (só o UAC; sem código). O ecrã bloqueado fica de fora. A mesma troca de chaves
fecharia a leitura do PIN pelo agente, se um dia se decidir.

## Por provar num Windows real

**Provado em 2027-01-01, num Windows 11:** ligar com `enable-full` pelo menu, o serviço a arrancar e a lançar o ajudante, e os
gestos de outro computador aceites com um UAC à frente (184 aceites, 0 recusados). O resto continua por provar:

Carregar no ecrã seguro e escrever numa janela de administrador; o gasto do ajudante à espera (olha 25 vezes por
segundo); a deteção das condições; mudança de utilizador e RDP; permissões dos canais, do registo e do ficheiro de
registo; a conferência do dono do canal (que `O:SY` é aceite e que o agente o consegue ler); o serviço a lançar o ajudante na sessão; o antivírus; o atraso até o ajudante estar pronto.

No bloqueio: que a secretária que recebe é a «Winlogon» em todos os estados do ecrã bloqueado do Windows 10 e 11
(cortina incluída; se não for, nada é injetado); que o `SendInput` chega ao campo do PIN; o rato lá; o ecrã apagado; o
que acontece às teclas premidas no instante do desbloqueio; o atraso entre bloquear e poder escrever (e se o ponteiro
vai a casa e tem de voltar a entrar). Os botões e menus novos do programa de computador e a compilação da janela C#.

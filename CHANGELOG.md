# Changelog

## Unreleased

- Autorizar o UAC e o PIN na projeção (`bindnet-uac`, `bindnet-remote`, `bindnet-desktop`, ainda desligado), com o desenho B: em quem controla carrega-se em
  «Pedir», e no Windows escolhe-se cada coisa numa janela de administrador, com um só código. O PIN nunca vem marcado. No acordo vê-se o que está dado dos
  dois lados, retira-se cada uma com efeito imediato, e «Voltar a permitir» repõe o PIN depois de 6 errados. Só testes automáticos e ecrãs em ficheiro: falta
  o ensaio. Compatibilidade: passo novo (5) e resultado com mais valores na moldura 82, que nenhuma versão tem ligada; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Desbloquear um Windows com o PIN escrito em quem o projeta (`bindnet-uac`, `bindnet-remote`, ainda desligado): está escrito o lado do Windows. Um
  ajudante à parte confere que a sessão está mesmo bloqueada, guarda a tentativa antes de escrever, escreve o PIN de uma só vez e para se alguém
  mexer no computador. Autoriza-se como se diz acima. Só testes automáticos, com um Windows a fingir. Compatibilidade: molduras novas 83 e 84, só
  para quem disser `unlocks`, e ainda ninguém o diz; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- UAC na projeção quando há alguém no próprio computador (`bindnet-uac`, `bindnet-remote`, ainda desligado): se o rato ou o teclado de lá mexerem
  com o pedido aberto, da projeção só se pode recusar, com a Esc, e a doca diz «Responda no outro computador». Também não há imagem nem resposta
  enquanto o ecrã do Ctrl+Alt+Del ou do bloqueio estiver a correr, nem com uma janela do tamanho do ecrã à frente. Só testes automáticos.
  Compatibilidade: mensagens novas só na conversa do UAC, que nenhuma versão tem ligada; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Encerrar um acordo retira também a autorização desse computador para ver e responder aos UAC na projeção (`bindnet-uac`, `bindnet-remote`,
  `bindnet-desktop`, ainda desligado), mesmo que tenha acabado com o Bindnet parado; mudar os termos conta como acabar. Um acordo novo volta a pedir o
  código. O acesso dado pela borda do ecrã não muda. Só testes automáticos. Compatibilidade: só dentro do mesmo computador; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Revisão de segurança da ligação inicial do UAC na projeção (`bindnet-uac`, `bindnet-remote`, `bindnet-desktop`, ainda desligado): «Só na rede
  local» já não aceita uma VPN; a janela do código larga quem entra de outra sessão do Windows; o pedido de administrador só abre depois de o agente
  aceitar; nenhuma chave se grava sem o serviço criado, também no acesso pela borda; um «Não» que não se guarda já não volta atrás; e retirar o acesso
  ou encerrar o acordo apaga a escolha, e um acordo novo nunca herda a do anterior; o backend
  (`bindnet-backend`) recusa que um computador volte a pedir com o identificador de um acordo acabado. O depurador usa a mesma regra para saber o que está perto. Só testes automáticos. Compatibilidade: sem mudança
  entre computadores; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Ligar «ver e responder ao UAC na projeção» (`bindnet-uac`, `bindnet-remote`, `bindnet-desktop`, ainda desligado): começa-se nos dois
  computadores, quem vai ver mostra um código de 8 algarismos e a pessoa escreve-o numa janela de administrador do Windows. Só com o código certo
  se grava alguma coisa. No Windows escolhe-se por onde cada nó pode ver: Não, Só na rede local ou Também pela internet. A doca ganha «Permitir daqui»
  e «Autorizar outra vez». Só testes automáticos e ecrãs em ficheiro: nada correu como administrador nem com um UAC verdadeiro. Compatibilidade:
  moldura nova 82 só para quem disser `shows_uac`, e ainda ninguém o diz; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Pedido de UAC na doca (`bindnet-remote`, Windows, ainda desligado): largar uma tecla com o Alt em baixo já não prende a seguinte; um clique espera
  também que o nome e o editor estejam quietos; a doca diz quando a imagem ainda mudava; o mínimo para responder daqui passa de 60 % para 80 % do
  tamanho; e o anel não recomeça se a ligação cair e voltar. Compatibilidade: só dentro do mesmo computador; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Pedido de UAC na doca (`bindnet-remote`, Windows, ainda desligado): «Respondo lá» já não acaba em «Não se sabe o resultado», e o pedido a seguir a
  uma falha começa com o anel do tempo cheio. Compatibilidade: sem mudança no protocolo; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Revisão de segurança do pedido de UAC na doca (`bindnet-remote`, Windows, ainda desligado): teclas e cliques só contam com o pedido à vista e
  premidos já depois da espera; nenhuma tecla fica presa no outro computador; os botões não saltam; um pedido ilegível não se responde daqui; e só
  a janela aberta pelo agente os recebe. Compatibilidade: só dentro do mesmo computador; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Falhas de um pedido de UAC na doca (`bindnet-remote`, Windows): «Não dá para confirmar» quando a identidade do outro computador mudou, «Não se
  sabe o resultado» quando o sinal para depois de responder, e «Responda no outro computador» sem permissão. As duas primeiras continuam
  desligadas; a última muda o aviso de hoje, que passa também a escurecer a imagem. Uma ligação que cai tira o pedido da doca. «Permitir
  daqui» e «Autorizar outra vez» esperam pela ligação inicial. Visto só em ficheiro. Compatibilidade: só texto e mensagens dentro do mesmo
  computador; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Pedido de UAC na doca da projeção (`bindnet-remote`, Windows, ainda desligado): a doca mostra a imagem do pedido, a palavra de prova fora
  dela, «Responder» e «Respondo lá». Um clique só conta depois de «Responder» e da espera, sobre a imagem que está à vista e sem arrastar. As
  cenas viram-se desenhadas em ficheiro, com um pedido inventado; falta um UAC verdadeiro, a ligação inicial e as cenas de falha. Compatibilidade:
  molduras 133 e 134 só entre o agente e a janela do mesmo computador; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Ver e responder ao UAC na projeção (`bindnet-uac`): escrita a parte que capta o pedido, o leva cifrado ao outro computador e só
  carrega se ele ainda for o que se viu. Está desligada: ainda não há como a ligar nem onde a ver. Compatibilidade: mensagens 80 e 81, só para quem
  disser `shows_uac`, e ainda ninguém o diz; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Mudar de nó sem sair dos detalhes (`bindnet-desktop`, janelas do Linux e do Windows, desenho H de `painel-nativo`): o topo da página de um
  nó mostra-o ao centro, com o anterior e o seguinte aos lados. Carregar no do centro abre a lista de todos, com o estado de cada um, e as
  bolinhas dizem quantos há («3 de 12» com mais de sete). Alt+← e Alt+→ fazem o mesmo. Fica-se na mesma parte da página.
  Compatibilidade: só a apresentação de dados que já lá estavam, sem impacto entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Caminho final no Windows (`bindnet-desktop`): ao partilhar uma pasta, por nó ou por link, e ao escolher onde aparece a de outro, pergunta-se ao
  próprio Windows onde ela fica, e confirma-se depois de aberta. Uma pasta deste computador escrita como pasta de rede deixa de se aceitar; as
  do OneDrive e as de outros computadores continuam. Ao apagar, «a pasta ainda tem coisas» volta a dizer-se no Windows. Os testes do programa
  passam todos no Windows, e os que lá eram saltados correm, menos um. Compatibilidade: só neste computador, sem impacto no protocolo entre nós;
  `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Escolher um só ecrã de um computador ao ocupar uma célula da grelha (`bindnet-desktop`, `bindnet-frontend`): com um nó que tem vários
  monitores, a janela «Célula» passa a ter o campo «Ecrã», com «Todos juntos» e cada monitor pelo nome e tamanho (por exemplo, o HDMI). Os
  outros ficam onde o nó já estava. Antes só se separavam na página do nó, no fim da «Ligação». Igual no Linux, no Windows e no painel web.
  Compatibilidade: usa as células por monitor que já existiam, sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- O menu da bandeja deixa de ter «UAC e ecrã bloqueado» (`bindnet-desktop`), a pedido do dono: o acesso vai passar todo para o acordo. Até lá,
  dar e retirar o acesso continua na janela do Bindnet, em «Nós» e em «Permissões». O que já estava autorizado não muda. Compatibilidade: só neste
  computador, sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Backup antes de atualizar (`kaxf.yml`): propõe ao KXF guardar o PostgreSQL e os volumes de configuração, certificados e VPN antes de atualizar
  teste ou produção. `www_data` e `blob_data` ficam indicados, mas desligados, porque podem ser grandes. Compatibilidade: sem impacto no
  protocolo entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Rato invisível na projeção de um Windows (`bindnet-remote`): a imagem ia sem o rato, para quem vê desenhar o seu; quando era outro computador,
  ou a pessoa sentada, a mexê-lo, ninguém o desenhava. Agora vai na imagem sempre que não é quem vê a mexê-lo. Visto a entrar e a sair de uma
  captura verdadeira; **falta vê-lo numa projeção real**. Basta a versão nova no Windows projetado. Compatibilidade: sem mudança no protocolo
  entre nós, e serve também visores antigos; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Um ficheiro arrastado dentro da projeção passa com o rato (`bindnet-remote`): pela porta da borda, segue para o computador ou monitor ao
  lado e guarda-se onde se largar. Só sai do computador projetado depois de largado. Antes o rato voltava para trás e só dava para largar na
  porta. Vale para um Windows projetado; com um Linux projetado ainda não há portas. Testado com computadores a fingir; falta ver com os
  verdadeiros. Compatibilidade: capacidade nova `takes_out`; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- «Retomar» em vez de só um aviso (`bindnet-remote`, `bindnet-desktop`): quando o GNOME pára a partilha, retira a autorização ou a pergunta é
  recusada, a página Ecrãs mostra um botão que a volta a abrir, sem mexer nos acordos, e diz a razão uma só vez. O Windows não pára a partilha
  desta forma e não mostra o botão. Também aparece se a autorização sair com o ecrã bloqueado. Visto com dados inventados; falta ver com uma paragem verdadeira. Compatibilidade: pedido `retry` e campo
  `stopped`, só entre o programa e o agente do mesmo computador; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Programa do Linux depois de sair e voltar a entrar na sessão (`bindnet-desktop`): numa conta com serviços sempre ativos, o programa sobrevivia
  à sessão e ficava sem ícone na barra, preso ao ecrã antigo. Agora dá pelo fim dela, espera pela seguinte e recomeça lá, só com o ícone.
  Uma transferência a correr acaba primeiro; só uma parada há um minuto se corta.
  Dá pelo fim quando o ecrã fecha, e não só pelo barramento, que o GNOME nem sempre reinicia (falhou assim numa saída verdadeira).
  Visto com um GNOME à parte; falta repetir numa saída verdadeira. Compatibilidade: só neste computador; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Modo rápido no canto também no GNOME (`bindnet-desktop`): a janela encosta ao canto de baixo à direita, como no Windows, e ao mudar de modo
  volta ao meio. Arrastada, fica onde a puseram. As janelas dos outros programas não se movem. Vindo de maximizada, já não fica larga. A extensão nova só entra na sessão seguinte.
  Visto num GNOME à parte, com um monitor. Compatibilidade: só aspeto; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Janela do código de emparelhamento (`bindnet-frontend`, `bindnet-desktop`, `bindnet-android`, proposta A): os dois nós com o fio entre eles,
  um visto em quem já confirmou, os 6 dígitos grandes e uma barra com o tempo que falta. «Ligado» e «recusado» têm agora o seu ecrã, com
  «Abrir o nó» e «Tentar de novo»; antes a janela só se fechava. Os botões esperam um instante quando mudam, para um duplo clique não confirmar nem
  terminar sem querer. Visto com dados inventados no painel, na janela do Linux e na página local;
  a do Windows falta compilar e ver, e a do Android só se compilou. Compatibilidade: o mesmo código, as mesmas rotas e o mesmo prazo;
  `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Testes do programa do computador (`bindnet-desktop`): num computador com o Bindnet instalado, gravavam nos Downloads de quem testava e
  falavam com o Bindnet verdadeiro. Agora usam só pastas temporárias e um servidor falso. Compatibilidade: só testes; `MIN_COMPATIBLE`
  mantém-se em `v1.0.1.0`.

- Menu do ícone no Windows (`bindnet-desktop`): podia fechar-se sozinho ao expandir uma opção. O Windows fecha o menu inteiro quando uma
  linha muda, e uma mudança já começada ainda apanhava o menu a abrir. Agora as mudanças e o menu aberto excluem-se. Ensaiado num menu à parte,
  com mudanças pedidas sem parar: não se fechou; falta o uso real. Compatibilidade: só o menu; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- «Abortar pedido» e autorização do UAC (`bindnet-remote`, `bindnet-desktop`): o botão aparecia também a quem não estava autorizado naquele
  Windows, e carregar nele não fazia nada. Agora só aparece a quem foi autorizado lá antes de o pedido aparecer; aos outros a
  faixa diz para autorizar lá este computador. O menu e as janelas dizem em que computador se autoriza e quem já está autorizado, porque era
  fácil dar o acesso ao computador errado. Só testes automáticos; falta o uso real. Compatibilidade: sem moldura nem campo novo entre nós; um
  visor antigo também deixa de ver o botão que não funcionava. `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Explorador de ficheiros (`bindnet-desktop`): com dois lados numa janela estreita, a barra dos escolhidos tapava a lista; agora ocupa duas
  linhas. Num Windows, com pastas de ensaio, viram-se mover a arrastar, copiar, nome repetido, Reciclagem e «Anular».
  Compatibilidade: só o aspeto da página; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Explorador de ficheiros do programa (`bindnet-desktop`, proposta F): página nova com os nós em cima, um lado ou dois, atalhos, procura,
  copiar e mover entre nós com pausa, e apagar para o lixo com «Anular». Visto num Chrome à parte com o programa verdadeiro e pastas de ensaio;
  faltam o telefone, o toque e o arrastar com rato verdadeiro. Compatibilidade: usa as partilhas de sempre, sem mudança no
  protocolo entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Acordo de um nó no painel (`bindnet-frontend`, proposta G): «Já pode entrar aqui» passa a uma faixa no cartão do topo, à vista em todos os
  separadores, com «×» para encerrar; «Entrar sem esperar» é uma linha em cada lado. O pedido leva só o PIN ou a senha, porque o servidor
  reconhece o utilizador por ele. O aviso de «Encerrar» diz agora que o controle e o ecrã externo acabam juntos. Visto num Chrome à parte com
  dados inventados; falta o uso real. Compatibilidade: as rotas de sempre; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Menu do ícone no Linux (`bindnet-desktop`): um submenu aberto já não se fecha sozinho quando uma linha muda; as mudanças esperam que o menu
  feche, como no Windows. A biblioteca da bandeja passa a ser uma cópia em `third_party`. Visto num GNOME à parte, com e sem a correção.
  Compatibilidade: só o menu; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Testes do monitor extra (`bindnet-remote`): só correm no Linux, o único sistema que o cria; no Windows falhavam sempre. Compatibilidade: só
  testes; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Projeção no Linux (`bindnet-remote`): traço verde ao meio da base, a dizer que a doca sobe dali, e a imagem parada escurece enquanto a ligação
  não volta, como no desenho. Compatibilidade: só aspeto; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Doca na projeção do Windows (`bindnet-remote`): os avisos deixam de tapar a imagem. Sobem da base do monitor, com o orbe do Bindnet, e a
  imagem encolhe para lhes dar lugar. A ligação caída mostra o tempo que falta num anel; «Ainda não há imagem» ganha «Tentar de novo». Com
  o rato 1 s ao meio da base aparecem Som, Como sair e Encerrar, por onde vem a imagem, a latência e quantas pessoas lá estão. Um traço
  verde mostra onde sobem, e a imagem parada escurece. Medida num Windows real, não atrasa a imagem. **Falta vê-la numa projeção real.**
  Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Doca da projeção no Linux (`bindnet-remote`): ao abrir, mostra a ligação por onde vem a imagem e a latência («USB · 1 ms») e quantas pessoas
  lá estão; avisa também quando alguém está a usar o computador. «Ecrã preto» fica de fora, para não atrasar a imagem.
  Compatibilidade: a moldura `PATH` (132) só existe entre o agente e a janela do mesmo computador; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Hotspot na janela do Linux (`bindnet-desktop`): com a janela tapada, o código da rede fecha-se e a senha do formulário esconde-se, sem perder
  o que já foi escrito. Sem resposta do hotspot, o modo rápido pergunta de minuto a minuto, e não de 10 em 10 segundos.
  Compatibilidade: só a janela; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Janela do Windows (`bindnet-desktop`): um aviso escondido já não deixa um espaço vazio nos diálogos. Compatibilidade: só aspeto;
  `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Janela do Linux (`bindnet-desktop`) comparada com a proposta D e corrigida: «Bindnet a funcionar» antes do ID, copiar e emparelhar só com
  ícone, «Recusar» e «Permitir» por extenso, título em cada página do completo, miniaturas em «Como quero ver», quadro de acessos com caixas,
  e «Utilizadores remotos» a abrir o painel. Faltam o microfone e «O que este sistema autoriza», que o programa ainda não tem.
  Compatibilidade: só aspeto; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Janela do Windows (`bindnet-desktop`) comparada com a proposta D e corrigida: o estado antes do ID, «Recusar» e «Permitir» por extenso,
  títulos e contadores mais visíveis, seta nas linhas dos nós e atalhos do nó com o nome inteiro. A página do nó
  tem três partes (o que ele faz aqui, o que eu faço lá e a ligação), com as permissões a mudar no sítio, e «Quem pode o quê» mostra
  todos os nós numa tabela. O microfone fica de fora: ainda não existe. Visto com dados inventados. Compatibilidade: só aspeto; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Link público de uma pasta com página nova (`bindnet-backend`, `bindnet-frontend`, `bindnet-migration`, proposta D): **Início** com mosaicos,
  **Galeria** com miniaturas e **Lista**, trocadas na doca; procurar, escolher vários e levá-los num só .zip, apresentar as imagens, e o
  «voltar» do telefone anda dentro da pasta. No painel, cada link pode pedir **senha** e ter **prazo**; mudar a senha fecha logo a quem já
  tinha entrado. Visto num Chrome à parte, no computador e em tamanho de telefone, com 4900 ficheiros; falta o uso real.
  Não mostra a data dos ficheiros, que o servidor não conhece. Instalar a migração `20270101220000_file_link_rules` antes do backend: sem
  ela nenhum link abre. Compatibilidade: as rotas antigas ficam; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Página dos utilizadores remotos no painel (`bindnet-frontend`) comparada com a proposta C e corrigida: largura toda, coluna do padrão com
  cor, quem é diferente a âmbar. Faltam os grupos de ficheiros, pastas, administrador e SSH, que o servidor ainda não oferece.
  Compatibilidade: só aspeto; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Link público de um ficheiro com página nova (`bindnet-backend`, proposta C): o ficheiro vê-se em cima (imagem, vídeo, som, PDF e texto) e a
  doca, em baixo, tem o nome, o orbe que descarrega e «Noutro separador». Um programa traz um aviso em vez de se abrir. Os ficheiros
  guardados no Bindnet, que só se podiam descarregar, também se veem. Ver não conta como descarga. Visto num Chrome à parte com ficheiros
  a sério; falta o uso real. A página das pastas muda a seguir (proposta D, aprovada).
  Compatibilidade: as rotas e o `curl` ficam como estavam; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Porta dentro da projeção (`bindnet-remote`): a Esc anula o arrasto, um ícone da primeira coluna pode ir a direito até à porta, e um
  pedido de ficheiros já vencido não volta a valer. Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Utilizadores remotos na janela do Windows (`bindnet-desktop`): gerem-se só no painel web, por decisão do utilizador. Permissões tem uma
  entrada que abre essa página, e a página de um nó diz quem entra a partir dele. A lista de senhas sai da janela; a pergunta a seguir ao
  emparelhamento fica e cria um utilizador. Visto com dados inventados. Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em
  `v1.0.1.0`.
- Porta de transferência dentro da projeção (`bindnet-remote`): um ficheiro arrastado dentro de um computador mostrado num monitor não
  tinha porta. Quem o mostra diz-lhe agora o que a sua grelha tem à volta desse monitor e o Windows mostrado abre essas portas, só para o
  rato de quem mostra. O que lá se larga fica nesse computador ou ele passa-o ao vizinho, mesmo sem acordo entre os dois. Quem mostra só
  o aceita se dele saiu um arrasto de fora da porta largado dentro dela. Se o vizinho não o receber, fica nas Transferências em vez
  de se perder, e outra referência largada entretanto já não tira a vez à anterior. Largar na porta serve; levar o botão premido para lá da borda ainda não.
  Testado com computadores simulados; falta o ensaio real. Compatibilidade: capacidade opcional `shown_ways` no `HELLO` e `CARRY` 9 e 10,
  só para quem a anuncia; com uma versão antiga fica como antes; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Largar na borda (`bindnet-remote`): uma faixa aberta sem arrasto impedia, durante 5 s, também um arrasto verdadeiro. Deixa de o impedir
  quando o sistema confirma o arrasto. Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Doca na projeção do Linux e no «Ver ecrã» (`bindnet-remote`, proposta C): os avisos sobem da base e a imagem encolhe em vez de ficar
  tapada; em projeção e em ecrã inteiro a doca esconde-se. Os avisos do «Ver ecrã» com várias pessoas, que não chegavam a aparecer, já se
  veem. Visto num Chrome e num GNOME à parte, com vídeo; falta o uso real. No Windows está em curso.
  Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Propostas do explorador público (`docs/propose/designer/explorador-publico`): três desenhos para quem abre um link de pasta ou de ficheiro.
  Só desenho. Compatibilidade: sem impacto; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Utilizadores remotos (`bindnet-backend`, `bindnet-migration`, `bindnet-frontend`, proposta C): em vez de senhas soltas, cada pessoa tem
  nome, PIN e/ou senha, de onde entra e o que pode fazer, com um acordo padrão ou um seu. Suspender, apagar ou dar menos acesso encerra
  logo o que ela tiver aberto; «Encerrar tudo» suspende todos em vez de desligar as senhas. As senhas que já havia passam a utilizadores
  sem se perder nada: ensaiado em bases descartáveis. O painel tem a página (Nós → Utilizadores); as janelas e o app ainda mostram a lista
  antiga, e ficheiros, pastas, administrador e SSH continuam por nó. Um PIN novo passa a ter 6 algarismos e uma senha nova 10 caracteres.
  Compatibilidade: quem pede prova o segredo como sempre e as rotas antigas continuam; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Hotspot na janela do Windows (`bindnet-desktop`): desligado, ou com a janela escondida, deixa de perguntar ao servidor; a senha revelada
  esconde-se ao sair da página. Visto com dados inventados. Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Propostas de desenho da projeção, do «Ver ecrã» e do UAC (`docs/propose/designer/projecao-e-ver-ecra`): três ideias novas com todas as
  cenas, no Linux, no Windows e no Mac. As três anteriores do UAC ficam guardadas como recusadas. O utilizador escolheu a C (doca).
  Só desenho; nada muda no programa. Compatibilidade: sem impacto; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Largar na borda no GNOME (`bindnet-desktop`): com a barra de cima ou uma doca, a faixa não cobria a porta toda, e um arrasto que
  entrasse por uma ponta não era recebido. Visto num GNOME à parte: a ponta de cima falhava e agora recebe. Não está provado que
  fosse a causa de todos os arrastos falhados; falta o uso real.
  Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Hotspot na janela do Linux (`bindnet-desktop`): desligado, o modo rápido deixa de perguntar ao servidor de 10 em 10 s; a senha revelada
  esconde-se ao sair da página. As páginas abrem com o GTK real; falta o uso real. O código QR aberto
  ainda não se fecha sozinho. Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Portas de um ficheiro que passa por um computador a caminho de outro (`bindnet-remote`): levado pelo rato de outro computador, o
  ficheiro saía pela borda certa mas a porta não se via. Quem leva o rato diz agora ao computador onde a referência está para onde ela
  pode seguir, com o nome de cada destino, e o Windows mostra essas portas; no Linux ainda não. Testado com computadores simulados;
  falta o ensaio real. Compatibilidade: capacidade opcional `ways` no `HELLO` e `CARRY` 8, só para quem a anuncia; com uma versão
  antiga fica como antes; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Clientes do hotspot na janela do Windows (`bindnet-desktop`, proposta D): o mesmo que no Linux, em página própria no completo, num
  separador de «Este computador» no compacto e numa linha no rápido. Um duplo clique em «Dar mais 1 hora» pede uma só vez; a senha e o
  código QR só se pedem a pedido e não vão para registos. Visto com dados inventados; falta o ensaio num hotspot verdadeiro.
  Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Ligar o UAC na projeção (`bindnet-remote`, ainda sem uso): o limite de três tentativas por minuto passa a poder guardar-se entre
  arranques, em vez de recomeçar com cada janela elevada. Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Responder ao UAC na projeção, fase 1 (`bindnet-remote`): chaves, apresentação assinada, cifra e código de 8 algarismos ao ligar, na
  parte pura de `bindnet-uac`. Nada a usa ainda: no programa tudo fica igual. Três testes de `p2p` que falhavam no Windows por contarem
  com o que só o Linux faz ficam certos. Compatibilidade: nada muda entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Marcas dos aparelhos em falta nos instaladores feitos num Windows (`scripts`): o site da IEEE recusava (418) a descarga do PowerShell e o
  guião escondia o erro. Descarrega-se agora com o `curl` do Windows, guarda-se por 7 dias, e uma falha diz porquê sem parar a compilação.
  Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Janela do Windows em três modos (`bindnet-desktop`, proposta D): rápido junto ao relógio, compacto e completo, com o mesmo orbe. Cada
  nó tem uma página com tudo o que é dele; um ficheiro, pasta ou pen abre-se ao carregar, com «Abrir pasta» ao lado. Não há ainda
  envio do micro nem tabela única de permissões, e o hotspot fica como estava. Vista com dados de ensaio; falta o uso real.
- Clientes do hotspot na janela do Linux (`bindnet-desktop`): ligados, ausentes e bloqueados, com perfil, cortar ou repor a
  internet, mudar o nome, dar mais tempo, bloquear, desbloquear e «Ligar um aparelho» com o código QR da rede. Novo «Desligar»,
  que tira o aparelho da rede sem o bloquear (`POST /api/hotspot/clients/{mac}/disconnect`, no painel e no `worker`); por cabo e
  no Windows sem Docker não é possível. Visto num GNOME isolado com dados inventados; falta o ensaio num hotspot verdadeiro.
  Compatibilidade: sem impacto no protocolo entre nós (rota e campos só do painel); `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Cópias que não chegavam aos outros nós (`bindnet-remote`): só seguiam ao passar o rato pela borda ou com um ecrã aberto. Agora cada
  texto, imagem ou ficheiro copiado (até 32 MiB) segue logo para todos os nós ligados com a área de transferência partilhada, nos dois
  sentidos. O que um gestor de senhas marca como secreto não segue sozinho, e o registo passa a dizer o que seguiu e para quantos nós.
  Testado só com a área de transferência simulada; falta o ensaio nos três computadores.
  Compatibilidade: campo opcional `shares_copies` no `HELLO`; com um nó antigo fica como antes; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Janela do Linux refeita (`bindnet-desktop`, proposta D): três modos de ver (rápido, compacto e completo), sempre com o orbe; um
  toque no ícone mostra ou esconde a janela; «Não incomodar»; cada nó com a sua página e as permissões no próprio sítio; um quadro de
  quem pode o quê; carregar num ficheiro, pasta ou pen abre-o, e «Abrir pasta» leva ao sítio. Nenhuma função saiu. Visto num GNOME
  isolado com dados inventados; falta na sessão real. No Windows, a janela nova vem a seguir; até lá só muda o ícone.
  Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Controlo que se perdia ao arrancar o outro computador (`bindnet-remote`): ele ainda não estava pronto quando abria os canais, e a
  apresentação «não me deixo controlar», atrasada num deles, chegava depois da boa e ficava a valer. A nova segue agora por todos os
  canais, e é sempre a última palavra. Basta atualizar o computador que deixava de ser controlado. Falta confirmar em máquinas reais.
  Compatibilidade: a mesma mensagem, repetida por canal; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Instalar no Windows sem perder o controlo à distância (`bindnet-desktop`, `bindnet-remote`): o agente era fechado no início e só
  voltava no fim, com 22 s de corte medidos. Passa a ficar a correr sozinho durante a troca, com os últimos acordos, e sai quando o
  novo arranca. Vale a partir da atualização seguinte à que o instala. Falta medir numa instalação real. O cartão de um ficheiro
  arrastado deixa de sumir no GNOME sobre uma projeção em ecrã inteiro (por confirmar). Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Arrastar uma janela para o monitor que mostra outro computador (`bindnet-remote`, `bindnet-desktop`): passa para esse computador em
  vez de ficar por cima da projeção. Num monitor sem projeção é só o sistema a mudá-la. Escape desiste. Falta confirmar em máquinas
  reais. Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Página de um nó redesenhada (`bindnet-frontend`): topo com os dois lados, o tempo de resposta e os canais; separadores
  Resumo, Acordo, Serviços e Ligação; acordo em duas colunas, «O que eu faço lá» e «O que ele faz aqui»; serviços com
  pesquisa e favoritos (guardados no navegador). Só o painel muda. `MIN_COMPATIBLE` mantém-se.
- Levar um ficheiro pelas portas até ao monitor que mostra outro computador (`bindnet-remote`): ao largar na imagem, segue direto
  para as Transferências dele, sem um segundo arrasto que falhava se o rato mexesse. Passar por um computador vizinho com o botão
  premido já não perde o ficheiro: a referência segue até ao seguinte. O registo diz onde cada travessia acabou e se o destino a
  aceitou. Falta confirmar em máquinas reais. Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Nomes `*.local.com` de outro nó (`bindnet-backend`): com um túnel por serviço, `loja.local.com` não nascia e `app.loja` ficava
  `app.local.com`. O nome sai agora da zona do nó, e os errados desaparecem sozinhos. `MIN_COMPATIBLE` mantém-se.
- UAC (`bindnet-desktop`, `bindnet-remote`): quem autorizava um computador ficava a pensar que já podia aprovar dentro da projeção. Os
  textos dizem agora que só vale com o rato pela borda do ecrã; na projeção só se aborta. Só textos; `MIN_COMPATIBLE` mantém-se.
- Serviços de outro Bindnet com o nome local (`bindnet-backend`, `bindnet-desktop`, `bindnet-worker`): num computador com outro domínio base, o nome
  nascia com esse domínio, e no Windows a regra do DNS recusava-o. Passa a ser sempre `<nome>.local.com`, com uma regra por
  nome no Windows e no Linux, e o registo do backend diz porque algum falta. Num computador com outro domínio base, os nomes `<nome>.<domínio base>` deixam de ser criados. Falta confirmar no Windows.
  Compatibilidade: só quem recebe muda; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Projetar neste monitor, no Windows (`bindnet-remote`): abria uma janela do navegador e só passava a ecrã inteiro com um clique.
  Passa a abrir uma janela própria que ocupa logo o monitor escolhido, com imagem, som, rato e teclado. Medido num Windows real:
  a imagem chega ao monitor em 17 a 19 ms em vez de 22 a 26 ms, com cerca de um sétimo do processador. Se a placa gráfica não
  servir, abre o navegador como antes. Falta: largar ficheiros nela. Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Instalador do Windows: `windows-payload.ps1` usa o `tar` do próprio Windows, para funcionar também a partir de um Git Bash. Falta
  confirmar num Windows. Compatibilidade: só a compilação.
- Propostas de desenho arrumadas: uma pasta por ecrã e, lá dentro, uma por proposta, com data, hora, letra e uma ficha (propósito, base, o que
  muda, estado e decisão). `new.py` começa uma a partir de outra, sem a mudar. Novas: explorador F (junta a D e a E, com as páginas do
  link público de uma pasta e de um ficheiro) e três para o pedido UAC e o ecrã bloqueado na projeção. Só desenho: o programa não muda.
- Desenho: toda a alteração de um ecrã começa por 1 a 3 propostas em `docs/propose/designer/`, e o utilizador escolhe. As
  primeiras quatro são da página de um nó (a D junta partes das outras três). Só documentação; a página verdadeira ainda não mudou.
- Ícone da bandeja (`bindnet-desktop`): o menu já não é refeito de 5 em 5 segundos; só muda a linha que mudou e, no Windows,
  nunca com o menu aberto. Confirmado num Windows real: fica aberto mais de 30 s. Compatibilidade: só local.
- Projeção (`bindnet-remote`): o aviso de UAC diz em que computador se responde. Só texto local; `MIN_COMPATIBLE` mantém-se.
- Windows (`bindnet-backend`, `bindnet-desktop`): a procura dos sites lia o registo de acessos do nginx inteiro (320 MB medidos)
  de cada vez, gastava memória e deixava o mapa em «A carregar…». Salta agora registos, temporários e ficheiros acima de 1 MB;
  os registos do nginx aparam-se aos 10 MB, guardando o último 1 MB. O DNS (`bindnet-worker`) deixa também de ler registos como configuração: o texto
  de um pedido de fora podia criar um nome local. O mapa (`bindnet-frontend`) já não espera pelos sites.
  Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Projeção (`bindnet-remote`): o aviso de um UAC no outro computador passou a uma faixa ao cimo, que não tapa a imagem, com
  «Abortar pedido» (recusa, nunca aprova; só com este computador autorizado nesse Windows) e «Encerrar projeção». Falta vê-lo
  num Windows real. Compatibilidade: campo `uac_refusals` opcional; com um Windows antigo não há «Abortar pedido».
  `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Painel (`bindnet-frontend`): um separador sempre à vista nunca avisava que havia versão nova, e continuava com falhas já
  corrigidas (arrastar um ecrã na grelha abria o «Enviar para»). Verifica agora de minuto a minuto. Compatibilidade: só local;
  `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Pen ou disco partilhado, visto num Windows (`bindnet-desktop`): aparecia como disco local, com «Formatar». A ordem nunca teve
  caminho até ao dono, mas a opção não devia existir: passa a unidade de rede. Uma unidade
  de outro computador toca o som do sistema ao chegar e ao sair, e no Windows ejeta-se pelo menu do Explorador, sem abrir o
  Bindnet (no Linux já se podia). Num Windows real, `format` responde que não formata uma unidade de rede; o menu está por ver.
  Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Endereços dos nomes locais no Windows (`bindnet-worker`, `bindnet-backend`): cada nome tinha o seu `127.0.0.N`, e num Windows
  real ligar a qualquer um que não fosse `127.0.0.1` demorava 1 a 3 s; o Edge desistia e nenhum serviço de outro Bindnet abria.
  No Windows passa a ser sempre `127.0.0.1`. Linux sem mudança. Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Painel (`bindnet-backend`): deixa de aceitar ordens que outro site mande pelo navegador de quem tem sessão, mesmo de outro
  `*.local.com`. Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Serviços de outro Bindnet com o nome local (`bindnet-backend`, `bindnet-frontend`, `bindnet-migration`): `kaxafirme.local.com`
  só abria no próprio computador; num emparelhado existia apenas `kaxafirme.<zona>.bnet.com`. Os serviços de quem
  partilha «todos os meus serviços locais» abrem agora também como `*.local.com`, sozinhos, e dá para desligar no cartão; aos
  outros, quem recebe escolhe um a um. Um site daquele computador ganha sempre, e um nome igual em dois nós só abre se for
  escolhido. Compatibilidade: o `status` leva `offerLocal`; um nó antigo ignora-o, e de um dono antigo só há os escolhidos;
  migrações `20270101170000_mesh_local_names` e `20270101190000_mesh_local_names_auto`; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Emparelhar pelo ID através da malha (`bindnet-backend`): cada pedido esperava 20 s pela ligação direta antes de usar os nós
  conhecidos, 26 s ao todo. Passa a usá-los logo, cerca de 6 s, e continua a tentar a direta por trás. Os endereços falsos da
  rede pública deixam de gastar as tentativas de quem a malha apresentou. Medido em ensaio; por confirmar entre computadores
  reais. Compatibilidade: nada muda no que passa entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Projeção de um Windows que ficava preta ao fim de algum tempo (`bindnet-remote`): cada mudança de qualidade abria outro
  codificador da placa gráfica sem desligar o anterior. Mediram-se 68 MB por abertura, e às 100 o Windows já não deixava captar
  («O parâmetro está incorreto»). Agora desliga-se ao fechar, e fechar a última
  captura já não pode derrubar o programa. Compatibilidade: só local, no Windows que mostra o ecrã;
  `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Emparelhamento (`bindnet-backend`, `bindnet-frontend`, `bindnet-desktop`, `bindnet-android`): os dois lados veem por que
  caminho se encontraram (rede local, VPN, gateway, internet direta, malha…), quanto demorou e o que mais se tentou, com o
  resultado e o tempo de cada um. Aparece na procura, ao aceitar, ao comparar o código e no emparelhamento, e fica no diário.
  Nunca mostra endereços. Por confirmar entre duas redes reais. Compatibilidade: campo opcional `way` no pedido, que um nó
  antigo ignora; de um nó antigo vê-se só o caminho por onde o pedido chegou; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Rato durante um UAC ou o ecrã bloqueado do Windows (`bindnet-remote`): ficava lento, dava saltos ou parava. Sem o acesso ao UAC,
  cada movimento era recusado pelo Windows e, à saída, o cursor podia saltar para o canto; pela borda, o rato entrava e era
  devolvido a cada segundo. Agora esses movimentos não se dão e a borda fica fechada até ao fim. Com o acesso ligado, o ajudante
  move o cursor sem a aceleração do Windows, como nas outras janelas, e quem controla junta os movimentos a 12 ms, para não encher
  a fila do ajudante. Compatibilidade: nenhuma mensagem nova, e a borda só fica
  fechada se o Windows tiver esta versão; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- «Projetar neste monitor» no GNOME (`bindnet-desktop`): a tecla Super mostrava a vista geral também no monitor que projeta outro
  computador. Esse monitor continua agora a mostrar só a projeção, salvo se for o principal. A extensão nova só entra em vigor
  depois de terminar e voltar a iniciar a sessão. Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- UAC e ecrã bloqueado na projeção (`bindnet-remote`): o Windows não os deixa ir na imagem, e quem só via o ecrã não sabia que
  havia uma autorização à espera. Agora aparece um aviso sobre a imagem, no visor de Linux e no navegador, até ser respondida
  no próprio computador. Compatibilidade: campo opcional `unseen`, só para quem diz `shows_unseen`; os dois lados precisam desta
  versão para o aviso aparecer; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- «Projetar neste monitor» no Linux (`bindnet-remote`): mudar a ordem na grelha reposiciona os monitores, e o GNOME levava a
  janela do outro computador para o ecrã errado. Agora volta ao monitor escolhido. Compatibilidade: só local;
  `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Expor um serviço na malha (`bindnet-backend`): um site desligado que declarasse `*.nome` impedia de expor o site ativo desse
  mesmo nome. Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Partilhar todos os serviços locais com um só Bindnet (`bindnet-backend`, `bindnet-worker`, `bindnet-frontend`,
  `bindnet-migration`): em «O que lhe ofereço», por baixo de «Todos», há agora «Também todos os meus serviços locais». Cada
  `*.local.com` fica acessível a esse nó como `<nome>.<zona da malha>`, sem aparecer aos outros. O painel, a gestão do nginx e
  os projetos em desenvolvimento ficam de fora. Exige a migração `20270101150000_mesh_offer_local` e o `dns-provider` novo.
  Compatibilidade: nada muda entre nós, o outro lado pode ter uma versão antiga; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Encontrar outro Bindnet (`bindnet-backend`): um computador cuja rede deita fora o UDP para a porta 53 nunca sabia o feitio
  do seu NAT e por isso nunca varria portas. Passa a comparar com um segundo endereço do mesmo fornecedor de STUN e volta a
  ver de 5 em 5 minutos enquanto não o vir estável. Por confirmar entre as duas redes reais. Compatibilidade: só local;
  `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- UAC e ecrã bloqueado no Windows (`bindnet-remote`): o rato de outro computador já não fica preso. Ia para casa uma vez, mas
  voltava a entrar logo a seguir num ecrã que recusa tudo. Agora a entrada é recusada enquanto durar, também com vários a
  controlar, e a borda de quem controla fecha por instantes; quando o pedido sai, volta tudo. Para **responder** ao UAC à
  distância continua a ser preciso autorizar nesse Windows. Os testes do agente passam a compilar no Windows.
  Compatibilidade: segundo byte opcional em `BLOCKED`, que um nó antigo ignora; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Grelha de ecrãs (`bindnet-remote`, `bindnet-desktop`, `bindnet-frontend`): o rato segue a ordem da grelha mesmo quando há um
  nó entre dois monitores encostados, e um monitor que mostra um nó conta na célula dele. Arrastar um ecrã na grelha já não
  abre as portas de transferência, aplica-se ao largar e funciona também nos ecrãs projetados. As portas só aparecem no
  monitor e no lado onde há vizinho. Quem controla de fora só anda nos ecrãs que tem no seu mapa. Cada estado tem o seu
  aspeto. No GNOME, com um nó no meio, os dois monitores ficam na diagonal nas definições de ecrã. Por confirmar numa sessão
  real, no Windows e no macOS. Compatibilidade: nada muda entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Grelha de ecrãs, correções da revisão (`bindnet-remote`): com UAC ou bloqueio no nó do meio passa-se na mesma para o outro
  monitor; o que se larga numa porta vai para o vizinho desse monitor; a cerca já não prende o rato nem muda com um gesto
  recusado; o Windows dá por um monitor ligado ou retirado. O tamanho anunciado deixa de fora o monitor que mostra outro nó.
  Compatibilidade: nada muda no formato; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Som de outro nó (`bindnet-remote`): sem GStreamer, ou sem placa de som, tentava arrancar a cada 5 ms e enchia o registo.
  Espera agora 30 s entre tentativas. Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- A página Definições do programa (`bindnet-desktop`) volta a abrir: lia um campo das unidades que já não existe. Compatibilidade:
  só local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Encontrar outro Bindnet sem gateway (`bindnet-backend`): liga também quando um dos dois está atrás do NAT simétrico de
  uma operadora, que era o que fazia falhar todas as tentativas; basta o outro lado ter esta versão. Nova procura pelos nós
  conhecidos (A→B→C→D), que leva a ligação cifrada se a direta não der. Um par que mude de endereço volta a ser encontrado
  sozinho pelo ID. Por confirmar entre duas redes reais. Compatibilidade: rota assinada nova (`/via`), que um nó antigo
  recusa sem consequências; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Controlar o Windows com o ecrã **bloqueado** e no pedido de administrador (`bindnet-remote`, `bindnet-desktop`), pela
  borda. Autoriza-se uma vez em cada Windows, num botão do programa, comparando a impressão dos dois computadores; já não é
  preciso a linha de comandos. Desligado por omissão. Um nó que só vê, ou trancado pelo PIN, já não consegue enviar gestos
  assinados. Não dá imagem do ecrã bloqueado nem serve antes do primeiro início de sessão. Nunca correu num Windows.
  Compatibilidade: `signs_lock` e `uac_key` são opcionais; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Partilhar um disco inteiro, uma pen ou um disco externo (`bindnet-desktop`), desde que não seja o do sistema, que se
  reconhece pelo próprio sistema. As pens e discos externos montam-se e saem sozinhos entre os nós, também quando a
  ligação cai e volta. Corrige a oferta, que nunca dizia ao outro nó que era uma unidade: por isso a montagem automática
  nunca tinha funcionado. Por confirmar num Windows real.
- Permissões de cada acordo, item a item e em árvore (`bindnet-backend`, `bindnet-frontend`, `bindnet-desktop`,
  `bindnet-android`, `bindnet-migration`): ficheiros, pastas, unidades, controle e ecrã; no celular também o hotspot e o
  «Encontrar pelo ID». Migração nova `20270101090000_mesh_permissions`. Compatibilidade: campos opcionais, rotas e tabela
  novas; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Consumo do PostgreSQL (`bindnet-backend`): saber se uma categoria de conteúdo tem domínios passa a usar o índice. A cada 30 s
  lia a tabela inteira (3 milhões de linhas, 2,1 s); agora 3,5 ms. Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em
  `v1.0.1.0`.
- Controlar também **dentro** das janelas de administrador do Windows (`bindnet-uac`), pela borda, com rato e teclado
  inteiro. Desligado por omissão: autoriza-se em cada Windows com `bindnet-uac enable-windows <chave>`, à parte do UAC.
  Gestos assinados; nada fica premido se a ligação cair. Nunca correu num Windows. Compatibilidade: capacidade nova
  (`signs_windows`), ignorada pelos nós antigos; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Programa aberto como administrador no Windows (`bindnet-remote`): já não manda o rato para casa nem bloqueia os
  cliques; clica-se noutra janela e tudo volta a responder. A janela de administrador continua a só aceitar o rato e o
  teclado do próprio computador. No UAC e no bloqueio nada muda. Por confirmar num Windows real. Compatibilidade: só
  local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Procura por ID que não encontrava o outro (`bindnet-backend`): o anúncio vai para mais nós da rede pública, porque
  muitos o aceitam sem o guardar, e os endereços que alguns nós inventam já não contam nem ocupam lugares. As mensagens
  dizem quando o outro ainda não se anunciou, quando está na mesma rede e quando é a rede que não deixa ligar. Os dois
  lados precisam desta versão; por confirmar entre duas redes reais. Compatibilidade: chaves e apresentação iguais;
  `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Procura por ID (`bindnet-backend`, `bindnet-frontend`): cada passo fica no registo (IP só com dois octetos) e na
  janela de espera; a mensagem final diz o último passo; volta a bater mais cedo nos mesmos endereços.
- «Este telefone pode ligar o Encontrar pelo ID» (`bindnet-backend`, `bindnet-android`, `bindnet-migration`): permissão
  por celular, desligada por omissão, só pela ligação direta e com auditoria. Migração nova
  `20261231120000_mesh_mobile_find_by_id`. Compatibilidade: rota e tabela novas; `MIN_COMPATIBLE` em `v1.0.1.0`.
- «Encontrar pelo ID pela internet» (`bindnet-desktop`, `bindnet-frontend`): o interruptor passa a estar na janela do
  programa (Linux e Windows) e no pedido de emparelhamento. Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em
  `v1.0.1.0`.
- UAC no Windows (`bindnet-remote`): um gesto recusado durante o ecrã seguro (UAC, bloqueio) já não tira o Windows da
  grelha dos outros nós; quando o ecrã sai, volta-se a entrar sem reiniciar o agente. Por confirmar num Windows real.
  Compatibilidade: o protocolo não muda; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Procura por ID fora da rede local (`bindnet-backend`, `bindnet-frontend`): pela rede pública (DHT), desligada por
  omissão, tem de estar ligada nos dois lados; o outro continua a ter de aceitar. Por ensaiar entre redes diferentes.
  Desenho em `docs/SoT/find-by-id.md`. Compatibilidade: capacidade nova; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Controlo do UAC do Windows (`bindnet-remote`, `bindnet-desktop`): desligado por omissão; liga-se em cada Windows
  com `bindnet-uac enable <chave>` e autorização de administrador; só rato, Enter, Escape e Tab, com o ecrã à vista.
  Desenho em `docs/SoT/uac-control.md`. Por ensaiar em Windows. Compatibilidade: nós antigos ignoram as mensagens
  novas; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Gate do Windows (`bindnet-remote`): o arrasto que volta mostra a porta laranja de regresso, e o cancelamento que
  apanha o ficheiro repete-se quando o primeiro não faz efeito. Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se
  em `v1.0.1.0`.
- Regresso pela borda (`bindnet-remote`): a porta mostra-o como regresso também quando o ficheiro é do outro
  computador, e largar na pasta de origem já não cria uma cópia (os ficheiros da própria pessoa podem ser movidos,
  como num arrasto normal). Compatibilidade: o protocolo não muda; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- «Instalar localmente» no Windows (`bindnet-backend`, `bindnet-desktop`, `bindnet-frontend`): o Bindnet pede
  confirmação e o Windows autorização de administrador. Exige o instalador novo. Compatibilidade: rota nova
  `GET /api/mesh/ca/known/{sha256}`; nada muda entre nós.
- Zona de largar do Windows refeita (`bindnet-remote`): nasce já registada quando o círculo «Enviar para» aparece e só
  sai com ele. Se o arrasto não entrar nela, o rato fica na borda até se soltar o botão. Compatibilidade: o protocolo
  não muda; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Porta do Windows que deixava de receber ficheiros (`bindnet-remote`): quando não se abria a zona de largar, ela
  ficava marcada como aberta e não voltava a ser pedida. Compatibilidade: só local; `MIN_COMPATIBLE` mantém-se em
  `v1.0.1.0`.
- Consulta de bloqueios 2 a 4 vezes mais rápida (`bindnet-worker`) e pacotes mais pequenos (`bindnet-desktop`,
  `bindnet-migration`, pacote de Windows). O pacote de Windows ainda não foi ensaiado numa instalação limpa.
  Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Trazer ficheiros do Windows com o rato daqui (`bindnet-remote`): o computador que controla aceita o arrasto se se
  vinha a arrastar em direção à porta, mesmo que o seu cálculo ainda não tenha passado a borda (o Windows acelera o
  movimento). Antes recusava o que o outro já tinha apanhado. Compatibilidade: só quem controla muda;
  `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Arrastar ficheiros no Windows (`bindnet-remote`): o círculo da porta passa a receber o arrasto; a faixa só aparece
  depois de registada como destino, volta a mostrar-se se nada entrar e espera mais antes de desistir; o clique que
  retoma o arrasto traz primeiro a janela própria para debaixo do ponteiro. Compatibilidade: o protocolo não muda;
  `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Arrastar pela borda (`bindnet-remote`): uma janela retomada no computador controlado volta outra vez; cada travessia
  leva número e tempo no registo, e cada recusa (faixa, clique que recomeça o arrasto, retoma, tamanho, contagem,
  leitura, disco, itens ignorados) diz o motivo, sem nomes. Falta provar porque o Windows por vezes não entrega o
  arrasto à faixa. Compatibilidade: o protocolo não muda; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Painel de testes com a matriz das travessias entre Android, Linux e Windows (`docs/SoT/edge-crossing.md`). Sem
  impacto no protocolo; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- A trazer algo de outro computador, basta outra vez um empurrão curto para voltar (`bindnet-remote`): a folga nova da
  borda só vale com o botão solto. Compatibilidade: só quem controla muda; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- O que se leva pela borda volta com o rato (`bindnet-remote`, `bindnet-desktop`): voltar sem largar mantém ficheiros ou
  janela no ponteiro, e só ao largar se decide; a porta do regresso é diferente. No Windows, a faixa que apanha o arrasto
  torna a perguntar e regista o que estava por baixo quando falha.
  Compatibilidade: mesmas molduras e uma capacidade nova (`window_resumes`), que um par antigo ignora.
  `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Painel de testes no painel web (Sistema > Testes), ferramenta interna desligada por omissão (`BINDNET_TESTBOARD=on`):
  lista o que há para experimentar, regista o resultado de cada teste com texto e anexos, e exporta em Markdown ou zip.
  Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- O rato já não vai e volta sozinho na borda (`bindnet-remote`): dentro de outro computador, voltar pede um pequeno
  empurrão (24 px), como já pedia no telemóvel.
  Compatibilidade: só quem controla muda; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Privacidade das capturas (`bindnet-remote`): uma imagem copiada só segue sozinha para uma janela «Ver ecrã» em uso
  (com o foco, ou há menos de 60 s), e o vigia da área de transferência só corre com uma sessão de ecrã.
  Compatibilidade: só muda quando este computador envia; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- O aviso «A ligação caiu» da projeção passa para o centro do ecrã, com o fundo escurecido, a contagem em destaque e
  um botão claro (`bindnet-remote`: visor nativo e página). O registo do agente passa a dizer porque o rato voltou e
  porque uma travessia de ficheiros não aconteceu.
  Compatibilidade: só interface e registo; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Hotspot sem base de dados (`bindnet-backend`, `bindnet-worker`), terceira parte da saída do PostgreSQL, ligada por
  `BINDNET_EMBEDDED_STORE=on`: o `backend` publica a configuração num volume que o `hotspot` só lê. Desligado, o
  `hotspot` continua a ler a base. Compatibilidade: só dentro do computador; `MIN_COMPATIBLE` mantém-se.
- Capturas de ecrã chegam aos outros nós (`bindnet-remote`): durante uma sessão de ecrã, o agente repara em cada
  imagem nova na área de transferência, seja qual for a ferramenta (nativa, Flameshot…), e envia-a logo, sem
  depender de passar a borda ou de mudar o foco.
  Compatibilidade: mesmas molduras; quem vê passa a aceitar sem a pedir a imagem do nó cujo ecrã tem aberto, e um
  par antigo recusa-a sem mais efeito. `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Na projeção, Print Screen, a tecla Windows/Super, Alt+Tab e outros atalhos vão para a origem (`bindnet-remote`:
  GNOME e Windows). Sai-se como antes: Esc 3 s, Alt+F4 ou fechar a janela, «Desfazer espelho».
  Compatibilidade: só quem mostra muda, com as teclas de sempre (`KEY`); `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Base embutida no `backend`, primeira parte da saída do PostgreSQL (`bindnet-backend`): SQLite sem cgo, com
  importação verificada e volta atrás. Só a área da rede interna (SNX) está convertida, e fica **desligada** até
  `BINDNET_EMBEDDED_STORE=on`. As cópias de segurança mantêm o formato nos dois casos.
  Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Listas de bloqueio em ficheiro (`bindnet-backend`, `bindnet-worker`, `bindnet-desktop`), segunda parte da saída do
  PostgreSQL, ligada pelo mesmo interruptor (`BINDNET_EMBEDDED_STORE=on`): um ficheiro compacto por categoria no
  volume novo `dns_blocklists`, lido para a memória pelo DNS. Desligado, nada muda.
  Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Restaurar uma cópia de segurança volta a funcionar (`bindnet-backend`): falhava desde que existe a escolha por nó
  para retomar uma sessão, que não estava na lista das cópias; passa a entrar nelas.
  Compatibilidade: só a cópia local; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- «Projetar neste monitor» num computador com um só ecrã (`bindnet-remote`, `bindnet-desktop`, painel web): deixa
  de estar bloqueado. Sai-se mantendo Esc premida 3 s (dito ao abrir), fechando a janela, por «Desfazer espelho»,
  ou acabando o acordo; enquanto o único ecrã está coberto, nenhuma borda leva o rato a outro computador. Com a ligação caída há mais de
  10 s aparece a contagem de 5 minutos com «Encerrar agora»; voltando a ligação, a imagem retoma. Fechar a janela
  projetada passa a devolver sempre o monitor. No computador cujo ecrã é mostrado, a bandeja (Linux e Windows) lista
  essa projeção em «A projetar para», com «Encerrar projeção», que para só a projeção e não revoga o acordo.
  Compatibilidade: campos `hint` e `countdown` do `VIEW_INFO` só entre o agente e a sua própria janela; o pedido de
  imagem ganha o campo opcional `projected`, que um par antigo ignora (a bandeja desse par não o lista, e um par
  antigo que projete não o envia); `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Depois de «Parar», completo ou parcial (`bindnet-desktop`: Linux, Windows, bandeja e painel local): com só o
  hotspot a correr ao mínimo e a rede dele confirmadamente desligada o Bindnet passa a mostrar-se «Parado»; sem
  essa confirmação fica «em parte», com «Iniciar» e «Parar»; o controlo remoto e o
  hotspot parados ganham linha e botão próprios, e o diálogo «Parar o Bindnet?» troca «parar» por «iniciar» no
  que já está parado. «Iniciar» volta a ligar o hotspot que «Parar tudo» desligou, e voltar a iniciar o controlo
  remoto pede os acordos logo. Compatibilidade: só o programa do computador; `MIN_COMPATIBLE` mantém-se.
- «Desfazer espelho de janelas» (`bindnet-desktop` e `bindnet-remote`): item na bandeja e botão no início da janela
  nativa e do painel local. Quem tem a janela volta a tê-la, quem a mostra fecha o visor, o que ia a atravessar cai
  e o rato volta a casa. A janela também volta sozinha quando o outro lado recusa o visor, não o abre em 10 s (eram
  20 s) ou a captura acaba.
- Atravessar para um computador Linux (`bindnet-remote`): o GNOME só ficava a saber-se capaz de mostrar a referência
  depois de o rato dele bater numa borda; até lá recusava-se o esqueleto de janela («extensão do GNOME antiga?») e
  a volta dos ficheiros. Passa a perguntar-se assim que a extensão liga. A origem do arrasto deixa de rebentar sem o
  `python3-gi-cairo`.
- Proporção do visor de uma janela (`bindnet-remote`): a origem passa a dizer o tamanho da janela e o visor (GTK e
  navegador) abre e mantém-se nessa proporção, também depois de redimensionado.
  Compatibilidade dos três: sem moldura nem campo novo (`VIEW_STOP` e `width`/`height` do `VIEW_INFO` já existiam);
  `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Área de transferência em cadeia (`bindnet-remote`): com A a usar B e B a ver o ecrã de C, o que se copia em C
  (texto, imagem, ficheiros) passa a chegar a A quando o ponteiro sai de B, e o que A leva para B segue para C.
  Um pedido passa a valer 30 s (eram 5 s no texto e 10 s em ficheiros e imagem).
  Uma resposta atrasada nunca passa por cima de uma cópia mais nova de quem a pediu.
  Compatibilidade: sem moldura nem campo novo; basta B ter a correção (com A antigo, uma resposta lenta chega no
  pedido seguinte); `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Latência em redes estreitas (`bindnet-remote`): a 6 Mbit/s a imagem fazia mais fila no router do
  que o aceite (p95 de 8,8 ms, agora 7,2 ms na rede de papel dos testes). O corte da janela
  passa a ser em pacotes inteiros e o passo deixa de dobrar perto do último corte. Numa grelha
  de 216 redes limpas, as que passam de 8 ms descem de 27 para 15 e a pior de 25,6 para 10,4 ms,
  sem perder débito; na bancada com o quinn, imagem, som e gestos ficam iguais dentro do ruído.
  Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Diagnóstico (`bindnet-remote`): uma apresentação de outro nó que se perde (não se leu, ou o
  nó é desconhecido) passa a ficar registada no `agent.log`, em vez de ser ignorada em silêncio.
  A compilação em Docker passa a fazer Linux e Windows em paralelo (macOS continua em série).
  Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- Captura de ecrã no Windows (`bindnet-remote`): quando a captura morria com um erro fatal
  diferente de DEVICE_REMOVED/DEVICE_RESET/DEVICE_HUNG (que já se recuperam sozinhos desde a
  correção anterior), `share_source()` ficava presa de propósito num `std::future::pending()`
  em vez de largar o seu lado do canal — por isso `runner::run()` nunca via `media.recv()`
  devolver `None`, guardava um `Arc<Cast>` forte para sempre e a "Cast" ficava viva-mas-morta:
  fechar e reabrir "Ver ecrã" com os mesmos parâmetros juntava-se à mesma captura morta em vez
  de abrir uma nova, presa sem imagem até reiniciar o `bindnet-remote` inteiro. Agora essa
  função larga mesmo o canal nesse caso, deixando `runner::run()` limpar a `Cast` e um pedido
  novo abrir uma captura nova de facto. Compatibilidade: ciclo de vida interno da captura deste
  processo, sem tocar em `src/wire`/`src/tunnel`/`src/bulk`; `MIN_COMPATIBLE` mantém-se em
  `v1.0.1.0`.
- Atalho na bandeja do `bindnet-desktop` para silenciar, durante uma projeção ativa, o som
  **enviado** a quem está a ver o ecrã deste computador — sem mexer no volume do sistema nem no
  que a pessoa ouve aqui (reutiliza o campo `Sound.Enabled`/rota `/remote-control/sound` já
  existentes). Só aparece com uma projeção em curso e num Bindnet que já suporte som partilhado.
  Compatibilidade: sem rota nem campo novo; `MIN_COMPATIBLE` mantém-se.
- Gates de ficheiros/janelas e navegação do rato durante uma projeção: um monitor "a projetar"
  (`bindnet-remote`, "Projetar neste monitor") era ignorado pela grelha de KVM — a margem de
  arrastar ficheiros/janelas ativava do lado errado e um arrasto não chegava ao nó projetado;
  a navegação do rato ao sair desse monitor também seguia a grelha normal, nunca o nó
  projetado. `Pilot` ganha `projected` (célula do monitor → nó), consultado primeiro em
  `neighbours()`/`borders()` (gates de ficheiros/janelas) e em `leave_home()` (saída real do
  rato): a projeção ganha sempre a um vizinho real de KVM na mesma direção, em qualquer lado do
  monitor projetado. Fora do caso de projeção, nada muda (testado). Compatibilidade: lógica
  local de qual nó fica em cada borda, nada no protocolo entre nós; `MIN_COMPATIBLE` mantém-se.
- Largar pastas na janela de ecrã externo/projeção: quem recebe uma sessão de "ecrã externo" já podia arrastar
  ficheiros avulsos para a janela, mas uma pasta inteira era recusada de propósito. Agora a página percorre a
  pasta (recursivo, até 20 ficheiros no total, 128 MB cada) e manda cada ficheiro com o caminho relativo dentro
  dela; do outro lado, ao aceitar cada ficheiro na caixa de entrada, a pasta de origem volta a criar-se dentro das
  Transferências (`bindnet-desktop`), em vez de tudo cair solto lá dentro. Compatibilidade: campo `name` de sempre
  do protocolo entre nós, sem campo novo na moldura - só pastas sanitizadas (sem `..`/absolutos) juntas por `/`; um
  nó mais antigo, dos dois lados, continua a funcionar como antes (ver `docs/SoT/compatibility.md`).
  `MIN_COMPATIBLE` mantém-se.
- Migração da base de dados, Fase 0 (ganha já, sem trocar de motor): amostragem do hotspot com uma transação por ciclo em vez de uma confirmação avulsa por dispositivo por segundo; rotas de descoberta (`dns-provider`) só gravadas no Postgres quando mudam, com um reforço a cada 60s; `.env` do `dns-provider` reduzido ao que ele lê de verdade, tirando segredos de outros serviços que lá não faziam falta. Compatibilidade: persistência local, nunca o protocolo entre nós; `MIN_COMPATIBLE` mantém-se.
- Rasto auditável: a retenção automática das cópias de segurança (`backup_pruned`) passa a registar quando apaga cópias antigas — o restauro já estava coberto (via `audit.Record` já existente); não há remoção manual no painel hoje, só a automática. Compatibilidade: só o rasto interno deste computador; `MIN_COMPATIBLE` mantém-se.
- Rasto auditável: controle remoto, ecrã externo e câmara/micro do telefone passam a registar (acordo mudado, senha/PIN confirmado ou falhado, início e fim de sessão em uso) — era o maior buraco (nenhum registo ali). Nunca o que se fez na sessão (rato, teclado, imagem, som). Compatibilidade: só o rasto interno deste computador; `MIN_COMPATIBLE` mantém-se.
- Medição do atraso do som isolada do resto (bancada sintética, sem hardware nem rede): o processamento Opus é desprezível (p95 0,31 ms); confirma que o atraso sentido vem da moldura de 5 ms e da rede. Nada mudou no comportamento. Compatibilidade: só código de teste; `MIN_COMPATIBLE` mantém-se.
- Mapa completo da malha, no celular: ver o mapa deixa de estar sempre preso a "Tudo o que este computador resolve" — passa a ter interruptor próprio no painel (ficha do celular), com quem já tinha "Tudo" a continuar a ver sem mexer em nada. O painel também diz, no texto de "Tudo", que isso também dá o mapa por omissão. Compatibilidade: coluna nova `offer_mesh` em `mesh_pairings`, opcional (NULL segue o comportamento anterior); sem campo novo em nenhuma mensagem entre nós; `MIN_COMPATIBLE` mantém-se.
- Conector Telnet para o router Huawei de casa (fase 2 do router do cliente): lista clientes, filtro por MAC e bloqueio por firewall, com credenciais cifradas e uma sessão de cada vez. Agora com rotas do painel (`/api/router/*`) e página «Router» (Rede): dados de acesso, clientes ao vivo, corte/reposição por IP e o filtro por MAC, com confirmação visual (lista exata de MACs mostrada antes de ligar o modo "só os permitidos" — o backend recusa se o router já não bater com ela). Compatibilidade: rotas novas só painel↔backend, nunca entre nós; `MIN_COMPATIBLE` mantém-se.
- Vídeo e som aguentam mais perdas sem cortar (limiar de reação mais alto, mais redundância no som só quando há perdas). Compatibilidade: sem impacto no protocolo entre nós.
- Janelas nativas (Linux e Windows): gestão do hotspot em Definições (estado, ligar, desligar, nome e senha, dispositivos). Compatibilidade: sem alteração; usa rotas que o backend já tinha; `MIN_COMPATIBLE` mantém-se.
- O app Android gere o hotspot do computador emparelhado (estado, ligar, desligar, nome e senha, dispositivos), só com permissão dada no painel, desligada por omissão, e nunca pelo gateway. Compatibilidade: só rotas e tabela novas; `MIN_COMPATIBLE` mantém-se; com um computador antigo o app pede para o atualizar.
- Windows: redimensionar uma janela espelhada escondida já não a faz voltar à cortina; o registo passa a mostrar o estado da cortina. Por confirmar numa máquina Windows. Compatibilidade: sem impacto no protocolo entre nós.
- Listas de bloqueio: só se descarregam as que algum plano ou filtro usa (uma lista posta em uso vem logo, e até chegar o painel diz que ainda não protege), e a sincronização gasta menos memória. Compatibilidade: sem impacto no protocolo entre nós.
- Janela espelhada: manter uma tecla premida no visor já não faz saltar o ponteiro de quem está sentado na origem. Compatibilidade: sem mudança de protocolo.
- Cópia temporária recuperável (desligada por omissão): guarda por pouco tempo o que passa pelo backend; ligar e recuperar só no painel, com a senha outra vez. Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` continua `v1.0.1.0`.
- Janela espelhada escondida na origem: os cliques de quem está sentado passam para o que está por baixo (Linux e Windows). Por confirmar em computadores reais. Compatibilidade: sem impacto no protocolo entre nós.
- Disco: a sincronização das listas de bloqueio escreve só o que mudou (num teste com 500 mil domínios, de 260 MB de registo da base para zero) e os sinais de vida deixam de encher o rasto. Compatibilidade: sem impacto no protocolo entre nós.
- Rasto auditável: passa a registar os avisos enviados para fora, a porta SSH local, a Internet direta e o que o ciclo de sincronização vê nos acordos, sem conteúdo nem segredos. Compatibilidade: sem impacto no protocolo entre nós.
- Atualizar: quem tenta abrir o ecrã de um computador que está a instalar passa a ler isso mesmo, e a janela aberta diz que volta sozinha. Compatibilidade: capacidade nova `away` no `HELLO` e moldura `AWAY` (77), só a quem a anuncia; `MIN_COMPATIBLE` continua `v1.0.1.0`.
- Acordos nos detalhes do nó, em três separadores (proposta enviada, em vigor, proposta recebida); «Repor a sessão», quem pode usar este computador, o PIN e as senhas saem da página Ecrãs. «Repor a sessão» passa a ser por nó, desligado até se escolher em cada um. Pedir mais acesso deixa de tirar o acordo em vigor enquanto o outro não responde. Compatibilidade: campos opcionais; `MIN_COMPATIBLE` continua `v1.0.1.0`.
- Instalador: o adb passa a ir também na app `desktop` sozinha (no macOS falta fixar o SHA), e o instalador Linux grava e retira a regra udev. Compatibilidade: sem impacto no protocolo entre nós.
- Uma tecla deixa de ficar a repetir depois de uma troca de canal, e a captura feita aqui já não é substituída pela área de transferência antiga do outro. Compatibilidade: sem mudança de protocolo.
- Rasto auditável: o backend passa a registar o que entra e sai (auditoria do painel, escritas, ficheiros, recusas, túneis, hotspot e cópias), sem conteúdo nem segredos. Compatibilidade: sem impacto no protocolo entre nós.
- Sessão única entre computadores: entrar com senha ou PIN abre o controlo e o ecrã externo, e encerrar um encerra o outro. Deixa de se pedir a senha outra vez ao «Ver ecrã» depois de usar o outro como ecrã. Compatibilidade: sem mudança de protocolo; `MIN_COMPATIBLE` continua `v1.0.1.0`.
- Repor a sessão: até 5 minutos de falha (queda ou reinstalação) o ecrã volta sozinho; passado esse prazo, só com «Repor a sessão» ligado e o outro perto, já sem pedir o PIN. Compatibilidade: sem mudança de protocolo; `MIN_COMPATIBLE` continua `v1.0.1.0`.
- Som: sem nenhuma saída de som neste computador, a placa do outro deixa de existir enquanto se vê o ecrã dele (o som voltava para ele) e o painel avisa. Compatibilidade: sem impacto no protocolo entre nós.
- Visor: diz quando não chega imagem e quando a que chega é toda preta. Compatibilidade: sem impacto no protocolo entre nós.
- Visor: o SPS passa a indicar que não há reordenação quando falta, para o descodificador não reter imagens. Compatibilidade: sem impacto no protocolo entre nós.

### Janela espelhada: escondida na origem, sem mexer o rato (2026-12-30)

A janela espelhada sai do ecrã da origem em vez de ficar tapada a negro (se o sistema não deixar ou a
imagem escurecer, fica a cortina). Passar o rato por cima no destino já não mexe o ponteiro da origem.
O visor deixa de reter a primeira imagem. Por confirmar em computadores reais.

Compatibilidade: sem mudança de protocolo; MIN_COMPATIBLE continua v1.0.1.0.

- Arrasto de ficheiros começado no computador controlado (Linux e Windows): depois de os trazer para casa, voltar lá sem largar recomeça o arrasto lá, as vezes que for preciso; nada é copiado antes de largar.
- Compatibilidade: capacidade nova `drag_resumes` no `HELLO`; com um par antigo o comportamento é o de antes. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Visor de uma janela espelhada (Linux e Windows): na barra de tarefas e no Alt+Tab passa a ter o ícone da aplicação de origem, com o do Bindnet no canto, em vez do genérico.
- Compatibilidade: capacidade nova `window_icons` e campo opcional `icon` em `VIEW_INFO`; com uma origem antiga fica o ícone do Bindnet. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Janela espelhada (Linux e Windows): arrastar o visor já não cria um espelho do espelho. Largado para o lado da origem, o espelho termina; para um terceiro computador, a origem passa a transmitir-lhe diretamente e desliga o anterior. Sem acordo que o cubra, a pessoa na origem recebe um aviso em vermelho e tem 20 s para aceitar; o acesso vale só para aquela janela e só enquanto durar o espelho.
- Compatibilidade: moldura nova `WINDOW_MOVE` (76) e campos `window_moves`, `window_borrows`, `granted` e `gone`, todos opcionais e só para quem os anuncia; com uma origem antiga o espelho não muda e o visor diz porquê. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

## Desinstalar sem deixar nada para trás (2026-12-30)

- No Windows, o Bindnet instalado sem o KaxaFirme aparece em «Aplicações instaladas» e desinstala-se daí. Saem também o WinFsp que ele próprio instalou, as regras da firewall que o Windows criou para os programas dele, o arranque com a sessão e a pasta do programa.
- No Linux, saem também o arranque e o ícone de cada conta, a CA nos navegadores e a ligação `bindnet-dns` do NetworkManager.
- Os instaladores sem Docker (Windows e Linux) passam a trazer o `adb` (platform-tools 37.0.4): não é preciso instalar nada à parte. Quem já tem o seu continua a usá-lo. `BINDNET_BUNDLE_ADB=0` deixa-o de fora; a licença tem de ficar decidida antes de distribuir a terceiros.
- Saem também o que o programa volta a criar em cada conta (o agente, os registos, o perfil da janela) e o `adb` que ficou a correr.
- Os dados, as definições e a sessão só saem se a pessoa o pedir (no Windows é perguntado, com «Não» escolhido); os ficheiros recebidos ficam sempre.
- Compatibilidade: só muda a instalação e a remoção; nada no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Windows: se a faixa de ficheiros da borda ficar 1,5 s sem nenhum arrasto lá dentro (um botão que o Windows dá como premido sem estar), fecha-se e o rato volta a passar; o registo diz porquê. Compatibilidade: só muda o computador Windows; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Windows: largar um botão enquanto o rato está no outro computador já não o deixa «premido» no Windows; era o que fazia a borda deixar de levar o rato depois de um arrasto. Compatibilidade: só muda o computador Windows; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Depois de passar uma janela ou ficheiros, a borda já não fica presa: um arrasto cujo fim nunca chegou, uma faixa que ficou marcada como aberta ou um botão que o Windows julgava premido deixam de impedir o rato de passar; no GNOME, um arrasto de janela interrompido volta a armar as bordas.
- Porta de transferência (Linux e Windows): ao arrastar um ficheiro ou uma janela, aparece na borda do lado do vizinho um meio círculo com o nome dele, e só o que lá entra passa; no resto da borda o sistema continua a mudar de área de trabalho e a encostar janelas. No outro computador aparece a outra metade. No GNOME é preciso voltar a iniciar a sessão.
- Compatibilidade: nada muda no protocolo entre computadores; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

## Roda numa janela espelhada (2026-12-30)

- A roda de quem vê a janela faz-se no sítio que apontou, mesmo que quem está na origem tenha entretanto mexido no seu rato (antes ia para o que estivesse debaixo do ponteiro, ou perdia-se). Linux e Windows.
- Compatibilidade: nada muda no protocolo; basta atualizar o computador de origem. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

## Manter uma tecla premida (2026-12-30)

- A controlar um computador Linux, manter uma tecla premida já não é tomado por outra pessoa a mexer: a repetição não se cancela e o ponteiro não volta à origem.
- Uma tecla só é dada como presa quando quem controla deixa de a confirmar; soltá-la não mexe no ponteiro nem no foco.
- Compatibilidade: aditivo (capacidade `confirms_held`; usa o `HELD` que já existia). Com uma versão anterior fica a regra antiga. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

## Miniatura do que se arrasta (2026-12-30)

- No Linux e no Windows, o que segue o ponteiro passa a ser um cartão com a miniatura ou o ícone do tipo, o nome, quantos são e de que computador vêm; uma janela mostra um esqueleto do seu tamanho, com o título e o ícone da aplicação.
- A miniatura (até 96 px) só segue depois de o arrasto estar no outro computador, uma vez, sem passar à frente dos gestos; não segue por Bluetooth.
- Compatibilidade: aditivo (`previews` no `HELLO`, `CARRY` 7). Com um computador anterior fica o ícone do tipo. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

## Imagem com o Wi-Fi a parar (2026-12-30)

- Uma paragem curta do rádio já não faz encolher o que se põe em trânsito na imagem, nos ficheiros e nos serviços: numa bancada a imitar essas paragens, o que está à vista fica mais recente. O rato e o teclado não mudam.
- Compatibilidade: cada lado só muda o que envia; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

## Mapa completo da malha (2026-12-30)

- «Ver tudo» no painel web (mapa dos nós), no programa do Linux e do Windows (página Ecrãs) e no app (Nós): todos os nós a que a malha chega, até 4 saltos, com o canal, o tempo e o estado de cada ligação quando se conhecem.
- Compatibilidade: aditivo (rota nova entre nós). Um computador anterior aparece no mapa mas não conta o que há para lá dele. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

## Cortina sobre a janela espelhada (2026-12-30)

- No Linux e no Windows, enquanto uma janela está espelhada noutro computador fica tapada na origem, com o aviso de para onde foi. Os cliques passam e a imagem que o outro recebe não a inclui.
- Compatibilidade: nada muda entre computadores. No Linux, o agente e a extensão atualizam-se juntos (a extensão nova carrega no início de sessão seguinte). `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

## Arrastar ficheiros entre computadores (2026-12-30)

- Linux controlado: arrastar um ficheiro de volta ao computador que controla já o leva (como no Windows controlado).
- Windows: a apanhar o arrasto na borda, o ponteiro mostra «copiar» em vez do sinal de proibido (como no Linux).
- Compatibilidade: só o comportamento de cada lado; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

## Voltar a ligar depois de mudar de rede (2026-12-30)

- Os agentes marcam de novo no segundo seguinte a uma mudança de rede ou à perda de um canal (antes, até 10 s; a internet direta, até 10 minutos).
- O backend volta a procurar pelo gateway com 5, 10, 20 e 40 s de espera antes de chegar ao minuto (antes, sempre 1 minuto ou mais, até 8).
- Os registos passam a dizer porque não se procura pela internet (acordo aberto com o PIN) e porque o computador deixou de poder ser controlado.
- Compatibilidade: só muda o ritmo de cada lado; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

## Android: pedidos dos outros computadores (2026-12-30)

- Se um computador emparelhado que não está em uso pedir a câmara, o microfone ou entrar com o PIN, o telefone avisa. Nada muda sem o toque em «Aceitar e mudar», que passa a usar esse computador, com os serviços e a VPN.
- O telefone pergunta de 20 em 20 s (três pedidos curtos por computador), só com a ligação ligada ou o app à vista, sem ligação aberta.
- Compatibilidade: rotas que já existiam. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

## Teclas presas e aviso do «Estender» no telefone (2026-12-30)

- Uma tecla largada sem canal deixa de ser anunciada como premida no canal seguinte, o que a voltava a carregar no outro computador.
- Um largar já não se perde na fila de várias pessoas, na janela solta nem numa falha do sistema a injetar (repete-se).
- Se o outro computador deixar de responder por todos os canais com teclas ou botões premidos, largam-se ao fim de 1 a 2 s.
- «Estender» para o telefone mostra no computador que está à espera de o telefone abrir o monitor extra.
- Compatibilidade: nada muda nas molduras; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

## Android: pastas do telefone em cada computador emparelhado (2026-12-30)

- As pastas que o telefone partilha com um computador continuam a servir quando outro está em uso. Cada computador só chega às suas, com a chave dele.
- Aos que não estão em uso o telefone pergunta de 6 em 6 s se querem abrir uma pasta, sem pedido preso (`?wait=0`), e de 30 em 30 s o que aceitaram ou acabaram. Pela internet direta só o computador em uso.
- Compatibilidade: parâmetro novo e opcional; um Bindnet anterior ignora-o e segura o pedido até 10 s, e um app anterior não o envia. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

## Android: avisos em cada computador emparelhado (2026-12-30)

- Os avisos do telefone chegam a cada computador emparelhado que os tenha ligados, e não só ao que está em uso. O interruptor e a lista de apps escolhem-se por computador (com esse computador em uso no telefone).
- Aos computadores que não estão em uso pergunta-se de 30 em 30 s se há respostas, só pelos endereços deles e sem ligação aberta.
- Compatibilidade: nada muda no protocolo. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

## Router do cliente: correções da revisão da fase 1 (2026-12-30)

- A porta só sai do NetworkManager em memória (um reinício devolve-a), nunca se tiver uma ligação activa, e volta a ele ao parar ou numa recusa.
- Recusadas portas em ponte, bond ou VLAN e uma sub-rede do hotspot já usada noutra interface; espera-se 35 s depois do cabo antes de servir, e uma recusa só se levanta desligando e ligando o hotspot.

## Histórico de transferências (2026-12-30)

- O painel web tem a página «Histórico» (em Ficheiros), com o que este computador enviou e recebeu, a seta do sentido, o outro computador, o tamanho e o resultado. Nas janelas, o que se larga na borda passa a aparecer nos recentes, e cada linha leva a seta.
- Cada envio ou receção que acaba fica no rasto (`mesh_trace`): só nomes e medidas, nunca o conteúdo. Ainda não regista a área de transferência de ficheiros entre computadores.
- Compatibilidade: rota local nova (`POST /api/trace/transfers`, só com a sessão) e campos novos entre o agente e o programa; nada muda entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Router do cliente, fase 1: hotspot por cabo no Linux (2026-12-30)

- Um router em modo ponto de acesso, ligado por cabo a uma porta do computador, passa a ter os clientes validados pelo Bindnet como no hotspot: portal, limites, saldo e bloqueios. Escolhe-se no painel, em Hotspot, Interfaces.
- A porta que dá internet ao computador nunca é usada; nada é servido numa porta onde já há DHCP ou gateway.
- Compatibilidade: duas chaves novas de configuração (`HOTSPOT_LINK`, `LAN_INTERFACE`), com o Wi-Fi por omissão; nada muda entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Faixa lateral da janela espelhada (2026-12-30)

- No computador de origem, enquanto uma janela está no outro, há uma pega na borda direita do ecrã (Windows e GNOME) que abre um painel com a miniatura ao vivo e os botões «Desvincular» (volta a ser só daqui) e «Fechar» (pede à aplicação que feche, como o «X»). A janela continua à vista na origem; escondê-la fica para depois.
- Compatibilidade: só muda o que o computador de origem mostra; nada muda entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Todos os computadores no celular, e o canal no mapa (2026-12-30)

- O painel deixa de abrir sozinho a configuração do hotspot num computador sem placa Wi-Fi.
  Compatibilidade: sem impacto entre nós; `MIN_COMPATIBLE` mantido.
- No app, os computadores emparelhados (até 5) aparecem todos no mapa «Nós», cada um com o seu estado, e são destinos de envio em Ficheiros, na partilha do Android, na câmara e nas gravações. Enviar para o que não está em uso vai pelos canais e pela chave dele, sem trocar o computador em uso.
- Nos mapas do painel web e do app, o canal em uso (cabo, rede local, Bluetooth, internet direta ou gateway) e os ms ficam junto à linha. Sem canal conhecido nada é inventado.
- Compatibilidade: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Os serviços valem enquanto durar o emparelhamento (2026-12-30)

- A escolha «Os serviços valem por» (e «Válido por», ao editar) passa a vir em «Enquanto durar o emparelhamento» no painel, nas janelas e nas páginas locais. As outras durações continuam disponíveis; os acordos já feitos não mudam.
- Compatibilidade: só o valor inicial do seletor; nada muda entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## A janela atravessa como um contorno (2026-12-30)

- Ao arrastar uma janela até à borda de um computador que a pode mostrar, ela fica no sítio, o rato passa solto e um contorno do tamanho proporcional segue o ponteiro; onde for largado é onde a janela aparece. Precisa de os dois computadores se deixarem controlar e ver (ou de o arrasto ser feito de volta por quem controla). No GNOME, a extensão desta versão carrega depois de terminar a sessão e voltar a entrar.
- Compatibilidade: acréscimo (tipos 5 e 6 de `CARRY`, `window_ghost` no `HELLO`); com um Bindnet anterior a janela passa como antes. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Seta verde no Linux controlado (2026-12-30)

- No GNOME, enquanto outro computador controla este, a seta passa a verde como no Windows e volta à da pessoa quando ele sai, ao desligar ou se o programa fechar. Precisa da extensão do GNOME desta versão: carrega depois de terminar a sessão e voltar a entrar.
- Compatibilidade: só muda o que este computador faz; nada muda entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Grelha de ecrãs igual em todo o lado (2026-12-30)

- As janelas Windows e Linux mostram os ecrãs como o painel web: cores e ponto por estado, os mesmos textos, violeta com «⇄» nos dois sentidos e anel azul na escolhida. No app, o computador mostra o mesmo estado no mapa e na lista de nós.
- Compatibilidade: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Arrastar ficheiros entre computadores (2026-12-30)

- Um arrasto de um computador controlado de volta para quem controla já não é recusado quando este não se deixa controlar. A referência diz onde vai cair, traz à frente a janela onde se pára e, no GNOME, mostra o ícone do tipo de ficheiro. Cada travessia que falha deixa a razão no registo do agente.
- Largar em cima de uma aplicação entrega-lhe os ficheiros com um arrasto verdadeiro; a cópia fica nas Transferências.
- Compatibilidade: só muda o que cada computador faz; nada muda entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Listagem das pastas mais limpa (2026-12-30)

- O que o outro pode fazer passa a texto na segunda linha, em vez de ícones soltos; cada linha tem um só «⋮», e a pasta deste computador o botão «Abrir». Janelas Linux e Windows e páginas locais.
- Compatibilidade: só interface, sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## PIN de quem está perto, e sem contar o que não se verifica (2026-12-30)

- Entrar com o PIN aceita o mesmo IP público como «perto», também quando o Docker esconde a origem. Um PIN recusado por estar longe já não conta como tentativa e diz porquê.
- Compatibilidade: dois campos opcionais no pedido (`pin`, `publicAddress`), que um Bindnet anterior ignora. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Repor as tentativas de quem ficou bloqueado (2026-12-30)

- Quem erra o PIN ou a senha demasiadas vezes continua bloqueado 15 minutos, mas o dono pode repor as tentativas: no painel (bloqueio do computador) e no app (bloqueio do celular). Nunca pelo nó bloqueado nem enquanto ele o controla.
- Compatibilidade: rota local nova e campo opcional `lockedUntil`; nada muda entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Ver o PIN e a senha ao escrever (2026-12-30)

- Os campos de PIN e senha do painel, da janela do Windows e do app têm um botão para ver o que se escreve. Onde se define uma senha, uma barra mostra o nível e o que falta (só orientação). As senhas guardadas continuam sem se poderem ler.
- Compatibilidade: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Abrir as pastas (2026-12-30)

- No Windows, «Abrir a pasta» volta a mostrar o Explorador; as pastas que este computador partilha também se abrem pela janela.
- Compatibilidade: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Pens e discos USB entre computadores (2026-12-30)

- Uma unidade removível partilha-se com os computadores emparelhados (perguntar, automático ou só manual), aparece lá montada e sai quando é retirada. Linux e Windows.
- Compatibilidade: campo opcional `removable` na oferta de pasta e coluna nova em `mesh_folders`; um Bindnet anterior mostra uma oferta normal. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Depuração do celular pelo Bindnet (2026-12-30)

- Liga-se e desliga-se a depuração (adb) do celular no app e no painel. Ligar pede a confirmação no celular e só vale pela rede local ou pelo cabo; desligar vale sempre.
- Compatibilidade: campo opcional no aperto de mão e duas mensagens novas, só entre quem as anuncia. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Montar em qualquer pasta ou numa letra, no Windows (2026-12-30)

- Uma pasta recebida pode aparecer fora da pasta pessoal (menos nas do Windows e dos programas) ou numa letra de unidade livre.
- Compatibilidade: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Imagem copiada entre computadores (2026-12-30)

- Uma captura de ecrã ou imagem copiada num computador cola-se no outro, em Linux e Windows, com o interruptor «Copiar e colar juntos».
- Compatibilidade: campo opcional no aperto de mão; um nó antigo não recebe imagens. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## WinFsp no instalador do Windows (2026-12-30)

- O instalador traz o WinFsp e instala-o se faltar ou atualiza-o se for antigo, para montar pastas sem passos à parte. A licença tem de ficar decidida antes de o distribuir a terceiros (`docs/SoT/folders.md`).
- Compatibilidade: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Registos do rato entre computadores (2026-12-30)

- O agente regista porque o rato não passa ou volta, sem teclas nem endereços. Só diagnóstico.
- Compatibilidade: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Ramos consolidados no main: rede e janela (2026-12-30)

- Os túneis repartem a memória pelas ligações que trazem dados e só o nó que mais guarda as perde; um caminho calado é sondado ao fim de cerca de um segundo.
- A janela do GNOME arranca sem Vulkan, para gastar menos memória. Falta confirmar o desenho com ela à vista.
- Os ramos já refeitos no `main` ficam registados como juntos, sem mudar código.
- Compatibilidade: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Estratégia de trabalho remoto documentada (2026-12-29)

- `docs/remote-work.md`. Compatibilidade: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Ícone na referência do arrasto, no Windows (2026-12-29)

- A referência que segue o ponteiro mostra o ícone do tipo do primeiro ficheiro, ou de pasta; só a extensão é usada e nada do conteúdo sai antes de se largar. Por experimentar numa máquina Windows.
- Compatibilidade: o nome de uma pasta passa a ir com `/` no texto de `CARRY`; um nó antigo mostra-o assim. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Rasto auditável, a base (2026-12-29)

- O servidor passa a ter onde registar o que entra e sai (só metadados, só acrescenta, retenção de 180 dias ajustável, mínimo 30). Ainda nenhuma função regista nele, e não há página para o ver.
- Pede a migração `20261229200000_mesh_trace`.
- Compatibilidade: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Atravessar ficheiros por referência (2026-12-29)

- Na borda, o arrasto de cá é cancelado e o rato atravessa; no destino um rótulo segue o ponteiro e só ao largar se envia, para a pasta apontada (senão, Transferências).
- A faixa passa a ser um cartão com as cores do Bindnet, claro ou escuro. No GNOME pede a extensão nova (início de sessão seguinte).
- Compatibilidade: `ghost` e os tipos 2 a 4 de `CARRY`, só entre quem os anuncia. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Largar ficheiros com confirmação (2026-12-29)

- Quem larga e quem recebe veem um aviso do sistema; um envio que falhe deixa de ficar calado.
- Num Windows controlado, arrastar com o rato de quem controla também abre a faixa na borda.
- Compatibilidade: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## O rato deixa de voltar sozinho, e a faixa diz a verdade (2026-12-29)

- No GNOME, uma mudança de bordas com o rato noutro computador já não o traz de volta.
- Uma faixa em que nada entra não volta a abrir logo, e diz quando o interruptor está desligado no destino.
- O interruptor chama-se «Copiar e colar ficheiros» em todo o lado.
- Compatibilidade: campo opcional `takes_files`. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Atravessar o arrasto de ficheiros para o outro ecrã (2026-12-29)

- Empurrar até ao extremo do ecrã leva o arrasto para o outro computador, para o largar na pasta apontada.
- Só testes automáticos; por ensaiar em máquinas reais. No GNOME pede a extensão nova (início de sessão seguinte).
- Compatibilidade: `carries`, `carried` e `CARRY`, só para quem os anuncia. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Teclas presas (2026-12-29)

- Um largar recusado pela janela solta passa sempre; o registo avisa quando um nó tem algo premido há mais de 10 s.
- Compatibilidade: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Ensaio do destino do arrasto no Windows (2026-12-29)

- O agente ganha `drag-probe <relatório>`: arrasta um ficheiro temporário para uma janela do Explorador aberta numa
  pasta temporária, por cliques injetados, e escreve o resultado. Ainda por correr numa máquina Windows.
- Compatibilidade: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## A roda deixa de mexer na velocidade do ponteiro (2026-12-29)

- Na janela do Linux a barra só se puxa à mão; a roda rola a página. Corrigido também o erro a cada clique na barra.
- Compatibilidade: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Largar ficheiros na borda para o outro computador (2026-12-29)

- Arrastar ficheiros até à borda abre uma faixa com o nome do outro computador; ao largar, guardam-se nas
  Transferências dele sem substituir nada. Pede «Copiar e colar ficheiros» nos dois lados.
- Só na direção em que se controla. No GNOME é preciso a extensão nova, carregada no início de sessão seguinte.
- Só testes automáticos; por ensaiar em máquinas reais.
- Compatibilidade: capacidade `drops` e campo opcional `dropped`, só para quem os anuncia. `MIN_COMPATIBLE` mantido em
  `v1.0.1.0`.
## O painel deixa de voltar ao topo (2026-12-29)

- Cada atualização refazia a página e o foco passava ao topo, levando a vista. Corrigido na janela do Linux e no painel web.
- Compatibilidade: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Janela solta: o registo diz porque não passou (2026-12-29)

- Cada largada recusada diz onde estava o cursor; as bordas que recebem janelas dizem, por nó ligado, o que falta.
- Windows: largar na borda e continuar a mexer já não perde o arrasto sem registo. Compilado (`cargo check`), por ensaiar.
- Compatibilidade: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
## Controlo atrás de um telefone: o canal passa a abrir (2026-12-29)

- A ponte usa também as ligações que o Docker mostra com o endereço interno (contadas como gateway).
  Só passa dados com «Internet (Pangolin)» aceite nos dois lados.
- O agente do Windows rebentava ao arrancar (0xC0000005) com o Rust 1.101, que entrou sozinho pela
  imagem `rust:1`. O compilador fica fixo no 1.100.1.
- O backend regista, quando muda, porque se tenta ou não o canal de cada computador com sessão.
- «Estender» passa a «Parar» enquanto o outro é monitor extra: desliga-o e o rato volta a atravessar a borda.
- Fechar o monitor extra retira logo o ecrã virtual: o rato voltava a ficar preso nele até reiniciar.
- O Enter confirma a senha ou o PIN nas janelas do Linux e do Windows.
- Uma quebra de ligação até 15 s já não mata a janela «Ver ecrã» nem o monitor extra: retoma sozinha.
- O monitor extra num computador GNOME volta a ter imagem (dois formatos seguidos na captura).
- Atraso ainda não medido de ponta a ponta na imagem.

### Controlar um computador que está atrás de um telefone (2026-12-29)

- Quando não se chega ao outro computador (ligado por USB a um telefone que está no hotspot deste), o ecrã, o rato e o teclado passam pela ligação que ele já abre até cá. O acordo tem de aceitar o meio «Gateway» no controlo.
- Precisa dos dois computadores atualizados. Atraso ainda por medir.
- Compatibilidade: o canal direto passa a aceitar o upgrade de `/agent`; um nó antigo responde como antes e nada mais muda. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
### O telefone emparelha pela internet, sem gateway (2026-12-29)

- O QR do computador leva o endereço P2P e o celular usa-o sozinho quando a rede local e o gateway não chegam; em «Avançado» também se cola o endereço. Emparelhamento, ficheiros e serviços vão por aí; o controlo remoto e o ecrã ainda não.
- A desconhecidos o computador só responde com o QR ou o endereço à mostra; depois, só ao telefone emparelhado.
- Ainda não ensaiado entre duas redes reais. Precisa do computador e do app atualizados.
- Compatibilidade: campos novos e opcionais (`p` no QR, `phone` na apresentação, batida assinada). `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
### Voltar a perguntar ao retomar uma sessão: fase 2, o agente (2026-12-29)

- O agente do computador visitado sabe trancar um nó (gestos, ecrã, janela, monitor extra, som e área de transferência), medir as falhas e receber o PIN ou a senha para o backend conferir. Continua desligado.
- Compatibilidade: campo opcional `boot` na apresentação entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### Emparelhar nas janelas de Linux e de Windows (2026-12-29)

- Um botão junto ao ID, no orbe, junta aparelhos como no painel: procurar na rede, por ID ou endereço (incluindo o endereço P2P, com espera e desistência), QR para o celular e procurar celular.
- A mesma janela lista os emparelhados, termina-os, leva às permissões e diz se o computador aparece na rede.
- Compatibilidade: usa as rotas que o painel já tem, sem mudanças entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### Ações das listas num menu, nas janelas de Linux e de Windows (2026-12-29)

- Cada linha com várias ações tem um só botão «⋮» (também com clique direito ou toque demorado); os ícones de estado continuam à vista.
- Compatibilidade: sem mudanças de protocolo. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### Voltar a perguntar ao retomar uma sessão: fase 1, desligada (2026-12-29)

- O backend guarda por nó a escolha (nunca, 2 ou 15 minutos; voltar a perguntar ao fim de umas horas), as autorizações em memória, e as rotas para autorizar, bloquear e destrancar com o PIN ou a senha; as pastas partilhadas respeitam-no.
- Nada muda ainda para quem usa: a regra só liga quando o agente, o celular e os painéis a souberem.
- Compatibilidade: entre nós sem mudanças. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### Os navegadores deixam de tremer com a janela «Ver ecrã» focada (2026-12-29)

- No Linux, a área de transferência lê-se só pelo `xclip` quando há XWayland: o `wl-paste`, usado como segunda tentativa, abre no GNOME uma janela que rouba o foco e punha a janela «Ver ecrã» a pedi-la sem parar.
- Compatibilidade: sem mudanças de protocolo. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### QR de emparelhar o telefone (2026-12-29)

- A janela do QR no painel fecha-se quando o pedido do telefone chega.
- O telefone diz que, em redes diferentes, é preciso o gateway ou o endereço P2P, em vez de só listar endereços.
- Compatibilidade: sem mudanças de rotas. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### Senhas e PIN fracos deixam de ser aceites (2026-12-29)

- Ao definir: senha de 10 a 128 caracteres, sem palavras comuns, sequências nem repetições, com dois tipos de caracteres (ou 16 ou mais); PIN de 6 a 12 algarismos, sem sequências nem repetições.
- Vale para o acesso sem confirmação (computador e telefone), o administrador no primeiro arranque, a frase-passe das cópias, o Wi-Fi quando a senha muda e o acesso aos sites do Pangolin. O que já estava definido continua a funcionar.
- Compatibilidade: sem rotas nem campos novos. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### «Parar» o controle vale na janela «Ver ecrã» (2026-12-29)

- Depois de «Parar», a janela aberta continua a ver mas o rato e o teclado dela deixam de chegar ao outro computador, até carregar em «Controlar».
- Compatibilidade: sem mensagens novas. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### Pastas: explorar ou montar, e mudar uma partilha já feita (2026-12-29)

- Aceitar uma pasta deixa de a montar: escolhe-se explorar no navegador (sem instalar nada) ou montar, na pasta de sempre ou numa vazia à escolha.
- O dono muda «pode alterar», gateway e prazo de uma partilha já feita, nas janelas, no painel e no celular.
- A listagem mostra quem vê cada pasta e, por ícones, o que pode fazer. A janela do Windows aceita na página Pastas e cria links públicos.
- Corrige a página local do programa, que importava um ficheiro inexistente (`files/links.js`).
- O instalador do Windows fica preparado para trazer o WinFsp, desligado até haver licença.
- Compatibilidade: mensagem nova `terms` e rota `POST /api/folders/{id}/terms`; um Bindnet anterior responde 400: alargar direitos falha com aviso, retirá-los vale no dono. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### Telefone e orbe (2026-12-29)

- Partilhar um ficheiro de outra app com o ecrã «acrescentar computador» aberto volta ao computador já ligado, em vez de pedir para ligar um.
- O endereço P2P do telefone deixa de se mostrar; na opção avançada só se copia, a pedido.
- O orbe da janela do Windows anima ao ritmo do ecrã.
- Compatibilidade: sem rotas nem campos novos. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### Colar numa pasta partilhada por um Windows (2026-12-29)

- Uma pasta partilhada com «pode alterar» deixa de aparecer como só de leitura quando o Windows lhe pôs esse atributo (acontece nas pastas do OneDrive). Quem decide a escrita continua a ser a partilha.
- Compatibilidade: sem rotas nem campos novos. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### O som do Windows sai sem o GStreamer (2026-12-29)

- O som do ecrã de um Windows passa a ser captado pelo próprio sistema (WASAPI) e comprimido em Opus dentro do agente. A câmara, o microfone e o som vindo de outro nó ainda pedem o GStreamer.
- Compatibilidade: o mesmo Opus de 5 ms, sem rotas nem mensagens novas. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### Arrastar uma janela com um só rato (2026-12-29)

- Quem controla outro computador já pode arrastar lá uma janela até à borda e trazê-la para o seu. Só passa para quem a arrasta.
- Cada arrasto que não passa fica explicado no registo do agente; se o outro computador já estiver a ver este ecrã, aparece um aviso.
- Compatibilidade: sem rotas, campos nem mensagens novas; a regra é do computador onde está a janela. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### O rato mexe logo sobre o ecrã de um Windows (2026-12-29)

- Quem controla desenha a seta do seu lado, com a forma que o Windows está a mostrar; a imagem vai sem ela. Só a ver, ou com o rato preso, a seta continua na imagem.
- O agente do Windows passa a registar de 5 em 5 segundos o atraso de cada etapa do vídeo, as imagens por segundo, o débito e se codifica na placa.
- Compatibilidade: campo `pointer` no pedido de ecrã e `cursor` na informação, ambos opcionais; quem não os conhece fica como antes. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### O nome e o ID na página inicial (2026-12-29)

- O nome do aparelho e o ID do Bindnet (grupos de 3 algarismos, um toque copia) passam a ver-se na página inicial: app Android (junto ao orbe; por emparelhar, no topo), painel web (no topo do cartão do mapa), página local do computador (no cabeçalho) e janelas de Linux e Windows (no bloco do orbe). Antes só apareciam em ecrãs secundários. Só se mostram a quem já tem acesso.
- Numa janela ligada a um Bindnet antigo, a falha ao ler o ID deixa de se repetir sem parar.
- Compatibilidade: `GET /api/mesh/id` ganha o campo opcional `name`; um programa antigo ignora-o e um Bindnet antigo não o envia (mostra-se só o ID). `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### O celular emparelha com até 5 computadores (2026-12-29)

- O app Android guarda até cinco computadores, cada um emparelhado como o primeiro, e usa um de cada vez (muda-se em Início, no nome do computador, ou em Nós). Ao mudar, tudo o que era do anterior fecha; os interruptores de partilha, os avisos, a VPN, os favoritos e as pastas são de cada computador. O 6.º é recusado antes de qualquer pedido. O emparelhamento que já existia mantém-se na atualização.
- Compatibilidade: sem rotas, campos nem mensagens novas; cada computador vê o celular como antes, mesmo numa versão anterior. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### O instalador do Windows também se gera num Windows (2026-12-29)

- `kaxf bin installer native -p windows-amd64` num Windows prepara o pacote por `scripts/windows-payload.ps1` (Go, Rust MSVC, .NET SDK e Node, sem Docker). Pede o `kaxf` com `prepare_os`. Ainda não foi experimentado num Windows.

### Windows mostra o ecrã sem instalar o GStreamer (2026-12-29)

- A imagem do computador Windows (ecrã e janelas soltas) passa a ser captada e codificada pelas APIs do próprio Windows, com o codificador da placa gráfica quando existe. O som, a câmara e o microfone ainda pedem o GStreamer.
- Compatibilidade: o vídeo enviado é o mesmo H.264, sem rotas nem mensagens novas. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### ID do Bindnet em vez de endereços (2026-12-28)

- Cada Bindnet tem um ID de 12 algarismos (por exemplo `540 410 386 505`), tirado do fingerprint. Para emparelhar na mesma rede (ou por cabo USB) escreve-se o ID; IP e porta, endereço do gateway e «Endereço P2P» passam a uma opção avançada (painel web, app Android). O painel local e as janelas de Linux e Windows mostram o ID, com o endereço P2P só na opção avançada, e só então o pedem.
- A busca na rede (`/discover/info`) deixa de publicar o endereço do gateway; este segue assinado depois do emparelhamento.
- O ID não é senha: o emparelhamento continua a exigir o mesmo código confirmado dos dois lados. Fora da rede local o ID ainda não se resolve (falta um servidor de resolução, por decidir).
- Compatibilidade: rotas e campos só acrescentados (`GET /api/mesh/id`, `bindnetId`); `gateway` de `/discover/info` já era opcional. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### Ligação pela internet em instalações sem Docker (2026-12-28)

- No Windows e no macOS o agente recusava o que o painel lhe trazia por `127.0.0.1`, por isso a apresentação pela internet nunca começava e, fora da rede local, não havia ligação. Passa a aceitar; quem chega assim continua a ter de provar quem é.
- Compatibilidade: sem mudança de protocolo; o computador com a falha precisa desta versão. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### A janela do ecrã diz porque fechou (2026-12-28)

- Quando o outro nó não está ligado, ou há outro erro, a janela mantém essa explicação em vez de a trocar por «A ligação terminou».
- Compatibilidade: sem impacto entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### Juntar pastas dentro de uma partilhada (2026-12-28)

- No Linux, pode juntar-se outra pasta sua dentro de uma que partilha (`mount --bind`), no painel nativo e na janela local; no painel web, «Juntar pastas» abre a escolha no computador. Pede a senha de administrador; depois de reiniciar o computador monta-se de novo.
- Só pastas da própria pessoa, para dentro de uma partilha dela; a pasta pessoal inteira, as do sistema e as de chaves continuam recusadas.
- Compatibilidade: sem impacto entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### Escolher onde aparece a pasta de outro nó (2026-12-28)

- Em cada pasta recebida pode escolher-se uma pasta vazia da pasta pessoal onde ela aparece, ou voltar a `~/Bindnet-pastas`. No painel do Linux e na janela local escolhe-se ali; no painel web, «Onde aparece» abre a escolha no computador (o caminho nunca vem do servidor).
- Compatibilidade: sem impacto entre nós; campo opcional `chooseFor` entre o backend e o programa do mesmo computador (um programa antigo abre a partilha de uma pasta nova); `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Falta no painel nativo do Windows. Por experimentar com uma pasta montada de verdade.

### Partilhar do servidor, no painel web (2026-12-28)

- Em Ficheiros → Partilhas, «Partilhar do servidor» cria o link de um ficheiro ou de uma pasta da pasta montada (`BINDNET_HOST_FILES_DIR`, por omissão `~/Bindnet`), na rede local ou pelo Pangolin, sem copiar e sem browser aberto. O link mantém-se depois de o backend reiniciar. Para partilhar outra pasta, monta-se lá dentro com `mount --bind`.
- Migração `20261228140000_file_host_shares`; o volume `/host-files` passa a propagação `rslave`. `migration`, `backend` e `frontend` têm de ser reconstruídos.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Ensaios do envio e das recusas; falta experimentar num Bindnet instalado.

### Partilhar por link a partir do computador (2026-12-28)

- No painel nativo do Linux e na janela local, uma pasta ou um ficheiro deste computador passa a ter link: na rede local e, ligando o interruptor, na web pelo Pangolin. Não se copia nada para o Bindnet, não há limite de 128 MB e o link volta a funcionar depois de reiniciar o programa. Só leitura; ficheiros começados por ponto, as pastas de chaves e as ligações simbólicas não saem. No ecrã «Partilhar uma pasta» há «Qualquer pessoa (link)».
- Compatibilidade: usa as rotas que o painel web já usa; sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Ensaiado contra as rotas reais do servidor numa porta local. Falta experimentar no Bindnet instalado, com o Pangolin, e no painel nativo do Windows não existe.

### Links dos ficheiros nos painéis do computador (2026-12-28)

- Em «No Bindnet», o painel nativo do Linux e a janela local passam a dar o link da rede local, gerar um novo, ligar o link público (Pangolin), deixar os nós emparelhados verem o ficheiro e apagá-lo, como no painel web. A lista mostra todos os ficheiros e não só os dez últimos.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Falta no painel nativo do Windows. Por experimentar num Bindnet ligado.

### Imagem convertida na placa gráfica (2026-12-28)

- Com VA-API, o ecrã e as janelas são convertidos e reduzidos na placa: menos processador e menos atraso no computador mostrado. Sem VA-API fica como antes.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
### Janelas de administrador no Windows: aviso em vez de rato perdido (2026-12-28)

- Com uma janela de administrador em foco no Windows, os dois computadores avisam («use o rato deste computador»), o rato volta e nenhuma tecla fica presa. Controlar essas janelas de outro computador continua a não ser possível.
- Compatibilidade: moldura `BLOCKED` e capacidade `hears_blocked`, só para quem as anuncia; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Por experimentar num Windows real.

### Maximizar e ecrã inteiro no monitor extra, a partir de quem estende (2026-12-28)

- No programa de computador, quem estende para um Windows pode maximizar, pôr em ecrã inteiro e restaurar a janela do monitor extra que está no outro computador.
- Compatibilidade: campo opcional `window` e capacidade `window_state`, só para quem os anuncia; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Por experimentar num Windows real.

### Largar ficheiros na janela do outro computador (2026-12-28)

- Arrastar ficheiros para a janela «Ver ecrã», o monitor extra ou a janela solta envia-os para esse computador, onde caem na caixa de entrada para aceitar. Até 128 MB cada e 20 de cada vez; pastas não.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Por experimentar em máquinas reais.

### Localização desligada: a identidade só responde a quem está emparelhado (2026-12-28)

- Com a localização desligada, um Bindnet deixa de revelar o nome, os domínios, o gateway e a versão a quem consulte `/discover/info` sem estar emparelhado, na rede local ou pelo gateway.
- Também deixa de dizer o nome antes de aceitar um emparelhamento: quem pede vê o endereço, e o nome aparece com a aceitação. No celular aparece «este computador» e o endereço.
- Compatibilidade: os dois lados de um emparelhamento têm de estar atualizados quando um deles tem a localização desligada; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
### Copiar e colar ficheiros entre computadores (2026-12-28)

- Entre computadores Linux e Windows, os ficheiros e pastas copiados num colam-se no outro. Vão ao atravessar a borda, como o texto. Têm um interruptor próprio, «Copiar e colar ficheiros», desligado por omissão e ligado nos dois lados.
- Pelos meios lentos (Bluetooth, internet direta, gateway) o limite é 32 MB.
- Limites: 500 ficheiros e pastas, 512 MB por vez, 16 níveis. Ligações simbólicas e ficheiros especiais ficam de fora. Nada do que chega é aberto nem executado.
- macOS e celular continuam só com texto.
- Compatibilidade: campo opcional `clip` na oferta de ficheiro, só para quem anuncia `copies_files`; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Por confirmar em máquinas reais (Linux e Windows), incluindo o efeito no atraso do rato.

### Janela solta: em preparação, ainda não funciona (2026-12-28)

- Arrastar uma janela pela borda para o outro computador mostrar só ela: o código está ligado ao agente, com o Windows e o GNOME 50 como origem. No GNOME pede a autorização direta e uma extensão instalada pelo instalador (carregada no início de sessão seguinte). Mudar o tamanho da janela no destino muda o da original. No Linux abre num visor próprio em vez do navegador, se houver GTK 4, GStreamer e VA-API. Por experimentar em máquinas reais.
- Compatibilidade: capacidades e moldura novas, só para quem as anuncia; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### Windows resolve os nomes remotos, reabertura depois de instalar e registos (2026-12-28)

- Windows: os nomes dos outros Bindnets com túnel passam a resolver sozinhos. A instalação cria o serviço `BindnetNames` (SYSTEM), que põe e retira regras NRPT só para nomes abaixo da raiz da malha declarada em `DOMAINS`.
- Windows: a instalação volta a abrir o programa sem esperar que se feche a janela de instalação, mesmo que falhe, e ao reinstalar a mesma versão depois de «Sair».
- Linux sem Docker: `bindnet-native install` volta a abrir o programa a quem o tinha aberto.
- Windows: registos do programa, do agente, da janela e do serviço, com limite de 3 MB cada e sem chaves, endereços nem certificados.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

### Rato nos dois sentidos, e cursor no Windows controlado (2026-12-28)

- O rato é de quem mexe no seu: o ponteiro do outro computador volta logo para casa. Um rato pousado no outro já não o impede de sair.
- No Windows sem rato ligado o cursor passa a ver-se, e enquanto é controlado a seta é a do Bindnet.
- Compatibilidade: mensagem e campo novos, só enviados a quem os anuncia; `MIN_COMPATIBLE` em `v1.0.1.0`.

### Só a versão atual: as anteriores deixam de ser suportadas (2026-12-28)

- A busca de Bindnets deixa de listar quem esteja numa versão anterior à `v1.0.1.0`.
- Compatibilidade: `MIN_COMPATIBLE` alterado de `v0.1.0.0` para `v1.0.1.0`.

### Ecrãs: encerrar a sessão e ver quem a tem, no celular e no computador (2026-12-28)

- Na grelha, um computador com controle nos dois sentidos fica a violeta e com duas setas.
- Na grelha de ecrãs escolhe-se o sentido do controle (só daqui para lá ou nos dois), também numa sessão já ativa.
- No app Android, no programa de computador (Linux, macOS e Windows) e no menu da bandeja, um nó com controle ou ecrã externo a valer distingue-se dos outros («Com sessão»/«Sem sessão») e pode encerrar-se ali, com confirmação. Os botões «Encerrar» do app passam também a perguntar antes.
- Compatibilidade: só muda o que se mostra, e usa o fim de sessão que já existia; sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Ecrãs: retirar uma célula acaba o que estava aberto (2026-12-28)

- Ao retirar um computador da grelha, o monitor extra, a janela «Ver ecrã» e o controlo continuavam. Passam a acabar logo, e o que havia para repor com ele é esquecido. O mesmo ao passar de controlar para estender, ou o contrário, para o que era da modalidade anterior.
- Compatibilidade: só o campo opcional `close` de `VIEW_INFO`, que uma versão antiga ignora; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Ecrãs: repor a sessão, com o PIN (2026-12-28)

- Com «Repor a sessão» ligado, quando outro computador volta a ligar-se o painel pede o PIN ou a senha dele e reabre o monitor extra e a janela do ecrã. Só perto: rede local, USB, Bluetooth ou o mesmo IP público. Sem PIN definido no outro lado, ou cancelado, nada se repõe.
- Compatibilidade: rota nova entre nós, que um Bindnet antigo não tem (e então não se repõe); `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Ecrãs: a imagem parada recupera sozinha (2026-12-28)

- A janela que mostra o ecrã podia ficar parada sem erro nenhum, e o rato parecia não chegar. Passa a reconhecê-lo ao fim de dois segundos e a pedir a imagem de novo.
- Compatibilidade: só a página local da janela; sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Ecrãs: o monitor extra muda de sítio quando o ladrilho muda (2026-12-28)

- Com o monitor extra já aberto, arrastá-lo para outro lado na grelha não mexia nada até recomeçar. O computador Linux passa a movê-lo logo.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Ecrãs: a célula volta a oferecer o computador com quem a sessão só vai num sentido (2026-12-28)

- Com o outro computador já a usar este como ecrã, «Ocupar célula» dizia «Não há nós disponíveis para esta modalidade». Passa a listá-lo e a pedir como entrar (PIN, senha ou esperar resposta).
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### O Shift direito de um Windows volta a chegar ao outro computador (2026-12-28)

- Ao escrever noutro computador com o teclado de um Windows, o Shift direito não fazia nada: saía a letra ou o sinal sem Shift.
- Também passam a chegar o NumLock (era ignorado), a tecla Pause (fazia de NumLock), o Alt+PrintScreen e as teclas de faixa anterior e seguinte.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### O rato volta a passar a borda depois de um «Estender» que falha (2026-12-28)

- Pedir o monitor extra a um Windows (que ainda não os cria) deixava o outro computador marcado como monitor: o rato não voltava a passar para lá até reiniciar o programa. Acabado o envio da imagem, a marca deixa de contar.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Serviços partilhados com «Todos» voltam a chegar ao outro nó (2026-12-28)

- Ao partilhar «todos os serviços», o outro Bindnet via-os no cartão mas não recebia rota nenhuma, e o nome não abria: o DNS anunciava a lista gravada, que nesse modo é vazia. Passa a anunciar os nomes expostos na malha.
- Uma oferta vencida deixa também de ser anunciada pelo DNS.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Windows: o controlo remoto volta a funcionar (2026-12-28)

- O agente de controlo caía de poucos em poucos segundos (`0xc0000409`): sem consola, a escrita do registo em `stderr` falhava e o tubo do agente era fechado.
- Reinstalar uma compilação nova com o mesmo número de versão passa a atualizar o serviço; antes dizia «Instalação concluída» e não mudava nada.
- A atualização deixa de falhar com «Access is denied» quando o programa da bandeja ainda está a fechar.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Partilha por link: um pedido sem resposta deixa de ficar calado (2026-12-28)

- O painel volta a abrir o canal de eventos depois de o backend reiniciar (um 502 fechava-o de vez e a partilha ficava offline até recarregar).
- Quando o separador não consegue responder (não tem a partilha, o ficheiro mudou, o disco recusa a leitura ou não responde), a descarga falha logo, o motivo fica no registo do `backend` e no cartão, e a lista é relida. Um separador que não responde deixa de contar como ligado.
- Uma partilha que passou para outro separador volta ao primeiro quando aquele fecha.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Emparelhar pelo «Endereço P2P», sem gateway (2026-12-28)

- «Por endereço» aceita o «Endereço P2P» do outro Bindnet. Quase sempre os dois têm de colar o endereço um do outro: a janela mostra o deste, procura durante 5 minutos e diz o que falhou. O pedido, a aceitação e o código são os de sempre.
- Depois de emparelhados, os serviços e a API entre os dois usam essa ligação direta, que também apresenta os programas de computador para o ecrã e o controlo. Volta a abrir-se sozinha depois de cair ou de reiniciar, se os endereços não mudarem.
- Não resulta com NAT simétrico (comum em dados móveis) contra um router restrito, nem em redes que bloqueiam UDP. Os dois Bindnets têm de ter esta versão. O endereço P2P mostrado no celular não serve para isto.
- Segurança: com a «Internet direta» desligada nada abre; só se atende quem não se conhece com o endereço à vista ou durante a procura, com limites que contam desde o primeiro pacote, e só para os passos do emparelhamento.
- Compatibilidade: canal novo e à parte; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### A pasta partilhada por link acompanha o disco (2026-12-28)

- Ficheiros novos, removidos ou com outro tamanho passam a aparecer no link, sem o trocar e sem recarregar a página. Enquanto alguém a está a ver, o painel que partilha volta a percorrer a pasta (pastas grandes com menos frequência); sem ninguém a ver, não toca no disco. Uma pasta vazia mantém a partilha.
- Os ficheiros e pastas ocultos (`.env`, `.git`…) ficam de fora de uma pasta partilhada. O seletor e o cartão avisam que o que se juntar à pasta fica visível. Uma pasta já partilhada continua fixa até se tocar em «Acompanhar a pasta».
- «Serviços partilhados»: «Todos» deixa de vir marcado sozinho e diz que inclui os expostos automaticamente.
- Exige o painel aberto e a pasta escolhida no Chrome ou Edge por HTTPS. Sem isso a lista fica a do momento da escolha, e o cartão da partilha di-lo.
- Segurança: só a aba dona atualiza a lista (rota com sessão), com a validação e os limites do registo. Quem tem o link passa a ver também o que for posto na pasta depois de partilhar.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Partilhar serviços antes de os expor (2026-12-28)

- A partilha com outro Bindnet liga-se sem nenhum serviço exposto. Com «Todos, incluindo os que expuser depois», cada serviço fica partilhado em segundos quando se expõe, e deixa de o estar quando sai da malha.
- Canal inverso: na mesma rede, a rede local que responde passa sempre à frente, e um nó acabado de arrancar espera um minuto antes de abrir ligações por ela; um endereço público nunca conta como rede local nem como «perto» para o PIN; revogar ou acabar o prazo fecha as ligações em espera.
- Segurança: o que outro nó abre por dentro de um fio (gateway ou canal inverso) entra por uma porta do nginx só com o canal direto (8534, nunca publicada). Pela 443, um par que soubesse o nome de um projeto em desenvolvimento chegava a ele sem lhe ter sido oferecido.
- Compatibilidade: um Bindnet antigo recebe a lista de cada momento, como até aqui; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Instaladores sem Docker para Linux e macOS (2026-12-28)

- `kaxf bin installer native` passa a gerar um ficheiro por sistema e arquitetura: `linux-amd64`, `windows-amd64`, `darwin-amd64` e `darwin-arm64`.
- Janela de instalação do próprio sistema (GTK 4 no Linux, Cocoa no macOS), com o logótipo e os passos; sem ecrã, no terminal. Só dá a instalação por feita quando `http://localhost` responde; recusa portas ocupadas, dizendo por que programa; a desinstalação num terminal pergunta se apaga os dados.
- Firewall: a descoberta e o emparelhamento (porta 8531) entram das redes locais, também pela partilha por cabo de um telemóvel. No Linux há uma regra própria, à frente da firewall do sistema (iptables); no macOS a firewall do sistema passa a aceitar o nginx, o `dns-provider` e o `backend` (ligações diretas por UDP).
- Windows: a porta 8531 entra em qualquer perfil de rede, só da sub-rede local, porque o Windows marca como pública a partilha por cabo do telemóvel; o painel e o DNS continuam só em redes privadas ou de domínio.
- Linux: o instalador leva o programa de computador, confia na CA local e só segue um domínio depois de o provar por ela.
- macOS: serviço launchd numa conta sem privilégios, ícone na barra de menus, PostgreSQL (zonky) e nginx (conda-forge) com SHA-256 fixado. Sem assinatura da Apple nem notarização.
- Segurança: nada corre como administrador a partir de uma pasta da pessoa; o que ainda lá está é copiado e conferido pelo SHA-256.
- **Por experimentar**: o macOS num Mac verdadeiro e o instalador de Linux num computador com systemd. `linux-arm64` ainda não se gera.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Bindnets que só se alcançam num sentido (2026-12-28)

- Um Bindnet sem caminho de entrada (atrás do NAT de um telemóvel, ou noutra rede e sem gateway) passa a poder emparelhar e partilhar serviços nos dois sentidos: é ele que abre as ligações, e o outro responde por elas. Basta um dos dois ter gateway; pede o que não tem, com o endereço `https://` do outro.
- Na rede local, um Windows atrás de um telemóvel aparece em «Procurar na rede» do Bindnet que está acima dele. É só um candidato: sem o emparelhamento confirmado não dá acesso a nada.
- As ligações do par seguem a ordem de sempre (rede local, internet direta, gateway), cifradas de ponta a ponta, e contam pelo meio por onde vieram.
- «Por endereço» recusa o «Endereço P2P» e diz o que escrever; o cartão desse endereço também o avisa.
- Segurança: um pedido vindo por dentro de uma ligação de outro nó nunca conta como deste computador, mesmo com outro nome no TLS.
- Windows: a entrada pelo gateway não encontrava o nginx (`nginx:443` só existe no Docker); novo `NGINX_EDGE_ADDRESS`.
- **Por experimentar em aparelhos verdadeiros**: só há ensaios automáticos com dois nós e duas bases de dados.
- Compatibilidade: aditivo (campo `seen` no estado, rotas `announce` e `reverse`); um nó antigo responde 404 e fica como estava. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Windows: pesquisa de Bindnets na rede (2026-12-28)

- «Procurar na rede» deixa de dar erro 501 no Windows: o serviço faz a mesma pesquisa do Linux e pergunta também aos routers acima (até 3 saltos) e aos vizinhos do segundo, para encontrar o Bindnet do hotspot, ou do Wi-Fi, a que um telemóvel em partilha está ligado. Por experimentar no Windows.
- Compatibilidade: mesmo pedido `/discover/info`; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Fuso horário com preenchimento automático (2026-12-28)

- A lista de fusos passa a um campo onde se escreve para filtrar, com setas, Enter e Escape, no assistente e nas definições.
- Compatibilidade: só muda o painel; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Assistente: o passo do Wi-Fi pode sempre ser saltado (2026-12-28)

- Sem placa Wi-Fi utilizável (incluindo no Windows), o passo di-lo e segue; com placa, o botão passa a «Saltar, configurar depois», e saltar já não aplica dados de uma ida anterior.
- As terminações locais deixam de trazer `.local`, `.test` e `.example`: por omissão fica só o domínio, e cada uma pode ser removida no próprio cartão. Instalações já configuradas mantêm as que têm até serem removidas.
- Windows: concluir o assistente deixou de dar erro 501; aplicar o DNS reinicia o serviço.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Windows: painel nativo, janela de instalação e verificação (2026-12-28)

- O instalador do servidor leva o programa de computador: ícone na bandeja e janela nativa, que passa a ter as mesmas sete páginas e o mesmo aspeto da de Linux.
- A instalação mostra uma janela animada com os passos, em vez da consola.
- O instalador recusa portas ocupadas, dizendo por que programa, e só dá a instalação por feita quando `http://localhost` responde.
- A verificação de portas deixou de fazer a firewall perguntar, e o nome antigo «Bindnet (servidor sem Docker)», memorizado pelo Windows, é apagado.
- A janela de instalação e a do programa mostram o logótipo do Bindnet, também na barra de tarefas.
- Corrigido o `http://localhost` recusado: o nginx do Windows não aceita `include pasta/*` e não arrancava; os sites passam a ser incluídos um a um.
- **Por experimentar num Windows verdadeiro.**
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Primeiro arranque sem domínio nem senha predefinidos (2026-12-28)

- **Instalação nova abre um assistente em `http://localhost`**, só neste computador: utilizador, senha e domínio base. Ao concluir fica tudo ativo sem reiniciar à mão. Em Docker, Linux e Windows deixam de se gerar e mostrar senhas do painel.
- O domínio escolhido substitui `local.com` no painel, portal, nginx, DNS, certificados, aplicações e chaves de acesso. Instalações existentes continuam em `local.com`, sem assistente.
- `ADMIN_USERNAME`/`ADMIN_PASSWORD` passam a opcionais; há `BASE_DOMAIN` e `SETUP_PORT` (porta `8532`, só em `127.0.0.1`).
- Retirados o comando `bindnet-native credentials` e «Mostrar a senha do painel» da bandeja no Windows.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### APK pelo kxf (2026-12-28)

- `kxf bin build android` compila o APK e guarda-o em `~/kaxf-apps/releases/bindnet/`; `release.sh` não muda.
- Compatibilidade: sem impacto no protocolo entre nós; MIN_COMPATIBLE mantido em v0.1.0.0.

### Remover os dados ao desinstalar (2026-12-28)

- O desinstalador do KaxaFirme pergunta se os dados ficam ou são removidos. Ao escolher «remover tudo», o Bindnet sem Docker apaga os seus dados e o programa de computador apaga a sessão e a sua pasta; os ficheiros recebidos ficam.
- Compatibilidade: sem impacto no protocolo entre nós; MIN_COMPATIBLE mantido em v0.1.0.0.

### Instalação e remoção pelo KaxaFirme (2026-12-28)

- O assistente KaxaFirme passa a instalar logo o Bindnet sem Docker (pede a autorização de administrador) e a retirar o serviço ao desinstalar, mantendo os dados. Sem configuração no `kaxf.yml`: o programa traz a marca `kxf-self-service/v1` e responde a `kxf-setup` e `kxf-remove`. Exige um `kaxf` que a reconheça. Ainda não experimentado num Windows real.
- Targets com nome próprio; releases passam para `BrainsoftGIt/releases` com tag `{project}-{target}-v{version}`. Instalações anteriores continuam a ler o repositório antigo até serem reinstaladas.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Chat 66f34a99-aada-466a-910e-020f8fe245f3 (2026-12-28)

#### Binários e instaladores passam do make para o kaxf (2026-12-28)

- **O Makefile deixa de gerar binários e instaladores**: `kaxf bin installer desktop --build`, `kaxf bin installer native --build -p linux-amd64` (ou `windows-amd64`), `kaxf bin build remote-agent|native-window|phone-direct`. A preparação que o make fazia passou para o `kaxf.yml`.
- `make install` divide-se em `make deploy` (Docker) e `kaxf bin install desktop --build --reinstall`; `make uninstall` passa a `kaxf bin uninstall desktop`.
- Exige o `kaxf` com targets de scripts.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Chat 2af00c79-126f-48d5-a1a7-1ae6da9d5899 (2026-12-28)

#### Bindnet no Windows, sem Docker (2026-12-28)

- **Instalador para Windows pelo KaxaFirme** (`make windows-installer`): um serviço do Windows, numa conta sem privilégios, com o PostgreSQL, o backend, o DNS, o nginx e o painel.
- Janela com os passos da instalação e ícone na bandeja; o serviço e o atalho chamam-se «Bindnet» (antes a instalação corria sem nada à vista).
- Hotspot, VPN e túneis Pangolin não existem nesta versão ([SoT/native.md](docs/SoT/native.md)).
- **Por experimentar num Windows verdadeiro**: só foi compilado; a configuração do nginx e as migrações foram verificadas em Linux.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.


### Chat 6ec8211b-78b2-4ed5-a27b-fc442d6bf487 (2026-12-28)

#### O app pede sozinho a autorização que falta para o controlar sem cabo (2026-12-28)

- **Ao tirar o cabo, já se percebe porque é que o rato não entra**: se faltar a Acessibilidade ou «Deixar controlar», o app pede-o ao abrir ou por notificação e abre o ecrã certo do Android. Ligar é sempre a pessoa: o Android não deixa um app fazê-lo.
- **O computador diz o que falta** no ecrã desse celular, na janela e no painel.
- «Agora não» cala o pedido até haver um acordo novo.
- **Voltar a entrar num celular de ecrã apagado**: a janela pede o PIN ou a senha do Bindnet, que o acende. O bloqueio do próprio aparelho resolve-se no ecrã dele, com o rato. A partilha do ecrã já não obriga a confirmar outra vez no celular de cada vez que se fecha ou passa para o cabo.
- **Botão «Interagir»** na janela que mostra o ecrã de um nó: o rato e o teclado passam logo para ele; Esc devolve-os.
- **O telefone diz porque recusa os cliques** do computador quando o Bindnet ou as definições estão à frente, em vez de não fazer nada; e uma leitura incompleta das janelas deixa de os bloquear nas outras apps.
- Exige o app e o programa de computador novos. Compatibilidade: campo opcional `lacks` no `HELLO`; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

#### O rato só sai de um ecrã por onde a grelha mostra outro (2026-12-28)

- **Correção**: com um nó por baixo do segundo monitor, o rato saía dele também pela esquerda, e entrava nele pela borda de baixo e pela direita do computador principal. Agora passa só pela borda que une os dois ecrãs.
- **Muda o comportamento**: um nó que só está em diagonal deixa de se alcançar pela borda inteira; passa-se pelo canto, e só se não houver um ecrã a fazer a esquina.
- **Bordas sem saída não prendem o rato**: cada monitor tem as suas; no Windows passam a contar também num monitor mais baixo do que os outros (por experimentar num Windows verdadeiro).
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.


### Chat 8dd09c1e-58e0-4df2-bac3-04943035f9b7 (2026-12-27)

#### Projeção e controle: menos trocas de canal e sem paragens (2026-12-28)

- **O programa deixa de saltar entre dois canais que são o mesmo**: um celular no hotspot ligava-se a dois endereços do computador, pelo mesmo rádio, e contavam como meios diferentes.
- **Só muda de canal quando o outro prova ser mais rápido**, medido ao mesmo tempo e nas mesmas condições.
- **Mudar de canal já não para a imagem**, desde que o canal antigo ainda funcione.
- **O UDP já não cai com o ecrã parado**: a ligação das imagens acabava ao fim de 5 s sem nenhuma e levava os gestos com ela, também entre computadores.
- **Imagem, som e controle com o celular passam a ir por UDP** no hotspot e na rede local, cifrados como até aqui; sem UDP continuam por TCP. Exige o app novo.
- **Vídeo codificado na placa sem picos**: fazia uma imagem completa por segundo em vez de uma a cada 17 s. Em computadores Intel com Linux, instale `intel-media-va-driver-non-free`: metade do atraso por imagem e um quinto do processador.
- **Página inicial do app mais leve**: as linhas de ligação gastavam cerca de 60 % de um núcleo do celular a desenhar e passam a 25 %, com a mesma animação.
- **O celular deixa de gravar o ecrã para ninguém**: se a janela abrisse antes de o cabo estar pronto, o app continuava a gravar, mesmo depois de a fechar, e a imagem pelo cabo era recusada sem fim.
- **Fim do «Decoding error.» ao passar para o cabo**: a janela recebia ao mesmo tempo a imagem do app e a do cabo.
- **Serviços com menos privilégios**: o gateway e o painel passam de 14 privilégios do sistema para 3; o backend, o nginx e o DNS perdem 6, entre eles o de forjar pacotes de rede. Nenhum os pode voltar a ganhar.
- **Ver o ecrã do celular por Wi-Fi já não para segundos**: com pouco movimento, o programa segurava as imagens com a rede livre. Num minuto de ensaio passaram a chegar 2012 imagens em vez de 228, e os piores atrasos desceram de 3,2 para 0,2 s. Exige o app e o programa novos.
- **Ver o ecrã do celular com menos atraso**: perto do limite do codificador as imagens faziam fila dentro do aparelho. O app escolhe agora o maior tamanho com folga; num TCL T774H, o atraso típico desceu de 121 para 11 ms.
- **Pelo cabo, cada imagem mostra-se logo**: esperava pela seguinte, até 70 ms. Exige o app e o programa novos; sem eles continua como antes.
- **Numa rede fraca, o ecrã do celular já não se atrasa nem fica pixelizado para sempre**: o celular espera que uma imagem saia antes de codificar a seguinte e a qualidade recupera em segundos. Medido em simulação; por confirmar por Wi-Fi num aparelho.
- **Codificador do celular ocupado**: se outro app estiver com vídeo aberto e o tamanho for recusado, a imagem aparece mais pequena em vez de não aparecer.
- **Ver o ecrã deixa de recomeçar em ciclo**: depois de um soluço, a janela deitava fora as imagens acumuladas e pedia outra vez a imagem, o que criava novo soluço. No ensaio, 8 pedidos em 9 segundos passaram a 1. O app tinha um limite igual e foi alargado.
- Exige o programa de computador e o app novos; cada um melhora o seu lado mesmo que o outro seja antigo.
- Confirmado com um celular no hotspot: o UDP liga-se e mantém-se. Por confirmar numa sessão real: a imagem sem paragens e a latência.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.


### Cópias de segurança pelo KaxaFirme (2026-12-27)

- **O KaxaFirme pode guardar as cópias do Bindnet**: ao integrá-lo, cria sozinho uma regra diária. As cópias saem já cifradas e ele não as consegue abrir. As automáticas do Bindnet esperam enquanto ele cumpre e voltam, com aviso, se falhar.
- **Guarde a frase-passe**: se não houver nenhuma, o Bindnet cria-a e o painel mostra-a até confirmar que a guardou.
- «Voltar atrás» restaura também a partir das cópias do KaxaFirme.
- Quem já tinha o KaxaFirme integrado tem de ligar «Guardar aqui as cópias do Bindnet» em Integrações.
- Exige `migration`, `backend` e `frontend` novos, e um KaxaFirme com a mesma função.
- Compatibilidade: `MIN_COMPATIBLE` mantido em `v0.1.0.0`; ver [SoT/compatibility.md](docs/SoT/compatibility.md).

### Emparelhamento por código, canais do controle e VPN a pedido (2026-12-27)

- **Versão para ensaio com vários computadores: atualize todos os computadores e o app.** Por medir em aparelhos; ver [WORKSTATE.md](WORKSTATE.md).
- **Emparelhar passa a mostrar o mesmo código nos dois lados**; só depois de confirmado se trocam chaves, e o QR vale uma vez. Com um Bindnet ou app antigo não se consegue emparelhar de novo; os emparelhamentos que já existem continuam.
- **O app novo não abre os serviços pelo Pangolin**: enquanto não houver túnel cifrado até ao computador, recusa em vez de deixar o servidor ler. Funciona na rede local e pela internet direta.
- Controle: um canal por meio, gestos confirmados e repetidos sem duplicar, e ligação nova entre canais sem perder toques. A porta do cabo só aceita quem prova a chave.
- `vpn-egress` e `vpn-snx` só ficam ligados enquanto há VPN em uso (param ao fim de 10 minutos).
- `backend`, `nginx` e `gateway` passam a ter IP fixo na rede interna.
- fix(segurança): por uma ligação simbólica, um par conseguia criar ficheiros numa pasta escondida, como `.ssh`.
- 802.11w opcional no hotspot, desligado por omissão.
- Exige `migration`, `backend`, `frontend` e worker novos, reinstalar o programa de computador e atualizar o app.
- Compatibilidade: `MIN_COMPATIBLE` mantido em `v0.1.0.0`; ver [SoT/compatibility.md](docs/SoT/compatibility.md).

### Segurança e atraso entre computadores (2026-12-27)

- **Tudo o que vai de um computador a outro segue cifrado de ponta a ponta em todos os meios**, também pelo Pangolin, que deixa de poder ler serviços, ficheiros e pastas entre os dois ([o que ainda vê](docs/SoT/security.md#o-que-o-servidor-do-pangolin-consegue-ver)).
- **Com um Bindnet por atualizar do outro lado, os serviços e ficheiros deixam de ir pelo Pangolin**; na rede local continuam. Atualize os dois.
- O token do emparelhamento fica preso à ligação: copiado, não serve. Sem o certificado do outro nó não há túnel. TLS 1.3 obrigatório entre nós; um Android 8 ou 9 pode perder o acesso pela rede local.
- fix: um servidor errado num endereço antigo já não bloqueia avisos e envios; uma recusa só é definitiva se vier assinada pelo outro nó.
- **Internet direta**: fica com o caminho de menor atraso e muda sem cortar; a imagem, os ficheiros e os serviços deixam de fazer fila no router à frente do rato.
- Mudar a qualidade da imagem já não a para.
- O agente guarda até 4 MiB em cada sentido para os serviços de todos os nós, em vez de 32 a 64 MiB por nó.
- Exige reconstruir o `backend` e reinstalar o programa de computador; os sites do nginx refazem-se sozinhos. Por medir em aparelhos.
- Compatibilidade: ver [SoT/compatibility.md](docs/SoT/compatibility.md); `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Serviços entre computadores pela internet direta (2026-12-27)

- **Serviços web, ficheiros e pastas entre dois computadores** passam a poder ir pela internet direta: rede local, internet direta e gateway, por esta ordem e sem ninguém fazer nada. Só com «Internet direta» aceite pelos dois nos serviços e com o agente a correr nos dois.
- Um pedido que muda dados e fica a meio dá erro em vez de se repetir por outro caminho; antes podia repetir-se pelo gateway.
- Fora de casa, um endereço da rede local que não responde fica de fora 30 s, em vez de atrasar 3 s cada pedido.
- fix(segurança): um pedido já não consegue dizer por que entrada chegou; o nginx reescreve sempre `X-Bindnet-Entrance`, `X-Bindnet-Via-Gateway` e `X-Bindnet-Channel`.
- Os endereços da rede local tentam-se ao mesmo tempo (1,3 s no total) antes da internet direta; antes eram até 5 s cada um, e uma pasta desistia sem lá chegar.
- fix: um ficheiro enviado a outro nó já não aparece duas vezes quando a resposta se perde.
- fix(segurança): restaurar uma cópia já não reativa pastas partilhadas entretanto revogadas; depois de um restauro voltam a oferecer-se.
- fix(segurança): um pedido por uma entrada desconhecida conta como gateway, e um nó não consegue encher a memória do agente.
- As pastas oferecidas a um celular passam também pela internet direta; o gateway continua a depender do dono da pasta, e é o computador que o impõe.
- As cópias de pastas podem abrandar também quando só chega som.
- Os serviços dão a vez ao som também sem imagem nem gestos; ficam mais lentos enquanto toca.
- Um computador com serviços e «Internet direta» aceites passa a ter o agente a correr mesmo sem acordo de controle.
- Exige reconstruir o `backend` e reinstalar o programa de computador nos dois lados. Por confirmar atrás de NAT.
- Compatibilidade: rota nova e opcional; um Bindnet antigo continua pela rede local e pelo gateway; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Pastas do computador no celular (2026-12-27)

- **App Android**: uma pasta que o computador ofereça aparece, depois de aceite, na app Ficheiros e no seletor de documentos ([SoT/folders.md](docs/SoT/folders.md#7-o-celular)). Só computador → celular. A janela do computador ainda não mostra celulares ao partilhar. Ainda não experimentado num aparelho.
- Compatibilidade: rota nova só para celulares; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Menos memória e processador (2026-12-27)

- O estado do hotspot deixa de lançar processos (de perto de 100 para 7 por segundo): vem do kernel, da API do Docker e de um só leitor com cache.
- Uma pergunta repetida ao DNS deixa de sair para a internet: fica em cache até ao TTL.
- O DNS público passa a ser perguntado por TLS, com UDP só como último recurso.
- O Redis deixa de ser preciso (o `dns-provider` guarda tudo em memória).
- As listas de bloqueio do DNS ocupam cerca de 5,5 bytes por domínio e só se relê a que mudou (de 140 para 35 MB).
- `vpn-egress` e `vpn-snx` só ficam ligados com uma VPN em uso: arrancam ao primeiro pedido e param ao fim de 10 minutos (cerca de 12 MB a menos sem VPN).
- Os três nginx deixam de lançar um processo por núcleo: 4 na borda, 2 no gateway e no painel.
- O registo de auditoria e de crédito (CloverDB) ocupa menos memória, com os mesmos ficheiros (backend de 89 para 40 MB).
- O nginx de borda passa a 4 processos e o gateway e o painel a 2 (eram um por núcleo): menos memória, sem atrasar as páginas.
- O backend e o DNS recolhem a memória com menos folga; as listas de bloqueio passam a cerca de 4,3 bytes por domínio.
- `python3 scripts/resources/check.py` reprova acima de 50 MB ou 5 % de processador. O limite ainda não é cumprido.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Chat a46cc9bc-7c39-41af-b625-69da1b561fe8 (2026-12-27)

- **PIN ou senha no celular nunca pedem confirmação**: ou entram logo, ou o computador diz porque não (não definido, errado, longe, bloqueado), e o acordo que havia mantém-se.
- **Emparelhar pelo celular nos dois sentidos**: nova opção «Deixar o computador controlar este celular». Aceite no computador, nenhum dos lados volta a perguntar.
- **Canais no celular**: USB e Bluetooth aparecem sempre, com o estado e o tempo medido, em vez de só durante o uso.
- **Painel**: um separador aberto antes de uma atualização avisa que há versão nova.
- **PIN ou senha para entrar**, à escolha ou os dois: o PIN (4 a 12 algarismos) abre só a quem está perto, por rede local, cabo ou Bluetooth; a senha abre também de fora. Um acordo aberto com PIN não passa pela internet.
- **«Ajustar acordo» acabou**: em todas as plataformas escolhe-se só como entrar (PIN, senha, ou pedir e esperar). O sentido e a duração são os combinados ao emparelhar. Aceitar um pedido passa a ter «Aceitar» e «Só desta vez».
- **Ecrã externo no celular**: deixa de dizer que o celular não controla o computador quando já tem esse acesso.
- **Programa no Linux**: se o Docker estiver parado ao abrir, inicia-o, com a autorização do sistema.
- **Escrever no celular ligado por USB**: o teclado do ecrã já não encolhe. O teclado virtual do controle só existe enquanto se controla e sai 20 s depois do último gesto; a folha da senha abre por inteiro.
- **Data e hora nos históricos**, iguais em todas as plataformas: «Agora», «há 20 s», «22:34» se foi hoje e «20-10-2026 23:44» nos outros dias. As transferências do programa passam a mostrá-las.
- **Painel web redesenhado**: navegação por espaços (Visão geral, Rede, DNS, Sites, Nós, Ficheiros, Sistema), procura com Ctrl K, Centro (interruptores, pedidos, tarefas e novidades), **Visão geral** com o mapa vivo e todas as funcionalidades em ícones, e todas as páginas, a entrada, o assistente e o portal dos convidados com o mesmo desenho.
- Os acessos e senhas deste computador passam de Nós › Ligados para **Ecrãs**.
- Passam a pedir confirmação, entre outras: ligar ou desligar a VPN, escolher o país de saída, parar um túnel, remover a rede interna, revogar um certificado, limpar ou desligar o registo de pedidos, remover um horário ou um alvo do monitor e apagar um ficheiro guardado.
- **Históricos para os gráficos**: consumo por hora da semana, consultas DNS (só com o registo ligado), monitor e cópias de segurança. Migração `20261227230000_panel_history`; correr a `migration` antes de trocar o `backend`.
- App Android e janela nativa do Linux com o desenho novo.
- **Ferramentas novas no app**: Slides, Média e Ditar pela sessão de controle, e gravar áudio ou o ecrã a partir de «Captar», para enviar a um ou vários nós. O tempo em ms mostrado passa a ser só a ida e volta.
- **Avisos do celular no computador ([SoT/mobile.md](docs/SoT/mobile.md))**: ligados no celular, app a app, aparecem no painel, na janela do Linux e como aviso do sistema, com responder e dispensar. Códigos de verificação e conteúdo escondido no ecrã de bloqueio ficam no celular; nada é guardado.
- Janela do Linux: «Ecrãs» passa a chamar-se **Nós**, com os separadores Ecrãs, Câmara e Celular.
- **Placas do celular**: a câmara e o microfone de um celular emparelhado aparecem num computador Linux como dispositivos normais, «<celular> (Bindnet)», em reuniões, OBS e outros. Cada um tem a sua autorização, dada sempre no celular (só agora, 1 hora, sempre) e desligada por omissão. No app, **Ferramentas → Câmara no PC**; no painel, **Nós → Câmara e micro**; na janela do Linux, **Nós → Câmara**. A câmara aparece em todos os programas com o módulo v4l2loopback; sem ele, só nos que usam o PipeWire. Migração `20261228000000_mesh_phone_devices`.
- Placas e avisos do celular: molduras 90 a 95, rotas e campos novos, todos opcionais e sem efeito num Bindnet antigo.
- **Câmara no app Android ([SoT/mobile.md](docs/SoT/mobile.md))**: em «Captar», foto, vídeo curto, leitor de códigos que mostra antes de abrir e documentos em PDF, para um ou vários nós, como ficheiro ou pronto a colar. Pede câmara e microfone só no uso.
- **App Android com navegação nova**: barra Início · Ferramentas · Captar · Ficheiros · Nós, temas claro e escuro, mapa dos nós, lançador de funções em ícones e favoritos. O orbe liga e desliga (saiu o botão «Ligar») e os canais testam-se ao abrir o nó. Só interface.
- **O celular partilha pastas ([SoT/folders.md](docs/SoT/folders.md))**: em Ferramentas → Pastas escolhe-se uma pasta do celular, que o computador aceita no painel ou na janela e abre como se fosse local. As pastas oferecidas pelo computador passam a avisar com uma notificação. Escolhe-se por pasta se passa também pela internet direta (P2P) e pelo gateway.
- Corrigido: o celular não abria a pasta do computador na rede local («Não foi possível ler a pasta»). O agente instalado era antigo, porque deixara de compilar para macOS, e o Docker esconde o endereço do celular. **Precisa do agente novo**: reinstalar o programa de computador.
- **Partilhar uma pasta com vários nós ao mesmo tempo**, cada um com as suas permissões, o seu gateway e o seu prazo (janelas de Linux, Windows e web).
- Corrigido: a janela do Linux ficava em branco quando não havia pedidos à espera. Uma página que falhe mostra agora o erro com «Tentar de novo», e a causa fica no registo do programa.
- Corrigido: **o que o computador pedia ao aceitar um celular perdia-se** enquanto se comparava o código. Agora espera e aparece no celular para confirmar.
- O pedido do celular já vem na janela de aceitar do computador e não volta a aparecer depois. Pedidos em sentidos contrários juntam-se em vez de um apagar o outro.
- **O celular só mostra quem emparelhou com ele**: os outros computadores e celulares do seu computador ficam atrás do atalho «Vizinhos próximos».
- **Endereço P2P à vista em todas as plataformas**: no celular (emparelhar e Definições), no painel (Bindnets e Configurações) e nas definições do programa de Linux e Windows; copia-se com um toque. Por enquanto só informa: ainda não se emparelha por ele.
- **O que se decide ao emparelhar não volta como pedido**: um pedido de controle ou de ecrã só aparece se alguém o fizer de propósito, e a senha certa entra mesmo com um pedido por responder.
- **A procura ao emparelhar só mostra o que está à mão**: a mesma rede, o cabo USB ou uma rede por Bluetooth. Os resultados de outra rede ou de uma busca antiga deixam de aparecer.
- **Senha de cada nó à vista** na página dele, em todas as plataformas, e oferecida nos dois lados logo a seguir ao emparelhamento.
- **Capturas de ecrã do celular ([SoT/mobile.md](docs/SoT/mobile.md#capturas-de-ecrã))**: um aviso logo a seguir à captura envia-a ao computador ou copia-a lá, sem «Partilhar». Liga-se em Definições → «Oferecer capturas» e pede a permissão de ver imagens.
- **Ajustar acordos ([SoT/remote-control.md](docs/SoT/remote-control.md))**, em todas as plataformas: tirar parte do acesso vale logo e sem perguntar; acrescentar precisa da confirmação do outro lado. «Ver ecrã», «Controlar» e «Estender» sem acordo abrem esse ajuste em vez de mostrar um erro.
- **O primeiro emparelhamento deixa de ter campos de senha.** Depois de aceite, cada lado define a sua nos detalhes do nó: nova, ou uma já criada.
- Tirar «ver o ecrã» de um acordo acaba também a imagem que já estiver a ser vista. **Precisa do agente novo**: reinstalar o programa de computador.
- **O código de emparelhar aparece sozinho** logo que o pedido é aceite, em qualquer página do painel web e nas janelas de Linux, Windows e web, que antes não o mostravam. Fechado sem responder, fica nos pedidos.
- Janela do Linux: uma página já não fica em branco ao trocar de separador com uma barra presa.
- **Senha para entrar no celular** ([SoT/remote-control.md](SoT/remote-control.md)): em Nós, no app, define-se a senha com que o computador o controla, projeta nele e usa a câmara e o microfone sem confirmação no celular. O painel e as janelas de Linux, Windows e web pedem-na em cada pedido.
- **A senha abre também o ecrã externo**, entre computadores e com o celular.
- Exige reconstruir `backend` e `frontend`, reinstalar o programa de computador e o app; sem migração. Compatibilidade: campos `passwordProof` e `askId` opcionais; um lado antigo ignora-os e continua a pedir confirmação. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **Várias pessoas a controlar o mesmo computador, cada uma com o seu cursor** ([SoT/remote-control.md](docs/SoT/remote-control.md)): cada nó tem um cursor com nome e cor. Mover só mexe esse cursor; clicar, arrastar ou rodar usa o rato do computador, um de cada vez, e quem está sentado nele tem prioridade. A imagem é captada e codificada uma só vez para quem a vê com a mesma qualidade.
- **Controlam este computador** (Ecrãs, no painel e nas janelas): quem está ligado, com a sua cor, deixar uma pessoa só a ver ou encerrá-la sem tocar nas outras, e quantas podem estar ao mesmo tempo (4 por omissão). Com uma só pessoa nada muda. Migração `20261227220000_remote_view_only`.
- Exige correr a `migration`, reconstruir `backend` e `frontend`, reinstalar o programa de computador (com o agente) e o app. Compatibilidade: molduras 120 e 121 só para quem as anuncia; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **O que passa em cada canal**: o agente e o app dizem o tipo de conteúdo (controle, imagem, som, área de transferência, ficheiros, serviços) de cada canal aberto.
- **Controle remoto entre nós ([SoT/remote-control.md](docs/SoT/remote-control.md))**: um só rato e teclado para vários computadores e celulares, passando a borda do ecrã, com área de transferência partilhada. Na página nova **Ecrãs** arrasta-se cada nó para a sua borda.
- **Projetar o som: placa «Bindnet»** ([SoT/remote-control.md](docs/SoT/remote-control.md)): o Bindnet aparece nas saídas de som do computador (Linux) como mais uma placa. O menu novo **Som** (painel, bandeja e janelas) escolhe para que nós projeta e em que saídas daqui toca ao mesmo tempo; sem escolha, toca em todos os nós ligados. Cada nó aparece também como «<nome> (Bindnet)». No celular liga-se «Tocar aqui o som do computador», em Ecrã externo, e continua com o app fechado. O nó precisa da sessão de ecrã externo.
- **Ecrãs do app redesenhados**: Placas do celular (com a imagem da câmara e a onda do microfone), Ficheiros, envio de gravações e fotografias, Partilhar, Controlar o PC, Ecrã externo e Avisos no computador (ícones e procura nas apps). Botões lado a lado, menu de baixo mais leve e menos ecrãs que deslizam sem necessidade.
- Compatibilidade: sem impacto no protocolo entre nós (rotas novas só de leitura para o painel); `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Chat 8cdc391c-6889-4c8c-80b8-b66537b84057 (2026-12-27)

- **Internet direta (`p2p`)**: meio novo, aceite por omissão nas três sessões, novas e existentes, e que se desliga em cada nó; o Pangolin passa a chamar-se «Internet (Pangolin)». Liga os nós sem intermediário (QUIC), com o gateway só a apresentá-los, e volta ao gateway se falhar, onde ele é aceite. Migração `20261228000000_mesh_media_p2p`. Muda a regra de o rato e o ecrã não passarem pela internet sem escolha.
- **Configurações → Internet direta**: servidor STUN (Cloudflare por omissão; vazio desliga). Painel e janelas mostram o canal, o atraso e, quando não liga, o motivo.
- **Celular visto e controlado pelo app, sem cabo**: ecrã e som por `MediaProjection`, gestos por um serviço de acessibilidade.
- **macOS 13 ou posterior** (Intel e Apple): há agente, com rato, teclado, ecrã, som e área de transferência, dentro do programa de computador. No **Windows** cada monitor conta por si.
- **Som a partir de Windows e macOS**: vai para os nós escolhidos uma cópia de tudo o que toca (sem escolher a aplicação; continua a ouvir-se no computador). No Linux continua a placa «Bindnet».
- **Celular**: sem toques com a cortina de notificações ou outro painel do sistema à frente; o fim do monitor extra já não para a partilha.
- **macOS, Windows e o celular sem cabo não foram experimentados em aparelhos reais**, nem a internet direta atrás de NAT. Monitor extra não é prometido em Windows nem macOS. Guião em [docs/reports/2026-12-27-p2p-testes.md](docs/reports/2026-12-27-p2p-testes.md).
- Exige correr a `migration`, reconstruir `backend` e `frontend`, reinstalar o programa de computador e o app.
- Compatibilidade: campos, moldura e cabeçalho novos e opcionais; um Bindnet antigo não recebe `p2p` na lista de meios; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.


### Serviços como submódulos (2026-12-27)

- refactor: `services/<serviço>` passa a `services/bindnet-<serviço>`, igual ao repositório público de cada um, e as 12 pastas passam a submódulos (`git clone --recurse-submodules`).
- docs: cada serviço tem `README.md`, `AGENTS.md` e `CLAUDE.md` próprios, para um agente aberto só nele seguir as normas aplicáveis.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Consumo de recursos (2026-12-26)

- chore(infra): os healthchecks correm a cada 30 s depois do arranque, em vez de 5 a 10 s.
- chore(android): o Gradle parado sai ao fim de 15 min e liberta vários GB de memória.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Chat 368bce4c-2ce2-43c8-b620-fefdfc63f0f4 (2026-12-26)

- **Ecrãs em grelha**: este computador ao centro; clicar numa célula escolhe o nó e a modalidade (controle remoto ou ecrã virtual), arrastar move ou troca.
- **Cadeias de ecrãs**: o cursor passa de nó em nó na horizontal, na vertical e, pelos cantos, em diagonal, saltando os desligados. Dois nós que dividiam uma borda passam a estar em fila.
- **Cada ecrã na sua célula**: os monitores de um nó, e os deste computador, posicionam-se um a um. Migração `20261227000000_mesh_screen_cells`.
- **A mesma grelha na janela do computador**, que deixou de repetir o nome e o logótipo por baixo da barra de título.
- **Ladrilhos largos**: um nó pode ocupar várias células e entra-se nele a partir de cada ecrã ao lado. Migração `20261227030000_mesh_tile_span`.
- **Ecrã virtual na célula escolhida** (GNOME): fica junto ao monitor da célula vizinha, e não sempre à direita. O monitor extra fica criado enquanto durar a sessão de ecrã externo, mesmo com o telefone fora dele, e mudar a célula move-o; depois de encerrada a sessão ou de o programa reiniciar, só volta a ser posicionado após novo início de sessão no GNOME.
- **Janela nativa no Linux** (GTK 4 e libadwaita), sem navegador; sem elas abre-se a janela web de antes. Tem as cores, os ícones e o menu do Bindnet.
- **Janela nativa no Windows** (WPF, `make native-window`), com o WebView2 como recurso; experimentada só em Wine, ainda não num Windows real.
- **Pegas nos ladrilhos**: puxa-se um lado para o nó ocupar mais células, em vez dos botões «Alargar».
- **Ecrãs só com a grelha**; as senhas de acesso e quem usa este computador passaram para a página Bindnets (na janela do computador, para o separador Bindnet).
- **Entrar no ecrã virtual pela borda da grelha** (GNOME): quando o monitor não pode ser rearrumado, o ponteiro salta para ele a partir da borda certa e volta pela oposta; a passagem pelo lado onde o GNOME o deixou continua.
- **Velocidade do rato** ajusta-se logo ao clicar no nó, em qualquer modalidade, se houver sessão de controle; é uma barra que se puxa (25 a 400 %), com um botão para voltar à automática, em vez de uma lista.
- O monitor virtual (`Meta-0`) deixa de aparecer como monitor deste computador.
- **Clicar num nó** mostra o que se pode fazer com ele (controlar, projetar, alargar, trocar, retirar), nas janelas e nos painéis web.
- Exige correr a `migration` (`20261226230000_mesh_grid_cells` e as duas acima), reconstruir `backend` e `frontend` e reinstalar o programa de computador.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.


### Chat ed169779-68ff-4cac-9b4b-0597eb407180 (2026-12-26)

- **Regras de estrutura**: máximo de 150 linhas por ficheiro e 10 ficheiros por pasta, com subdomínios; `make check-structure` lista o que falta.
- **Reorganização por domínios**, sem mudar comportamento: backend (exceto `remotecontrol`) e Android divididos em subpacotes; worker, DNS, VPN e hotspot entraram no commit anterior.
- **Repositórios por serviço**: `manoxum/bindnet-<serviço>`, ainda não ligados como submódulos.
- **Documentação**: `SoT/` passou para `docs/SoT/`, com as referências atualizadas, e o `GEMINI.md` foi removido; o `RULE.md` passou para `docs/`, e na raiz ficam só README, AGENTS, CLAUDE e CHANGELOG.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.


### Chat f28621a4-4064-44a6-b238-f5e803e10aa6 (2026-12-26)

- **Controle remoto entre nós ([SoT/remote-control.md](SoT/remote-control.md))**: um só rato e teclado para vários computadores e celulares, passando a borda do ecrã, com área de transferência partilhada. Na página nova **Ecrãs** arrasta-se cada nó para a sua borda.
- **Emparelhamento de controle separado**: pedido, sentido (recebe, controla ou ambos), validade e fim próprios, sem tocar nos serviços nem nos ficheiros. Quem controla liga e desliga quando quiser, sem nova confirmação. Migração `20261226160000_mesh_remote_control`.
- **Ver o ecrã com som**: abre o ecrã do outro nó numa janela e controla-o ali. O app Android também vê e controla o computador; o celular é visto (sem som) e controlado por adb.
- **Vários canais ao mesmo tempo**: rede, cabo, USB e Bluetooth. O controle usa o mais rápido; os ficheiros passam para outro enquanto se controla e, com um só canal, deixam-lhe folga.
- **Agente em Rust (`services/remote`)**: vai dentro do programa de computador; `make install` compila-o em Docker. Usa a porta 8533/TCP. No Windows só foi compilado, não experimentado; no macOS não existe.
- Exige correr a `migration`, reconstruir `backend` e `frontend`, reinstalar o programa de computador e o app.
- Compatibilidade: rota nova e opcional (`/api/mesh/pairing/{id}/control`; um Bindnet antigo responde 404); `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **Imagem remota deixa de ficar pixelada**: débito até 20 Mbit/s no computador (era 8) e 12 no celular (era 6), a qualidade volta a subir depois de uma falha e as imagens grandes do celular já não saem cortadas. Exige reinstalar o programa de computador.
- **Monitor extra**: o celular ou outro computador passa a ser um monitor a mais do computador principal (Linux). Pede-se na janela da bandeja do computador principal (um celular ligado por cabo abre o app sozinho) ou no próprio aparelho, ao ver o ecrã.
- **Correção**: a opção «Monitor extra» não aparecia sem um controle ativo, e o rato saltava para o celular em vez de entrar no monitor novo.
- **Menos atraso no celular**: o descodificador de vídeo passa a usar o modo de baixo atraso do chip e as linhas do canal de controle têm prioridade. O agente regista no log do programa quando liga e desliga as bordas.
- **Senha de acesso remoto por nó**: quem souber a senha que definiu para o seu computador ou celular passa a controlar este computador sem precisar de aprovação. Define-se em **Ecrãs** (painel ou janela da bandeja); pede-se no painel, na bandeja e no app. Cinco erros bloqueiam 15 minutos.
- **Área «Ecrãs» reorganizada**: arranjo mais compacto, estado também em texto, melhor uso em ecrãs largos e com teclado.
- **Celular também por Bluetooth**: depois do primeiro contacto o app abre sozinho esse canal ao lado da rede e do USB. Exige o app novo e o programa de computador reinstalado.
- **Controle remoto na bandeja**: aba **Ecrãs** na janela e submenu no ícone. A janela deixa de ficar aberta com «O Bindnet da bandeja fechou» depois de uma reinstalação.
- **Correção**: o ecrã do celular voltava a travar e a encher-se de blocos com a primeira versão da melhoria de imagem.
- **Rede interna por SNX ([SoT/vpn.md](SoT/vpn.md))**: liga a um gateway Check Point e dá acesso às redes internas a este computador e aos dispositivos do hotspot escolhidos, em Rede local → VPN. Serviço novo `vpn-snx` e migração `20261226180000_snx_access`; exige correr a `migration`, construir `vpn-snx` e reconstruir `worker`, `backend` e `frontend`. Não testado contra um gateway real.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **Três sessões por emparelhamento**: serviços, ecrã externo e controle remoto, cada uma com a sua validade, que se terminam e acrescentam em separado, no painel, na bandeja e no app.
- **Ecrãs só para projetar**: um nó pode ser usado apenas como monitor, sem rato nem teclado.
- **Senhas de acesso centrais**: criam-se à parte e ligam-se a um ou vários nós.
- Exige correr a `migration`, reconstruir `backend` e `frontend`, reinstalar o programa de computador e o app.
- Compatibilidade: rota nova e opcional (`/api/mesh/pairing/{id}/display`); `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- Monitor extra: o ponteiro passa a ver-se sem clicar e a captura usa a placa gráfica (DMABuf), para o GNOME a gravar no próprio desenho também durante um arrasto (arrasto por confirmar num aparelho). Compatibilidade: v0.1.0.0 (sem alteração de protocolo).
- Velocidade do ponteiro por nó (painel, bandeja e touchpad do Android); num telefone o movimento passa a ir a 200 % por defeito. Canal Bluetooth: tentativa à parte e endereço anunciado mesmo com o rádio desligado. Compatibilidade: v0.1.0.0 (coluna nova com valor por defeito).
- **Todos os canais para tudo**: os serviços, os ficheiros e a VPN do celular passam a ir por USB, rede e Bluetooth ao mesmo tempo; se um cair, a ligação continua pelos outros. O controle remoto fica sempre com o canal mais rápido e os restantes desviam-se dele. Um canal que deixa de responder é trocado em cerca de meio segundo (eram 5 s). Exige reconstruir o `backend`, reinstalar o programa de computador e o app. Compatibilidade: v0.1.0.0 (função opcional; com um lado antigo usa-se o caminho direto).
- **Correção: projetar terminava a sessão do computador (GNOME)**: ao projetar pela segunda vez, o programa mudava a disposição dos ecrãs e o GNOME 50 caía. Agora só muda a disposição enquanto nenhum monitor extra tiver saído nesta sessão; nas vezes seguintes o monitor fica onde o GNOME o puser. Exige reinstalar o programa de computador. Compatibilidade: v0.1.0.0 (sem alteração de protocolo).
- **Correção: janelas «127.0.0.1 refused to connect»**: os testes do agente abriam o navegador verdadeiro e fechavam a página logo a seguir. Compatibilidade: v0.1.0.0 (só testes).
- **Projeção no Android em ecrã completo**: a barra do topo recolhe-se sozinha e a imagem ocupa o ecrã todo. Volta ao puxar da borda de cima ou com «Voltar»; como monitor extra, basta um toque. Exige o app novo. Compatibilidade: v0.1.0.0 (sem alteração de protocolo).
- **Senha e velocidade do rato ao emparelhar**: ao pedir ou aceitar um emparelhamento define-se logo a senha com que o outro nó entra neste computador e a velocidade do rato nele, no painel, nas janelas Linux, Windows e macOS e no app. No app escolhem-se também as sessões a pedir. Exige `backend`, `frontend`, programa de computador e app novos. Compatibilidade: v0.1.0.0 (sem alteração de protocolo).
- **Correção: o celular não reconhecia a revogação feita no computador**: ficava com o emparelhamento morto e era preciso desligar também nele. Agora confirma logo que o computador recusa um pedido, desliga a VPN, volta ao ecrã de emparelhar e avisa. Compatibilidade: v0.1.0.0 (sem alteração de protocolo).
- **O outro lado confirma sempre**: o controle remoto e o ecrã externo pedidos a um celular deixam de valer logo. A pessoa vê o pedido no app (diálogo ou notificação) e aceita ou recusa, e pode aceitar só para uma sessão.
- **Duração «Apenas a próxima sessão»**, em todos os painéis e no app: quando essa sessão termina, o acordo acaba e é preciso pedir de novo. Migração `20261227050000_mesh_single_session`.
- **Emparelhamento sem validade geral**: cada sessão tem a sua. Os prazos que já existiam passaram para as sessões (`20261227051000_mesh_validity_per_session`), por isso nenhuma dura mais do que o combinado. Exige correr a `migration`, reconstruir `backend` e `frontend`, reinstalar o programa de computador e atualizar o app.
- Compatibilidade: mesmas rotas e campos; um app antigo não sabe confirmar pedidos e tem de ser atualizado. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **Por onde cada sessão aceita ligações**: para os serviços, o controle remoto e o ecrã externo escolhe-se rede local, USB, Bluetooth e internet (gateway), vários ao mesmo tempo. Define-se ao emparelhar e muda-se depois, no painel, na janela do computador e no app; vale o que os dois lados aceitarem. Migração `20261227060000_mesh_session_media`.
- **Controle e ecrã pela internet**: sem canal direto, e só se os dois lados o escolherem, passam pelo gateway, cifrados de ponta a ponta. Vem desligado.
- **Canais e velocidade nos detalhes do nó**: o que passa agora em cada canal, nos dois sentidos, e o tempo de ida e volta, no painel e na janela do computador.
- **O nó como placa de som** (Linux): ao projetar para um nó, ele aparece como mais uma saída de som do computador. O som passa à frente da imagem na fila.
- **Imagem no Android direta ao ecrã** (`SurfaceView`) e cifra mais rápida no agente, para menos atraso.
- **Os dois maiores desafios do projeto**, latência com qualidade e segurança, ficam escritos em `AGENTS.md`, no `README.md` e em cada serviço.
- **Correção: o telefone ficava «À espera da imagem» e o toque não mexia o rato**: uma falha curta do Wi-Fi fechava a sessão do sistema no computador, e a imagem e o rato ficavam presos à espera dela. Agora a sessão aguenta 60 s sem canais e nada fica preso; se faltar a permissão no computador, o telefone diz isso.
- **Correção: adb por Wi-Fi contava como cabo USB** e o rato ia por esse caminho lento.
- **Terminal no painel**: página nova **Terminal**, com separadores para vários nós e teclas para o celular, sobre o SSH da malha que o dono já autorizou. Pede a senha do painel em cada abertura e, se estiver ligado, o segundo passo; não guarda senhas nem o que se escreve. Migração `20261227170000_mesh_ssh_host_keys`.
- **SSH da malha mais seguro**: a chave do outro nó e a do `sshd` deste computador ficam guardadas e uma diferente é recusada; retirar o SSH ou terminar o emparelhamento fecha as sessões abertas. A biblioteca `x/crypto` sobe de v0.33 para v0.56 (falhas conhecidas no SSH) e o backend passa a compilar com Go 1.26.
- **Correção: restaurar uma cópia de segurança falhava** por as tabelas do SSH da malha e dos meios por sessão ficarem de fora; agora vão na cópia.
- **App Android, lista de canais**: mostra também a internet direta (ligada, de reserva ou não aceite), o cabo USB e o Bluetooth, que faltavam por não terem endereço no emparelhamento.
- **Etiquetas dos canais (painel e programa do computador)**: ficam prontas para mostrar o que passa em cada canal; só aparecem quando o agente que as envia for instalado, e até lá a linha é a de sempre.
- Compatibilidade (terminal): dois cabeçalhos opcionais; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **Segurança, primeira varredura**:
  - Sair do painel termina mesmo a sessão, e por HTTPS o cookie nunca vai em claro.
  - Um aparelho do hotspot já não consegue passar por outro no portal.
  - Um pedido de emparelhamento falso já não apaga o que enviou a outro nó.
  - Com a área de transferência desligada para um nó, ele também não a lê.
  - Ligações paradas pelo gateway já não bloqueiam o agente, e um celular já não lhe enche a memória.
- Exige correr a `migration`, reconstruir `backend`, `frontend` e `gateway`, reinstalar o programa de computador e atualizar o app.
- Compatibilidade: campos opcionais e uma rota nova; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **Partilhar para a área de transferência** ([SoT/lan-tools.md](SoT/lan-tools.md)): ao partilhar entre celular, computador e outros nós escolhe-se «Como ficheiro» ou «Área de transferência», com texto, imagens ou ficheiros. Do outro lado toca-se em «Copiar» (também no aviso do sistema) e fica pronto a colar; quem quiser liga «Copiar sozinho». «Partilhar» do Android passa a perguntar o destino. «O que copiei» envia o que está copiado neste aparelho. O conteúdo apaga-se do Bindnet depois de copiado, ou ao fim de 24 horas. Migração `20261227070000_file_clipboard`.
- **Retirado o texto «Wake-on-LAN»** e «inventário» da descrição da área Rede local: a função já tinha sido removida.
- Compatibilidade: parâmetro `clip` e rota `DELETE .../files/shared/{id}` opcionais; um nó antigo recebe um ficheiro normal. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **Projetar o som: placa «Bindnet»** ([SoT/remote-control.md](SoT/remote-control.md)): o Bindnet aparece nas saídas de som do computador (Linux) como mais uma placa. O menu novo **Som** (painel, bandeja e janelas) escolhe para que nós projeta e em que saídas daqui toca ao mesmo tempo; sem escolha, toca em todos os nós ligados. Cada nó aparece também como «<nome> (Bindnet)». No celular liga-se «Tocar aqui o som do computador», em Ecrã externo, e continua com o app fechado. O nó precisa da sessão de ecrã externo.
- **Som no celular com Bluetooth ligado**: quando o computador era também a coluna Bluetooth do celular, o som projetado voltava para ele e não se ouvia. Agora sai no altifalante ou nos auscultadores. Compatibilidade: sem mudança (`MIN_COMPATIBLE` continua `v0.1.0.0`).
- Exige reconstruir `backend` e `frontend`, reinstalar o programa de computador (com o agente) e o app. Compatibilidade: moldura `SPEAKER` (47) só para quem a anuncia; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **Histórico de sessões**: quem controlou ou viu o ecrã, quando, quanto tempo, em que sentido, com que usos e por que canais, no painel, nas três janelas do computador e, para o que o celular fez, no app. Sem conteúdo; guarda 90 dias e pode limpar-se. Migração `20261227090000_mesh_session_history`.
- **Encerrar tudo**: acaba todas as sessões nos dois sentidos, revoga os acordos e desliga as senhas de acesso dos nós, mesmo com o outro lado sem ligação. As sessões em curso aparecem no topo dos Ecrãs.
- Exige correr a `migration`, reconstruir `backend` e `frontend`, reinstalar o programa de computador (com o agente) e o app.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **Avisos com o painel fechado (Web Push)**: em Monitor, cada dispositivo pode receber as novidades do sino sem o painel aberto, por categoria, com teste e lista dos dispositivos ligados. Passam pelo serviço de push do navegador, na internet, cifrados e só com um título geral. Sair do painel desliga-os. Migração `20261227150000_web_push`; exige correr a `migration` e reconstruir `backend` e `frontend`.
- **Correção: o painel nem sempre ficava instalável**: o service worker só era registado se o painel carregasse antes do fim da página. No Android, as notificações do sistema com o painel em segundo plano passam a aparecer.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **Segundo passo na entrada do painel**: código temporário do telefone ou chave de acesso (impressão digital, rosto, PIN), além da senha. Desligado até o ligar em Configurações, com dez códigos de recuperação de uso único.
- O programa de computador pede o código quando for preciso; um programa antigo mostra um aviso para atualizar.
- Quem perder tudo desliga o segundo passo no servidor: `docker compose --env-file .env.main exec backend backend second-step reset`.
- Exige correr a `migration` (`20261227110000_admin_second_step`), reconstruir `backend` e `frontend` e reinstalar o programa de computador.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **Vouchers ligados a um perfil, com subscrição por prazo ([SoT/hotspot-clients.md](SoT/hotspot-clients.md))**: na emissão escolhe-se o perfil, a duração e até quando o código pode ser usado. Resgatar outra vez o mesmo perfil soma o tempo; no fim o dispositivo volta ao perfil Padrão. Os vouchers já emitidos continuam a valer como crédito.
- **Trocar de perfil com um voucher pede confirmação**, no portal e no app, e o código não é gasto se a pessoa recusar.
- O painel mostra a subscrição do dispositivo e avisa antes de a terminar; um perfil com vouchers por usar ou subscrições ativas não pode ser apagado.
- **Correção**: um dispositivo bloqueado por falta de crédito, com configuração própria, ficava bloqueado mesmo depois de passar para um perfil sem crédito.
- Exige correr a `migration` (`20261227140000_voucher_profile_subscription`) antes do `backend`, reconstruir `backend` e `frontend` e reinstalar o app.
- Compatibilidade: campos novos e opcionais no portal do celular; um app antigo recebe uma mensagem a explicar. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **Repartilha entre Bindnets ([SoT/pairing.md](SoT/pairing.md#repartilha-abc))**: um Bindnet pode repassar a outro um serviço de um terceiro, se o dono o marcar «repartilhar» e ele próprio o escolher. O painel mostra de onde vem cada serviço («de C, por B»), o que se está a repassar e a quem, com um botão para parar. Só há um intermediário. Migração `20261227120000_mesh_relay`.
- Quem repassa vê o tráfego em claro; o painel avisa os três lados.
- **Segurança, muda o comportamento**: os vizinhos da rede local e os Bindnets emparelhados deixam de poder usar os túneis deste computador (recebem 403). Quem usava este computador como DNS na rede local, sem ser pelo hotspot, perde os nomes da malha.
- **Correção**: repor uma cópia de segurança falhava sempre, por faltarem na lista tabelas ligadas aos emparelhamentos.
- **Correção**: um aviso de mudança que chegasse durante outra sincronização perdia-se e esperava pelo ciclo de 10 s.
- Exige correr a `migration` e reconstruir `backend`, `dns-provider` e `frontend`.
- Compatibilidade: campo e cabeçalhos opcionais; um Bindnet antigo não repassa nem é repassado. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **Correção: o celular ficava no ecrã de projeção** depois de a sessão ser encerrada no computador. Agora sai logo e diz porquê.
- **Ecrãs: o nó guarda a sua célula** depois de a sessão acabar, no painel e nas janelas do computador. Aparece «Sem sessão» e só sai se for retirado à mão.
- **Som**: a placa «Bindnet» toca neste computador enquanto nenhum nó o puder fazer, e o celular fica à escuta sem ter de ligar nada.
- **Projetos** passa a ter página própria na janela redesenhada do Linux; as sessões em curso e o histórico ficam em Ecrãs.
- **Segurança**: «Copiar sozinho» só copia texto e imagem, com limite de tamanho e sem caracteres escondidos; ligar o segundo passo termina as outras sessões do painel; o conteúdo entre computadores segue por TLS com a CA do outro nó (149 MB/s em vez de 449 no mesmo computador); cada origem tem a sua própria fila antes de se identificar ao agente; e os serviços do celular só abrem com o nome do canal dos emparelhados.
- Exige correr a `migration`, reconstruir `backend` e `frontend`, reinstalar o programa de computador (com o agente) e o app.
- Compatibilidade: sem quebra com nós antigos; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **Pastas entre nós ([docs/SoT/folders.md](docs/SoT/folders.md))**: a pasta de outro computador aparece neste como local, em `~/Bindnet-pastas`, e abre-se, edita-se e grava-se com qualquer programa. O conteúdo fica na origem.
  - O dono escolhe a pasta, com quem, só ver ou alterar, e até quando; o outro lado aceita. Terminar corta no momento, a meio de um ficheiro.
  - Se a rede cair a gravar, continua quando voltar; se não voltar, o ficheiro fica em `~/Bindnet-não-enviados`.
  - Cede a rede à imagem e ao controle remoto.
  - Página **Pastas** no painel e nas janelas do computador. Ver a pasta de outro nó: Linux (FUSE), **Windows** (precisa do [WinFsp](https://winfsp.dev/rel/) instalado pela pessoa; o Bindnet não o traz) e **macOS** (NFS num socket local, sem extensões e sem porta de rede). **Windows e macOS só foram compilados, não experimentados em aparelhos.** Falta o Android e a pasta sincronizada.
  - Só pela rede local e pela internet direta; o Pangolin fica desligado para pastas até o dono o permitir, por partilha. Só leitura por omissão; as pastas aceites voltam a montar-se ao arrancar; há aviso quando a pasta partilhada tem `.env` ou chaves (não são escondidos).
  - WinFsp - Windows File System Proxy, Copyright (C) Bill Zissimopoulos — <https://github.com/winfsp/winfsp>. A exceção de licença dele só cobre software livre e o Bindnet ainda não tem licença declarada: resolver antes de distribuir.
- Exige correr a `migration` (`20261227160000_mesh_folders` e `20261228010000_mesh_folders_gateway`), reconstruir `backend` e `frontend` e reinstalar o programa de computador, nos dois nós.
Compatibilidade: rotas e campos novos e opcionais (um Bindnet antigo responde 404 e só a oferta falha); `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Substituição de sites pela API de integração (2026-12-26)

- **Domínio livre ou ocupado**: `POST /api/integrations/v1/sites/availability` diz às aplicações integradas (KaxaFirme) que site serve cada domínio e se pode ser substituído. O 409 da publicação traz os mesmos dados.
- **Substituir com confirmação**: o `PUT` de um site aceita `replace` com os sites confirmados. São desativados, os ficheiros ficam guardados e voltam se o nginx recusar o novo. Sites do Bindnet, aplicações integradas, `conf.d` e sites de outra integração são protegidos. Capacidade `site-replace`; exige reconstruir o `backend`.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **Publicar projeto ([SoT/projects.md](SoT/projects.md))**: o programa de computador encontra os projetos a correr (Vite, Next.js, Django, um contentor…) e, com um clique, dá-lhes um endereço HTTPS e um código QR para abrir no telefone. Separador **Projetos** nas três janelas e página nova no painel, em Desenvolvimento. Migração `20261227180000_dev_projects`.
- **Sem abrir o projeto à rede**: o que só atende em `127.0.0.1` chega ao nginx por um encaminhador na ponte do Bindnet. Só abre em redes privadas e nos celulares emparelhados; bases de dados, SSH e administração nunca se publicam.
- **Temporário por omissão**: três minutos depois de o projeto parar, saem o site, o DNS e o certificado. Pode fixar-se o endereço.
- Exige correr a `migration`, reconstruir `backend` e `frontend` e reinstalar o programa de computador. O app Android não muda.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.

### Chat 86475c8d-c6a5-4d7f-9f63-750293be0016 (2026-12-26)

- **Pesquisa e filtros nos sites do Nginx**: procura por nome, domínio ou origem (sem distinguir acentos; encontra também `server_name` em regex) e filtros por estado e origem, com contagem e «Limpar filtros». Ficam no endereço, por isso sobrevivem ao recarregar. Cada domínio passa a aparecer uma só vez por site. Exige reconstruir o `frontend`.
- **SSH da malha e programa de computador com erro 500**: a tabela `mesh_ssh_gateway` faltava onde a primeira migração do SSH já tinha sido aplicada antes de a incluir. Nova migração `20261226140000_mesh_ssh_gateway`; exige correr a `migration`.
- **Erro 502 no programa de computador**: enquanto o painel reinicia, diz que está a reiniciar e a tentar de novo. Exige reinstalar o programa.
- **Ícone na barra de tarefas (Linux)**: a janela do programa de computador aparecia sem ícone quando desenhada pelo Chrome. O endereço de abertura passa a ter um caminho fixo e o programa regista a entrada com o ícone. Exige reinstalar o programa.
- **Notificações no celular com resposta direta**: cada ficheiro que o computador envia mostra «Receber» e «Recusar», e o pedido de emparelhamento mostra «Aceitar» (com o ecrã desbloqueado) e «Recusar», sem abrir o app. Com a ligação ligada, os ficheiros são procurados de 10 em 10 s. A recusa fica só no celular. Exige o app novo.
- **Avisos paravam ao limpar o app dos recentes (TCL)**: o limpador do telefone forçava a paragem do app. Enquanto a ligação está ligada, o app deixa de aparecer nos recentes; abre-se pelo ícone.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.


### Segurança do banco e do login (2026-12-25)

- **Limite no login do painel**: no máximo 10 tentativas por minuto, depois 429 com `Retry-After`. Global, porque o `X-Forwarded-For` pode ser forjado. Exige reconstruir o `backend`.
- **PostgreSQL fora da `dbnet`**: o banco guarda a chave da CA e fica só na rede `proxy`; containers de outros projetos deixam de o alcançar. O nome `main.postgres.bindnet.dbnet` deixa de existir.
- Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.


### Chat 87c426f9-46a9-45ae-8c4c-e058f447ce2f (2026-12-25)

- **Celular Android emparelhado (`services/android`, [SoT/mobile.md](SoT/mobile.md))**: app que usa os serviços de um computador Bindnet em qualquer rede. Emparelha por QR, procura ou endereço; DNS e HTTPS por uma VPN local; canal direto ou gateway; ligação automática, favoritos, procura, tráfego, atalho nas definições rápidas e «Abrir no navegador» em cada serviço. Só em retrato, com o logótipo do Bindnet.
- **Libertar tudo ou parte**: ao aceitar um celular escolhe-se «tudo o que este computador resolve» (inclui `local.com` e serviços não expostos, e acompanha os novos) ou uma lista. Muda-se depois no emparelhamento. Migração `20261225140000_mesh_pairing_offer_all`.
- **Certificado do celular**: os serviços são mostrados com certificados assinados pela CA do computador, a mesma do hotspot, em vez de uma CA própria do celular que o browser não reconhecia. Um toque percorre as definições sozinho (serviço de acessibilidade, com autorização da pessoa) e só para na confirmação e no código do celular.
- **Obter o app por QR**: no painel, Bindnets → Obter o app mostra um QR por canal (gateway, IPs da rede local, Wi-Fi do Bindnet). O APK segue na imagem do `backend` (`services/android/release.sh`).
- **Procurar celular a partir do computador**: Bindnets → Procurar celular encontra na rede os celulares com o app aberto e sem computador, escolhe-se o que se liberta e o pedido é aceite no ecrã do celular. Sem rotas novas entre computadores; precisa do `backend`, do `frontend` e do app desta versão.
- **Procurar celular falhava com o app aberto**: com o Wi-Fi em poupança de energia o celular demorava mais do que os 0,7 s dados a cada endereço. O app mantém o Wi-Fi desperto enquanto está visível e a busca insiste até cinco voltas (cerca de 15 s).
- **Ficheiros entre o celular e o computador**: no app, «Ficheiros» (no Início) ou o «Partilhar» de qualquer aplicação enviam ao computador, onde se aceita; no painel, «Enviar ficheiro» no cartão do celular faz o contrário, com aviso no telefone. Até 128 MB por ficheiro, na rede local ou pelo gateway. Migração `20261225150000_phone_files`.
- **QR do Bindnet**: desenho próprio nas cores da marca, com o símbolo ao centro. O convite passou de 288 para cerca de 106 caracteres e o leitor do app foca continuamente, por isso lê-se bem mais depressa. O app continua a ler os convites antigos.
- **Ficheiros no celular, refeito**: enviar fotos, ficheiros, texto ou links; velocidade, tempo que falta, cancelar e tentar de novo; «Guardar os novos» de uma vez ou sozinho; miniaturas, procura, abrir, partilhar e histórico que fica guardado. Só muda o app.
- **Ficheiros: malha dentro de Enviar e Receber**: o separador «Malha» saiu. Em Enviar escolhe-se o destino (link ou QR, um computador, um celular, ou um celular de outro nó) e o que se largar, colar ou escolher segue logo, com progresso e «Repetir». Em Receber, o que espera aceitação fica no topo e escolhe-se a origem.
- **O celular na malha remota**: através do computador emparelhado, o app envia a outros computadores e celulares, traz o que eles partilham e, com «Receber da malha» ligado, recebe deles. Os serviços de outros nós aparecem agrupados por nó. Exige ter libertado «Tudo» ao celular. Migração `20261225160000_phone_mesh_files`.
- **Leitura do QR em ecrãs escuros**: a câmara media a luz pelo painel escuro e queimava o QR. O app passa a medir ao centro, com menos exposição, e a ler com o zxing-cpp; o QR tem menos módulos (correção M), verdes mais escuros e margem de 4 módulos.
- **Esconder o celular da rede**: interruptor no ecrã de emparelhar; escondido, nenhum computador o encontra.
- **Cantos menos arredondados** em todo o app.
- **Cópia de segurança**: inclui a permissão de VPN dos celulares (`mesh_mobile_vpn`), que impedia o restauro.
- **Ecrã de emparelhar do app redesenhado**: um radar com o logótipo procura o computador sozinho, os encontrados aparecem prontos a tocar, o QR fica como ação principal e o endereço abre numa folha à parte. Cabe sem deslizar.
- **Canais no app**: lista os canais até ao computador, quais funcionam, o tempo de resposta e o que está em uso.
- **VPN do servidor no celular**: o celular pede, o dono permite no painel e o tráfego sai pelos túneis do `vpn-egress`, com kill switch. Migração `20261225130000_mesh_mobile_vpn`.
- **Portal do hotspot no app**: separador «Wi-Fi» com saldo, cotas, movimentos, avisos e resgate de vouchers (código ou QR; um QR de caixa de receção abre no navegador). Pedidos assinados (`/api/mesh/pairing/{id}/portal*`), sempre por TLS, também com o celular bloqueado por falta de crédito.
- **Página Servidores Bindnet reorganizada**: um cartão deste servidor com a partilha e a visibilidade, e secções próprias para servidores e celulares, cada uma com as suas ações; o botão flutuante que tapava os cartões saiu. Só `frontend`.
- **Aspeto do painel revisto em todas as páginas**: cartões, tabelas, separadores, diálogos e botões com o mesmo desenho nos dois temas, e tudo a caber dos 320 px aos ecrãs largos (as tabelas dobram-se ou deslizam dentro da moldura). O menu lateral começa encolhido abaixo de 1024 px; as páginas de detalhe voltam à lista pelo cabeçalho; «Procurar celular» explica melhor o que fazer quando não encontra nada. Só `frontend`, sem impacto no protocolo entre nós.
- **Bindnet no computador (`services/desktop`, [SoT/desktop.md](SoT/desktop.md))**: ícone na bandeja e janela própria para aceitar ou rejeitar pedidos, enviar e receber ficheiros, e iniciar, reiniciar ou parar o serviço. Linux, Windows e macOS (no macOS sem ícone na bandeja).
- **`make install`**: implanta o Bindnet neste computador e põe o programa no menu do sistema. `make desktop-installer` gera os instaladores de todas as plataformas com o KaxaFirme.
- **Bindnet sem Docker ([SoT/native.md](SoT/native.md))**: instalador único para Linux (`make native-installer`) que corre os mesmos serviços no systemd, com a mesma rede e os dados em `/var/lib/bindnet`. O `worker` passa a saber usar o systemd (`BINDNET_RUNTIME=native`); em Docker nada muda.
- **Parar o hotspot demorava 30 s**: o gestor limpava tudo mas não saía, e era morto no fim da tolerância. Agora sai logo. Exige reconstruir o `hotspot`.
- **`make install-dev`** falhava por copiar um ícone que já não existe.
- Compatibilidade: campos e rotas novos são opcionais, sem quebra entre computadores; `MIN_COMPATIBLE` mantido em `v0.1.0.0`. `migration`, `backend`, `frontend` e `vpn-egress` têm de ser reconstruídos.


### Chat 6037456e-bbdb-4853-a0de-f41423c85903 (2026-12-24)

- **SSH da malha: «column "username" does not exist» ao guardar**: a migração `20261224000000_mesh_ssh` tinha sido aplicada sem as colunas da conta dedicada. Nova migração `20261224010000_mesh_ssh_account` (`ADD COLUMN IF NOT EXISTS` de `username`, `password_hash`, `host_user`, `start_dir`), segura em bases novas e antigas. `migration` tem de correr.
- **Perfis OpenVPN: teste automático, «Testar» e «Usar»**: um perfil `.ovpn` importado (incluindo os do VPN Jantit) é testado logo, com um túnel verdadeiro como os servidores; a tabela de perfis mostra o estado (Por testar / Na fila / A testar / Funciona / Falhou), o botão **Testar** (`POST /api/vpn/profiles/{id}/test`) e **Usar** (`POST /api/vpn/use` aceita `profileId`). O resultado fica no próprio perfil (`test`). `vpn-egress`, `backend` e `frontend` têm de ser reconstruídos.
- **VPN → Perfis: formulários em modal**: «Importar perfil» (botão no cabeçalho de *Perfis OpenVPN*) e «Novo/Editar perfil dinâmico» abrem num diálogo em vez de ficarem inline na página; a lista fica sempre à vista. Só `frontend`.
- **VPN Jantit: perfil com bandeira do país e remoção ao expirar a conta**: o país escolhido (ou o prefixo do servidor, `ca1` → CA) passa ao perfil, e a lista de localizações mostra a bandeira. O perfil guarda `expiresAt` (validade da conta: `JANTIT_ACCOUNT_DAYS`, 7 por omissão, **confirmar no Jantit**) e o `vpn-egress` apaga-o sozinho depois (verificação a cada 10 min).

### Chat 98cfbeca-bbf3-4449-9e03-24b2bd08830e (2026-12-23)

- **Serviços expostos na malha recebem o DNS original também em Origin e Referer**: o site de exposição já trocava o `Host` pelo do serviço original, mas o browser continuava a enviar `Origin`/`Referer` com o nome da malha (`flowkey.ahmed.bnet.com`) e apps com verificação CSRF/CORS respondiam «Este pedido não é aceite a partir desta origem» no login. O nginx gerado (`exposure/render.go`) passa a reescrever ambos para o nome do serviço original (também em zonas wildcard, mantendo o subdomínio). Preciso regenerar os sites de exposição (o backend refaz ao reiniciar/reaplicar). Teste `TestRenderRewritesOriginAndRefererToOriginalName`; sintaxe validada com `nginx -t`.
- **Ficheiros: enviar por relay do browser, painéis Enviar e Receber e histórico**: a página passa a duas colunas. **Enviar** já não carrega o ficheiro para o Bindnet: ao largar, colar (Ctrl+V) ou escolher ficheiros e pastas, o ficheiro fica no dispositivo e o link `/api/files/r/<token>` pede os bytes à aba do painel (canal SSE `GET /api/files/relay/events`) e passa-os em fluxo a quem descarrega, em blocos de 1 MiB com contrapressão (`PUT /api/files/relay/transfers/{id}`), com suporte a `Range`. Uma pasta descarrega-se em `.zip` gerado em fluxo, ou ficheiro a ficheiro pela página do link. Sem limite de 128 MB; **só funciona com a aba aberta** (partilhas de abas fechadas há mais de 2 min caducam). **Receber** reúne as caixas, os ficheiros guardados no servidor e o histórico de receções. Histórico permanente por secção na tabela nova `file_history` (migração `20261223220000`): partilhas e descargas (IP, bytes, concluído/interrompido) e receções por caixa; `DELETE /api/files/history?direction=` limpa. Fora desta versão: link público (Pangolin) e envio a pares para partilhas por relay (continuam nos ficheiros guardados). Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`. `migration`, `backend` e `frontend` têm de ser reconstruídos.

- **Ficheiros: escolher pastas sem o aviso de «upload» e sem diálogos nativos**: em Chromium, «Ficheiros» e «Pasta» usam a File System Access API (`showOpenFilePicker`/`showDirectoryPicker`, só leitura) em vez de `<input webkitdirectory>`, que o Chrome apresenta como «Upload N files to this site?». As partilhas guardam o handle e abrem o ficheiro só quando alguém o pede (o disco é lido na hora; se o tamanho mudou, não se envia). «Pasta» abre primeiro um diálogo do painel (`FolderPickerDialog`) que explica e aceita a pasta largada, o que dispensa qualquer pedido do browser; o pedido de permissão do próprio browser continua a ser nativo e não é personalizável. Outros browsers mantêm o `<input>`. O último `window.confirm` do painel (revogar token em Integrações) passou a usar o `ConfirmDialog`. Só frontend; `frontend` tem de ser reconstruído.

- **Ficheiros: partilhas sobrevivem a recarregar, link público e página do link nova**: com a File System Access API (e itens largados) a partilha guarda handles no IndexedDB e é retomada com o mesmo link ao reabrir o painel, repondo também as que um reinício do backend apagou (`POST /api/files/relay/shares` aceita `id` e `token`; 409 se outra aba a serve, 410 se foi retirada de propósito). Passa a haver «Permitir leitura» quando o browser pede permissão, e o aviso nativo «Reload site?» (`beforeunload`) foi retirado. Links de abas offline duram 7 dias e respondem 503 «em espera». **Link público pela malha (Pangolin)** por partilha (`POST /api/files/relay/shares/{id}/public`, rota `/api/files/pub/r/<token>` e location nova no gateway `_bindnet/files/r/`). **Página do link**: ocupa a janela toda, paleta calma, modos árvore/lista/grelha com miniaturas, pesquisa, ordenação, navegação por pastas, ecrã cheio e pré-visualização direta (imagem, vídeo, áudio, PDF, texto) por `?view=1` (CSP `sandbox`, fora do histórico); `?status=1` mostra «offline». A página Ficheiros passa a usar o espaço todo, com abas Enviar/Receber/Malha e soltar/colar em qualquer ponto. `backend`, `nginx`/gateway (site gerado) e `frontend` têm de ser reconstruídos.
- **Sincronização da malha em tempo real**: ao mudar a oferta de serviços, o backend avisa o par com `POST /api/mesh/pairing/{id}/changed` (assinado) e este sincroniza logo; ciclo de sincronização 30 s → 10 s e consulta de rotas do `dns-provider` 15 s → 5 s (rotas paradas só após 45 s). Um Bindnet mais antigo sem `/changed` fica no ciclo. Compatibilidade: rota nova opcional, ignorada (404) por versões antigas; `MIN_COMPATIBLE` mantido em `v0.1.0.0`. `backend` e `dns-provider` têm de ser reconstruídos.
- **Centro de notificações no painel (sino)**: tabela `panel_notifications` (migração `20261223230000`), `GET|POST|DELETE /api/notifications`, sino no cabeçalho com contagem, avisos no ecrã e notificação do sistema com o painel em segundo plano. Eventos de emparelhamento/malha (pedido, ativo, terminado, serviços oferecidos/retirados, par sem resposta/de volta) e de ficheiros (recebido, descarregado, de um par); os alertas existentes (monitor, consumo, cópias) também passam a aparecer no sino. Push com o painel fechado (VAPID) continua por fazer. `migration`, `backend` e `frontend` têm de ser reconstruídos.
- **Notificações: painel redesenhado e avisos que seguem o tema**: a gaveta agrupa por dia (Hoje/Ontem), tem filtros (Todas, Por ler, por tipo), ícone e cor por tom (ok/aviso/info) em vez do emoji no título, tempo relativo e estado vazio; os por ler ficam destacados enquanto está aberta e só são marcados ao fechar. Os avisos (`sonner`) passam a seguir o tema escuro/claro do painel (`ThemedToaster`). Só `frontend`.
- **Corrigido: a página do link de partilha aparecia vazia e escurecida**: o ecrã cheio da pré-visualização (`display:flex`) anulava o atributo `hidden` e cobria a página com uma camada desfocada; passa a valer `[hidden]{display:none!important}` (com teste). Só `backend`.
- **SSH pela malha com conta dedicada, aprovação por ligação e nó de confiança**: nova aba *SSH* em cada Bindnet emparelhado. O dono oferece o seu SSH a um nó com **utilizador e senha dedicados** (senha mostrada uma vez, guardada em hash `scrypt`) **mapeados a um utilizador do host** (nunca root) e a uma pasta inicial; o Bindnet corre um gateway SSH (`golang.org/x/crypto/ssh`, nova dependência do `backend`) que autentica a conta e abre a sessão no `sshd` do host como o utilizador mapeado, com uma chave própria que o dono autoriza uma vez; só passam sessões (shell/exec/sftp), sem redirecionamento de portas. **Cada ligação pede aprovação** no painel (sino e canais externos, 60 s; sem resposta, nega) e um **nó de confiança** dispensa-a. O outro lado abre uma porta local `127.0.0.1:<porta>` e usa `ssh -p <porta> <utilizador>@127.0.0.1`. Transporte: `GET /api/mesh/pairing/{id}/ssh` assinado com `Upgrade: bindnet-ssh`, com location nova no canal direto e no gateway. Migração `20261224000000_mesh_ssh` (`mesh_ssh_peers`, `mesh_ssh_requests`, `mesh_ssh_gateway`). `migration`, `backend`, `nginx`/gateway (sites gerados) e `frontend` têm de ser reconstruídos; o dono tem de pôr a chave do gateway no `authorized_keys` do utilizador mapeado.
- **Downloads do link de partilha com o nome e o formato originais**: os links de ficheiro passam a levar o nome no fim do caminho (`/api/files/r/<token>/<nome>?f=…`, e `…/pub/r/…`), por isso, se um intermediário perder o `Content-Disposition`, o browser guarda com o nome e o tipo certos (antes caía em `<token>.txt`). A location do gateway (`_bindnet/files/r/`) aceita o sufixo. Só `backend` e `nginx`/gateway (site gerado).
- **SSH pela malha: o utilizador do host equivalente é um select**: `GET /api/mesh/ssh/host-users` lista os utilizadores normais do host (uid ≥ 1000, com shell de login; sem root nem contas de sistema) lidos de `/etc/passwd` montado só para leitura no `backend` (`/host-passwd`, novo volume em `docker-compose.services.yml`); a aba mostra um select com o nome e a pasta pessoal, a pasta inicial sugere a do utilizador escolhido, e gravar recusa um utilizador que não existe no host. Sem o ficheiro montado, volta ao campo de texto. É preciso recriar o `backend` (e reiniciá-lo se o host criar utilizadores novos, pois o ficheiro é montado como ficheiro único). `backend` e `frontend` têm de ser reconstruídos.


### Chat 6f10c246-b6d3-46f2-b98e-3ee1a1d582ea (2026-12-23)

- **Canal funcional em destaque**: o cartão «Emparelhamento» lista cada canal testado (`GET /api/mesh/pairings/{id}/channels/status`: o outro tem de responder com a chave do emparelhamento), com o funcional destacado e no topo («funcional · N ms», «sem resposta» + motivo), atualizado de 30 em 30 s.
- **Cabeçalho duplicado**: a página de detalhe de um Bindnet repetia o nome e os endereços que o cabeçalho da aplicação já mostra; ficou só o cabeçalho da aplicação (e o botão «Bindnets» de voltar). Compatibilidade: só painel, sem protocolo; `MIN_COMPATIBLE` mantido em `v0.1.0.0`. `backend` e `frontend` têm de ser reconstruídos.

- **Repartilha por serviço (primeira etapa dos saltos A→B→C)**: ao oferecer serviços, o dono marca quais o consumidor pode repartilhar (`offerReshare`, subconjunto da oferta; caixa «repartilhar» em «Adicionar serviços»). Vai no pedido, na aceitação e no `status` assinado; coluna nova (`migração 20261223210000`). Ainda **sem efeito no tráfego**: repasse de rotas e encaminhamento no B não estão feitos. Compatibilidade: campo opcional, ausência = sem repartilha; `MIN_COMPATIBLE` mantido em `v0.1.0.0`. `migration`, `backend` e `frontend` têm de ser reconstruídos.

- **Ligar e desligar a malha por sentido**: cartão «Malha» na página Bindnets com *nos dois sentidos*, *só receber*, *só enviar* e *desligada* (`MESH_MODE` em `dns_config`, validado no `PATCH /api/dns/config`). Sem envio, o outro Bindnet deixa de usar os teus serviços (`authorize`), vê oferta vazia no `status` e `/discover/routes` responde vazio; sem receção, o dns-provider não consulta rotas e o backend remove os túneis. Emparelhamentos e termos não se tocam. Compatibilidade: efeito só local, sem mudança de protocolo; `MIN_COMPATIBLE` mantido em `v0.1.0.0`. `backend`, `dns-provider` e `frontend` têm de ser reconstruídos.

- **Reforço de canal**: num emparelhamento ativo, «Reforçar canal» (detalhe do Bindnet) acrescenta à mão mais um canal (`host:porta` ou gateway `https://`). Só é guardado depois de um teste que confirma que chega ao Bindnet emparelhado: o outro tem de responder ao `status` com a assinatura da chave do emparelhamento. Os canais acrescentados ficam à parte (coluna `mesh_pairings.manual_channels`, migração `20261223190000`) e a sincronização não os substitui; podem ser removidos. Rotas `POST|DELETE /api/mesh/pairings/{id}/channels`. Compatibilidade: sem impacto no protocolo entre nós (usa o `status` assinado existente); `MIN_COMPATIBLE` mantido em `v0.1.0.0`. `migration`, `backend` e `frontend` têm de ser reconstruídos.

- **Emparelhamento com exposição mínima antes de aceitar**: o pedido leva só identidade, chave pública, CA, termos (incluindo os serviços oferecidos) e **um único caminho de resposta** (o IP de origem para aquele canal, ou o gateway próprio se o pedido vai pelo gateway do outro). Os outros canais e o gateway só seguem depois de aceite, no `status` assinado. A resposta de `status` passa a ser assinada com a chave do emparelhamento e traz canais e CA, que só são aproveitados se a assinatura for válida (substituem os guardados). Nova rota pública `GET /api/mesh/pairing/identity`.
- **Canais voláteis**: um 4xx de um IP guardado só termina o emparelhamento se esse canal confirmar ser o Bindnet esperado (fingerprint); os outros canais continuam a ser tentados. Quando todos os canais de um emparelhamento ativo falham, o backend procura o fingerprint na rede (no máximo de 5 em 5 min) e só adota o novo endereço se o outro provar a chave do emparelhamento. Um Bindnet com a localização desligada não se reencontra assim (endereço à mão).
- **Correção do endereço do computador**: o backend corre numa ponte Docker (`10.91.0.x`) e anunciava/comparava os IPs do contentor. Passa a pedir ao worker os IPs reais e o IP de origem (`GET /network/host-addresses`); o nginx marca o canal (`X-Bindnet-Channel`) e o IP real vem de `X-Forwarded-For` no canal direto. Também corrige o acesso do browser local aos nomes que este Bindnet expõe (o pedido do computador vinha de `10.91.0.1` e era recusado). Compatibilidade: aditivo, sem quebra; `MIN_COMPATIBLE` mantido em `v0.1.0.0`. `backend`, `worker` e `nginx` (sites gerados) têm de ser reconstruídos/recriados.

- **Registos duplicados no emparelhamento**: um pedido novo do mesmo Bindnet (enviado ou recebido) passa a apagar os registos antigos dele que já não valem (recusados, cancelados, revogados e pendentes), e ao ativar-se um emparelhamento apagam-se os restos inativos do mesmo Bindnet. O ativo nunca é tocado; duplicados que já existam saem com «Remover registo». Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- **Pedir emparelhamento novamente**: no detalhe de um emparelhamento terminado (recusado, cancelado, revogado) há o botão «Pedir emparelhamento novamente», com os canais já conhecidos, além de «Remover registo».
- **Serviços do emparelhamento (aba Serviços)**: um Bindnet emparelhado mostra «A receber» (o que o outro oferece, com «Abrir») e «A partilhar» (o que eu ofereço) e «Adicionar serviços» para escolher mais dos meus serviços expostos (com «Marcar todos»). Nova rota `PUT /api/mesh/pairings/{id}/offer`; o outro lado vê a mudança na próxima sincronização. Compatibilidade: sem impacto no protocolo entre nós (a oferta segue pelos campos do `status` que já existiam); `MIN_COMPATIBLE` mantido em `v0.1.0.0`. `backend` e `frontend` têm de ser reconstruídos.

- **Busca não encontrava Bindnets na mesma versão**: as instalações correm `v0.1.0` (etiqueta das imagens) e o `MIN_COMPATIBLE` por omissão era `v1.0.1`, deixando cada nó abaixo do próprio mínimo. O padrão passa a `v0.1.0.0` e a comparação limita o mínimo à própria versão. Compatibilidade: `MIN_COMPATIBLE` alterado de `v1.0.1` para `v0.1.0.0` (correção). Bindnets sem versão anunciada continuam fora da busca.
- **Localização (interruptor na página Bindnets)**: `DISCOVER_VISIBLE` em `dns_config` (padrão ligada, vale na hora). Desligada, a busca na rede não encontra este servidor (`/discover/info?scan=1` → 404) e o emparelhamento não anuncia os seus endereços; só emparelha se o outro indicar o endereço à mão. Compatibilidade: aditivo, sem quebra; `MIN_COMPATIBLE` mantido em `v0.1.0.0`. `dns-provider`, `worker`, `backend` e `frontend` têm de ser reconstruídos.
- **`VERSION` com 4 segmentos** (`v1.0.1.0`), formato obrigatório também em `MIN_COMPATIBLE` e nos registos (`AGENTS.md`, `SoT/compatibility.md`). Compatibilidade: sem impacto no protocolo entre nós; a comparação trata segmentos em falta como 0.

- **Normativa de compatibilidade obrigatória para agentes**: `AGENTS.md` e `SoT/compatibility.md` obrigam todo agente a recalcular `MIN_COMPATIBLE` antes de concluir qualquer tarefa e a registar o resultado (histórico, linha `Compatibilidade:` no changelog e resposta final), mesmo sem quebra. Compatibilidade: sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1`.
- **Emparelhamento direto pelo nginx de borda**: o canal direto chamava `IP:8090`, porta que só existe em `10.91.0.1`, e falhava com «connection refused». Agora o pedido (e a troca de ficheiros) vai a `http://IP:80/_bindnet/pairing` com `Host: mesh-direct.bindnet.internal`, servido pelo novo site `bindnet-mesh-direct` gerado pelo `backend`. Os dois Bindnets têm de ter esta versão. Testado só com `go build`/`go vet` e `vite build`; o teste de ponta a ponta (duas bases Postgres) não correu.
- **Emparelhamento por busca**: o endereço deixa de ser editável e todos os canais anunciados (rede e túnel Pangolin) são enviados e guardados no emparelhamento (`channels` em `POST /api/mesh/pairings`).
- **Serviços partilhados**: caixa «Marcar todos» no diálogo de emparelhamento.
- **Controlo de compatibilidade entre versões** (`SoT/compatibility.md`, regra também no `AGENTS.md`): cada Bindnet anuncia a sua versão (`BINDNET_VERSION`, igual à etiqueta `VERSION`) e a mais antiga com que ainda interopera (`BINDNET_MIN_COMPATIBLE`, definida num só sítio: `MIN_COMPATIBLE` em `x-bindnet-compat` do `docker-compose.services.yml`, hoje `v1.0.1`) em `/discover/info`. A lista «Bindnets encontrados» mostra a versão e só oferece um Bindnet se cada lado alcança o mínimo do outro (mais novo ou mais antigo). Bindnets que não anunciam versão (anteriores a esta alteração) deixam de aparecer; se este nó não tem versão numerada (`latest`, `dev`) não há filtro. Novas colunas `discover_peers.version` e `min_compatible` (migrações `20261223170000` e `20261223180000`): `migration`, `backend`, `dns-provider`, `worker` e `frontend` têm de ser reconstruídos. Compatibilidade: `MIN_COMPATIBLE` definido em `v1.0.1` (o canal direto pelo nginx quebra com versões anteriores). Testado com `go test` (regra de compatibilidade), `go build`/`vet`, `docker compose config` e `vite build`; não numa busca real.


### Chat 6e64ac1a-e3d7-4504-ab4a-cfb6ec8b1b29 (2026-12-22)

- **Caixa de receção com pasta de destino** (Serviços → Ficheiros → «Receber de um telemóvel»): ao criar a caixa escolhe-se, ou cria-se, uma subpasta da pasta do host `BINDNET_HOST_FILES_DIR` (por omissão `$HOME/Bindnet`, montada em `/host-files` no `backend`). Cada ficheiro recebido continua na lista e é também copiado para essa pasta, sem substituir ficheiros existentes («nome (1).ext») e com o dono da pasta. O backend só escreve dentro dessa raiz (recusa `..` e ligações simbólicas para fora). Novas rotas `GET/POST /api/files/host-folders` e coluna `file_drop_boxes.host_folder` (migração `20261222235000_drop_box_host_folder`). `migration`, `backend` e `frontend` têm de ser reconstruídos e o `backend` recriado (volume novo). Testado só com `go test` e `tsc`/`vite build`, não numa caixa real.


### Chat df6896e9-9fbb-412d-97bb-9c3eab9c68f4 (2026-12-22)

- **Teste de servidores VPN**: depois de «Atualizar descoberta», o `vpn-egress` testa em segundo plano os melhores servidores ainda por testar (túnel real e sonda HTTPS, no máximo 2 em simultâneo, sem tirar o slot a clientes do hotspot) e o painel mostra «A testar…», «Funciona» ou «Falhou N×» (com o motivo) e o progresso na operação «Testar servidores VPN». «Repetir» passa a testar o servidor em vez de só retirar a espera. Detalhes em `SoT/vpn.md`. **Não testado em hardware** (só `go test -race`, `go vet`, `tsc`); o `vpn-egress` e o frontend têm de ser reconstruídos. Fica por corrigir o erro «invalid VPN Gate CSV» do VPN Gate.

### Chat 53213044-9b75-41e1-b787-edbf70a880ba (2026-12-22)

- **Ficheiros na malha e páginas de partilha novas** (Serviços → Ficheiros; `SoT/lan-tools.md`): (1) enviar um ficheiro a um Bindnet emparelhado ativo (fica pendente no outro lado até ser aceite) e marcar ficheiros como visíveis para os pares, que os guardam localmente; 128 MB, assinatura HMAC sobre nome/tamanho/SHA-256 (`files/peer_*.go`, `pairing/peer.go`); (2) «Link público» em ficheiros e caixas de receção, servidos pelo gateway da malha (Pangolin) em `/_bindnet/files/...`; (3) páginas públicas do ficheiro e da caixa redesenhadas (vidro, gradientes animados, largar-e-enviar com progresso, claro/escuro). Migração `20261222232000_file_peers`; backend, frontend e o gateway (re-render do nginx) têm de ser reconstruídos. Não testado com dois Bindnets reais.
- **Removido o Inventário** (Rede local → Inventário): página e rota `/inventory`, API `/api/inventory/*`, amostragem ARP, Wake-on-LAN (`/lan/neighbors` e `/lan/wake` do worker) e a tabela `lan_devices` (migração `20261222210000_drop_lan_inventory`; os nomes dados aos dispositivos perdem-se). A tabela deixa também de entrar nas cópias de segurança.
- **nginx de borda sem versão e com `Server: bnetweb`**: a imagem compila o módulo dinâmico `headers-more` (v0.42, fixado por commit) e o `nginx-migrate` (corre antes do nginx em cada `up`) acrescenta `load_module` ao `nginx.conf` do volume e `conf.d/01-bindnet-server.conf` com `server_tokens off` e `more_set_headers "Server: bnetweb"`. Se o `nginx -t` recusar isso, desfaz e o nginx arranca como antes. Validado num contentor descartável com o `nginx.conf` antigo do nginx-ui: o cabeçalho passa a `Server: bnetweb`.
- **VPN**: bandeiras (emoji) em todas as listas de países; o motivo real da saída do OpenVPN passa a constar no erro do servidor (ex.: `AUTH_FAILED`), em vez de «exited before probe».
- **Correções da VPN (testes e descoberta)**: (1) parar um worker (fim de um teste, rotação) cancelava o contexto e o `vpn-egress` gravava «context canceled» como falha do servidor, apagando o veredicto saudável, e daí todos os testes acabavam em «Falhou»; agora um cancelamento deixa de contar como falha. (2) A descoberta do VPN Gate falhava sempre com «invalid VPN Gate CSV» (aspas soltas nos campos livres do feed), por isso a lista só tinha os 20 do VPNBook; o parser agora tolera aspas soltas e linhas más (o feed real passou a dar 98 servidores). (3) A importação de `.ovpn` aceita `remote` com nome DNS (como os do VPN Jantit): fixa o IPv4 público que o nome resolve.
- **Perfis dinâmicos de VPN** (VPN → Perfis): além dos perfis `.ovpn`, um perfil agora é uma lista de fontes por ordem de prioridade (países e perfis `.ovpn` importados) mais os provedores públicos permitidos (VPN Gate/VPNBook). O dispositivo que o usa sai pela primeira fonte com servidor disponível e desce à seguinte se falhar. Nova política `ordered` no `vpn-egress` (a ordem entra na chave do túnel; o filtro de provedores só vale para fontes de país), tabela `vpn_dynamic_profiles` (migração `20261222230000_vpn_dynamic_profiles`, incluída nas cópias), `/api/vpn/dynamic-profiles` (CRUD; apagar um perfil em uso devolve 409) e política `dynamic` por dispositivo ou no padrão do hotspot; um perfil apagado deixa o cliente sem saída, nunca direto. A página de detalhe do dispositivo ganhou o cartão «VPN» para escolher o perfil.
- **Descoberta de servidores VPN em segundo plano**: «Atualizar descoberta» passa a responder logo (202) e corre no `vpn-egress` (`POST /vpn/providers/refresh`, estado em `GET /vpn/discovery`, `/api/vpn/discovery` no backend). Um provedor lento ou em falha já não descarta o resultado do outro (antes o tempo-limite de 30 s derrubava tudo e o painel mostrava «vpn-egress indisponivel»). O progresso aparece no painel «Operações» do canto inferior direito, portado por inteiro do kaxafirme-deploy (`components/tasks/`: `OperationsFeedback`, `useOperations`, arrastável, recolhível, logs, ETA), que continua a atualizar ao mudar de página ou recarregar. Sem o botão de cancelar duplicação (API de stacks do kaxafirme) nem o deslocamento dos toasts (aqui estão no topo).
- **VPN do hotspot** (Rede local → VPN), porte do `vpn-egress` do tomato-apk. Detalhes em `SoT/vpn.md`:
  - novo serviço `services/vpn-egress` (OpenVPN, até 8 túneis isolados por política, perfis `.ovpn`, descoberta VPN Gate/VPNBook, API HTTP de saída), IP fixo `10.91.0.30` na bridge `proxy`, volume `vpn_egress_data`, variáveis opcionais `VPN_EGRESS_TOKEN`/`VPN_EGRESS_IP`/`VPN_MAX_TUNNELS`;
  - política por dispositivo (própria > padrão do hotspot) em `vpn_settings` e `hotspot_device_vpn` (migração `20261222211000_vpn_policies`, incluídas nas cópias); o ciclo de 15 s do hotspot pede os túneis e manda ao worker encaminhar cada IP (`POST /vpn/steer/apply`, chains `BINDNET-VPN`/`BINDNET-VPN-DNS`, `ip rule` sem tocar na tabela principal);
  - kill switch: sem túnel o dispositivo fica sem internet, nunca direto; DNS dos clientes com VPN sai pelo túnel (perdem domínios locais e filtros);
  - painel: página VPN com Hotspot, Túneis, Perfis e Fontes.
  - **Não testado em hardware** (só `go vet`/`go test`, `tsc`, `docker compose config`); a imagem do worker e a do `vpn-egress` têm de ser reconstruídas.


### Chat 607ed170-831b-452d-a1d2-449872f24deb (2026-12-22)

- **Correções**:
  - `bindnet.local.com/portal` mostra o portal cativo também no próprio host: grava um cookie de sessão, e a raiz deixa de redirecionar para o painel.
  - «Sair» no admin deixa de travar a página. Antes, o login e o RequireAuth reenviavam um para o outro sem parar, com a sessão antiga ainda em cache.
  - A imagem do frontend garante permissões de leitura em `/usr/share/nginx/html`. Antes, o logótipo, o manifest e o `sw.js` davam 403 quando os ficheiros eram criados com umask restritiva.
- **API de integração v2: sites geridos pelo Bindnet** (`/api/integrations/v1/sites`, `dns-check`; `/status` passa a `version: 2` com `capabilities`). O KaxaFirme pede o site e o Bindnet faz o resto:
  - valida os campos;
  - gera o nginx (rotas com perfis, limites, websocket) sem aceitar configuração crua;
  - emite o certificado da CA, ou um curinga `*.<stack>` partilhado pela stack;
  - regista o site em `integration_sites` (migração `20261222200000_integration_sites`, incluída nas cópias);
  - remove o site com o certificado.

  Os sites escritos por versões antigas do KaxaFirme por `docker exec` são adotados, e as pastas `ssl/kxf-*`/`ssl/kaxafirme-*` órfãs são apagadas. Os certificados destes sites renovam-se sozinhos a menos de 30 dias do fim.
- **Áreas de trabalho e menu reorganizado**: o setup começa por escolher as áreas (Rede local, DNS e conteúdo, Desenvolvimento, Malha Bindnet, Serviços) e o menu, agrupado por área, mostra só as escolhidas. Nas Configurações podem ativar-se as restantes (`panel_config.PANEL_AREAS`, vazio = todas). O passo do hotspot só aparece com a Rede local.
- **CA por QR e perfil iOS**: o cartão de instalação da CA ganha o separador «Telemóvel (QR)», e `GET /api/mesh/ca.mobileconfig` serve um perfil de configuração para iPhone/iPad.
- **Convidados**: ecrã de convidado com QR do Wi-Fi no hotspot, e cartões de voucher com QR do Wi-Fi no PDF.
- **PWA**: o painel pode ser instalado (manifest, ícones, service worker que nunca guarda `/api`; só em contexto seguro).
- **Inventário e Wake-on-LAN** (Rede local → Inventário): dispositivos vistos na tabela ARP, com nome editável e fabricante, e magic packet pela rota validada do worker `POST /lan/wake`. Migração `20261222190000_lan_inventory`.
- **Filtro global de anúncios/rastreadores** (DNS e conteúdo → Filtros): listas por URL com allowlist, aplicadas pelo `dns-provider` depois das regras do plano. **Horários parentais**: um plano de conteúdo ou «sem internet» por dispositivo ou perfil em janelas semanais. Migrações `20261222191000_dns_global_filter` e `20261222193000_content_schedules`.
- **Consultas DNS em tempo real** (desligado por omissão, retenção configurável): registo por vista (host, container, LAN, hotspot) com bloqueios assinalados. Migração `20261222192000_dns_query_log`.
- **Diagnóstico**: simulação de rede má por dispositivo do hotspot (netem: latência, jitter, perda, limite; com expiração) e captura de pacotes `tcpdump` com download `.pcap` (máx. 120 s/100 000 pacotes, uma de cada vez). Migração `20261222194000_device_impairments`. **A imagem do worker tem de ser reconstruída** (passa a incluir `tcpdump`).
- **Estatísticas**: consumo diário por dispositivo do hotspot (gráfico por dia e top de dispositivos). Migração `20261222195000_device_daily_usage`.
- **Monitor e notificações** (Serviços → Monitor): alvos HTTP(S)/TCP com histórico de mudanças. Avisos por ntfy e/ou Telegram para alvos em baixo, dispositivo novo na rede, consumo diário alto e cópias de segurança falhadas. Migração `20261222196000_monitor_notify`.
- **Partilha de ficheiros** (Serviços → Ficheiros): ficheiros até 128 MB no MinIO, com link/QR público por token, e caixas de receção temporárias para enviar de um telemóvel sem login (`bindnet.local.com/enviar/<token>`). O backend passa a receber `MINIO_ROOT_USER`/`MINIO_ROOT_PASSWORD`. Migração `20261222197000_shared_files`.
- **Cópias de segurança** (Sistema → Cópias de segurança): exportação cifrada (`.bnbk`, AES-256-GCM e PBKDF2) das tabelas de configuração, restauro transacional com cópia automática do estado anterior, e cópias agendadas com retenção para o MinIO local, WebDAV e Google Drive (fluxo OAuth de dispositivo, `drive.file`). Depois de restaurar é preciso reiniciar o backend. Migração `20261222198000_backups`.
- **Links de pré-visualização**: recursos Pangolin geridos podem ter validade (1 h a 30 dias); o backend remove-os do Pangolin ao expirar. Migração `20261222199000_resource_expiry`.
- **Pedidos HTTP** (Desenvolvimento): inspetor dos pedidos que passam pelo nginx de borda, também os das apps do KaxaFirme. Log JSON ligado/desligado por `conf.d/bindnet-request-log.conf`, com filtros por host, caminho e estado.
- **Navegação por cards**: o menu lateral e o menu móvel deram lugar à página **Início** (`/`), com as funcionalidades das áreas ativas em cards por área, pesquisa e acesso recente. O cabeçalho mostra «Início › Grupo › Página» e o Dashboard passa a «Visão geral» (`/overview`).
- **Atenção, MinIO**: a imagem `aistor` do stack, sem licença, recusa todas as operações S3. A partilha de ficheiros e as cópias no MinIO local só funcionam depois de instalar uma licença ou trocar para um fork compatível (por exemplo `pgsty/silo`, validado com o cliente S3).
- O nginx do frontend ganha locations próprias para `/api/files` (128 MB, sem buffer) e `/api/backup` (64 MB).


### Chat c3332af8-a42f-42db-b14f-fd0f2d08caa7 (2026-12-22)

- **Nginx de borda no lugar do nginx-ui**: o serviço `nginx-ui` passa a `nginx` (imagem própria `services/nginx`, nginx oficial Debian, mesmo volume `nginx_config`). Os certificados emitidos são gravados direto em `/etc/nginx/ssl/<nome>/` (fim do sync por API/`database.db` do nginx-ui e das credenciais `NGINX_UI_*` nas Configurações). Nova página **Nginx** no painel, também em `https://nginx.local.com`: listar, editar, ativar/desativar e remover sites, `nginx -t` e recarregar, sempre com reversão se o nginx recusar. O site `nginx.local.com` antigo (destino `127.0.0.1:9000`) é atualizado no arranque se não foi editado. O worker procura `nginx` (e o legado `nginx-ui`).
- **Zero exposição de portas**: só o nginx publica 80/443. Saem `NGINX_UI_PORT` (9080) e `POSTGRES_PORT` (9054); o backend fica publicado só em `10.91.0.1:8090` e o frontend escuta só em `10.91.0.1:9090`. Exceções do `network_mode: host`: DNS 53, DHCP e `DISCOVER_PORT`.
- **Integrações → Aplicações**: lista as aplicações compatíveis (KaxaFirme primeiro), detecta pela rede `wnet` (etiquetas `io.bindnet.app*`, ou o frontend de um KaxaFirme antigo) as que têm deploy sem integração e oferece **Integrar**: domínio `<app>.local.com`, certificado da CA local, site no nginx e, para o KaxaFirme, um token de integração vitalício (revogável) entregue automaticamente no endpoint de emparelhamento da aplicação. Migração `20261222173000_app_integrations`.
- **Setup inicial e `.env` mínimo**: `.env.example` fica só com bootstrap e segredos. O assistente ganha o passo «Sistema» (fuso horário e malha de descoberta: `DOMAINS`, nome do nó) e termina em `POST /api/setup/complete`; o fuso fica em `panel_config.TZ` (o `TZ` do ambiente só é importado uma vez). A zona local padrão passa a `local.com,local,test,example`.
- **Migração do nginx (`nginx-migrate`)**: job one-shot antes do `nginx` em cada deploy. Retira, pela rota fixa do worker `POST /edge/retire-legacy`, o container órfão do `nginx-ui` que mantinha 80/443 ocupadas ("port is already allocated"), passa os `proxy_pass` com nomes fixos a resolução por pedido (um nome que não resolve deixa de impedir o nginx de arrancar) e põe em quarentena qualquer site que ainda falhe o `nginx -t`. O serviço `nginx` passa para `docker-compose.services.yml`.
- **Pendente**: o emparelhamento direto entre Bindnets na LAN e a CA remota ainda contactam `http://<peer>:8090`, que deixou de estar acessível fora do host; até passarem pelo nginx (porta 80), só o canal pelo gateway Pangolin funciona entre máquinas.


### Chat be907204-2db6-4101-8d97-a2be46a7bbca (2026-12-22)

- Emparelhamento mútuo entre Bindnets: juntar um Bindnet à malha passa a ser um pedido que o outro lado tem de aceitar. Ao pedir e ao aceitar cada lado escolhe se o outro pode usar os seus serviços (e quais dos expostos), se quer usar os dele (só entrada, só saída ou bidirecional) e a validade (vale a menor). O emparelhamento aparece nos dois painéis com o estado real (pedido enviado/recebido, ativo, sem contacto, expirado, recusado, cancelado, revogado por mim/pelo outro) e qualquer lado pode revogá-lo. Chave partilhada X25519, pedidos assinados (HMAC) e código de verificação de 6 dígitos. Migração `20261222160000_mesh_pairings`.
- **Mudança incompatível**: peers configurados sem emparelhamento deixam de trocar rotas e serviços; não há trânsito (cada nó só anuncia os seus nomes oferecidos a cada par). Os sites expostos na malha e o gateway Pangolin exigem o token de um emparelhamento que ofereça o nome pedido, também na LAN e no hotspot (só o próprio computador passa sem token); os túneis verificam o certificado do outro nó com a CA recebida no emparelhamento. A opção «Vizinhos remotos» da malha de descoberta deixou de existir.
- Túnel Pangolin como entrada do Bindnet: no Overview do nó local escolhe-se um recurso Pangolin (HTTP, sem SSO) como endereço público; o backend cria o site `bindnet-mesh-gateway` e aponta o recurso para ele. A URL é anunciada aos vizinhos (busca, `/discover/info` e cada rota, propagada pela malha), e o túnel local de cada vizinho usa-a como caminho de reserva quando nenhum canal direto responde, ou como único caminho quando o nó está remoto. Um Bindnet pode ser adicionado (ou ganhar um canal) pela URL do seu gateway (`https://dominio`). Migração `20261222150000_mesh_gateway` (`mesh_gateway`, `discover_routes.owner_gateway`, `mesh_tunnels.gateway`, `discover_peers.gateway`).
- A busca de Bindnets passa a identificar o servidor pelo fingerprint: os vários IPs em que o mesmo servidor responde aparecem num só cartão, com escolha do IP a usar, e o próprio nó deixa de aparecer.
- Servidores já configurados só voltam a aparecer na busca com os IPs que ainda não são canais; servidores diferentes com o mesmo nome são assinalados.
- Peers diretos com o mesmo fingerprint aparecem como um único servidor na malha; desvincular remove todos os seus endereços.
- A malha passa a ter vários canais por peer: ao adicionar um servidor encontrado, todos os seus IPs são registados; o nó local escolhe o canal principal (mantém o atual, senão o mais rápido) e cada rota guarda todos os canais, com o DNS a passar ao seguinte quando um não responde (o que falhou fica no fim durante 30s); o painel permite adicionar canais e mostra o canal em uso.
- A aba Serviços do nó local tem pesquisa pelo nome do serviço ou pelo nome exposto na malha.
- Corrigido o erro `open /nginx-config/sites-enabled/...: no such file or directory` ao expor um serviço (e no provisionamento dos sites locais): os symlinks absolutos do nginx-ui passam a ser seguidos dentro da montagem do backend.
- Nomes de outros Bindnets (`flowcore.ahmed.bnet.com`) deixam de resolver pelo DNS do Wi-Fi/hotspot de outro nó (ex.: `192.168.15.1`): o worker regista no `bn-dns` também a raiz da malha (`~bnet.com` para `xcosta.bnet.com`), e o `systemd-resolved` passa a enviá-los só ao `dns-provider` local.
- Aba Certificado de um Bindnet remoto com as mesmas funções da local (baixar a CA, instalar neste computador, passos e comandos por sistema). A CA remota passa a ser obtida pelo backend (`GET /api/mesh/peers/ca`, restrito a peers conhecidos): o pedido direto do browser a `http://<peer>:8090` era bloqueado como conteúdo misto ("Não foi possível buscar a CA deste servidor").
- Serviços de um Bindnet remoto podem ser abertos numa nova aba (nome clicável e botão «Abrir»).
- Túnel local para os Bindnets remotos: os nomes de outro nó resolvem para um IP deste nó e o nginx local reparte os pedidos pelos canais (IPs) desse nó, com failover, terminando o TLS com a CA local (o browser deixa de precisar da CA do nó remoto). Sites `bindnet-tunnel-<zona>` reconciliados a cada 20s a partir das rotas; tabela `mesh_tunnels` e coluna `discover_routes.next_hops` (os canais deixam de viver só em memória); `GET /api/mesh/tunnels`.
- Instalar a CA de um Bindnet remoto (aba Certificado) já não substitui a CA deste nó: cada CA é instalada com caminho (`bindnet-ca-<impressão>.crt`) e apelido NSS próprios; antes, a CA remota apagava a local e os sites locais deixavam de ser confiáveis.
- Os serviços expostos na malha passam a ser anunciados aos vizinhos (o `dns-provider` relê `mesh_exposures` a cada ciclo) e aparecem nos Serviços do nó nos Bindnets remotos; antes só aparecia a zona da malha.
- Corrigido "falha ao emitir o certificado ...: sql: no rows in result set" na primeira exposição de um nome (e no provisionamento dos sites locais): a emissão do certificado devolvia um erro antigo por sombreamento de variável, apesar de o certificado ter sido gravado.
- Serviços do tipo zona (`*.serviço`) também podem ser expostos, manual ou automaticamente: `nome.zona` e `*.nome.zona`, com cada subdomínio levado ao subdomínio correspondente do serviço.
- Novo: expor um serviço local na malha com um nome à escolha (`<nome>.<zona da malha>`), com certificado da CA local e site nginx gerado e validado; exposição automática opcional de cada serviço sob um TLD local como `<subdomínio>.<zona da malha>`.

### «Parar» para mesmo tudo, e poupança de memória do programa (2026-12-31)

- Corrigido: «Parar» no programa nativo só parava o Docker/systemd, nunca o agente remoto (Rust) — o nó continuava visível e acessível na malha (hotspot, controlo remoto, ecrã). Agora `Agent.Halt()` fecha também o agente, esquece o estado em cache e fica marcado como parado até «Iniciar» explícito (o marcador sobrevive a um reinício do programa).
- Novas paragens parciais: só o remoto, só o hotspot, e encerrar todas as sessões avisando cada par antes (`end_all_sessions`, reaproveita o caminho já testado de perda de ligação). Interface completa com as quatro opções num único diálogo no Linux; Windows e painel web ainda por ligar a um botão (métodos já existem).
- Fora de propósito: Android (nunca liga/desliga o Bindnet deste computador) e o painel web central (fala só com o backend; quem para a pilha é sempre o programa local).
- Reduzido o consumo de memória do programa Go: o agente embutido e o `adb` deixam de ser lidos inteiros para memória a cada reinício do agente (streaming + memorização por pasta), e os embeds por sistema/arquitetura ficam separados em vez de incluir sempre as duas arquiteturas. Medido: binário -7,3 MB; sobrecarga de memória por reinício do agente -47%; custo por reinício de ~20ms para ~12µs.

### Chat a9fe1fbd-6a20-4add-8c70-bbdade6c91aa (2026-12-19)

- Corrigida a disputa do NetworkManager pela interface virtual `ap0` durante a criação do hotspot, preservando a ligação Wi-Fi cliente e reservando a interface do AP antes do arranque.
- Falhas na preparação das interfaces agora impedem o arranque; adicionados testes de regressão e atualizada a documentação operacional.

### Chat 89829d06-01b4-4986-8742-ea07554d1423 (2026-12-09)

_(reserved — no entries yet)_

### Ecrãs: no GNOME, autorização única na instalação (2026-12-28)

- No GNOME, o instalador explica o que se autoriza e, com o sim da pessoa, escreve `gnome-direct-access` na pasta do programa. O agente passa então a falar direto com o compositor (rato, teclado, ecrã e monitor extra) e o GNOME deixa de perguntar; fica só o aceitar ou recusar entre Bindnets. Apagar o ficheiro revoga. Sem o ficheiro, noutro ambiente ou se a via direta falhar, tudo continua pelos portais. Ainda por ensaiar numa sessão real.
- Compatibilidade: só muda como cada computador fala com o próprio sistema; um agente ou instalador antigo continua pelos portais. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- Uma sessão que o GNOME fecha (ecrã bloqueado, «Parar», autorização retirada) é largada logo, e a captura do ecrã deixa de poder ligar-se a outra fonte. Depois de desbloquear reabre sozinha; depois de «Parar» só com um pedido novo. Desinstalar apaga a autorização.

# Propostas de desenho

Aqui nascem as alterações de desenho, antes de qualquer código. A regra está em
[admin-panel.md](../../SoT/admin-panel.md#alterações-de-desenho): 1 a 3 propostas, e o utilizador escolhe.

O método completo, pronto a levar para outro projeto, está em [guia-de-propostas.md](guia-de-propostas.md).

Cada pasta chama-se `<data>-<ecrã>`. Abra o `index.html`: traz todas as propostas num só ficheiro, sem servidor nem internet.
Edita-se em `proposta-?.html` e `shared/`, e volta a juntar-se com `python3 docs/propose/designer/join.py <pasta>`.

| Pasta | Ecrã | Propostas | Escolha |
|---|---|---|---|
| [2027-01-01-detalhe-do-no](2027-01-01-detalhe-do-no/index.html) | Página de um nó (`/bindnets/<nó>`) | [A](2027-01-01-detalhe-do-no/proposta-a.html): separadores, um assunto de cada vez · [B](2027-01-01-detalhe-do-no/proposta-b.html): lista simples com painel ao lado · [C](2027-01-01-detalhe-do-no/proposta-c.html): os dois computadores lado a lado · [D](2027-01-01-detalhe-do-no/proposta-d.html): topo da C, separadores da A, painel lateral da B | A, B e C: o utilizador escolheu uma parte de cada; a D junta-as e foi **aprovada** em 2027-01-01 |
| [2027-01-01-utilizadores-remotos](2027-01-01-utilizadores-remotos/index.html) | Utilizadores remotos (página nova) | [A](2027-01-01-utilizadores-remotos/proposta-a.html): lista à esquerda, utilizador à direita · [B](2027-01-01-utilizadores-remotos/proposta-b.html): todos lado a lado num quadro · [C](2027-01-01-utilizadores-remotos/proposta-c.html): primeiro a lista, e ao abrir um utilizador o quadro da B só com ele e o padrão | A e B: o utilizador pediu uma combinação, sem lista fixa ao lado; a C junta-as e foi **aprovada** em 2027-01-01 |
| [2027-01-01-explorador-ficheiros](2027-01-01-explorador-ficheiros/index.html) | Explorador web de ficheiros: pasta recebida e página do link | [A](2027-01-01-explorador-ficheiros/proposta-a.html): lista limpa com o caminho no topo · [B](2027-01-01-explorador-ficheiros/proposta-b.html): galeria de miniaturas, o orbe ao centro · [C](2027-01-01-explorador-ficheiros/proposta-c.html): «lá» e «neste computador», o orbe no meio · **mais funcionais, pedidas em 2027-01-01:** [D](2027-01-01-explorador-ficheiros/proposta-d.html): dois lados, para copiar e mover entre quaisquer nós · [E](2027-01-01-explorador-ficheiros/proposta-e.html): nós em cima, colunas e pré-visualização | espera a escolha do utilizador, entre D e E |
| [2027-01-01-painel-nativo](2027-01-01-painel-nativo/index.html) | Programa nativo, no Windows e no Linux | [A](2027-01-01-painel-nativo/proposta-a.html): janela pequena com três páginas, primeiro os computadores · [B](2027-01-01-painel-nativo/proposta-b.html): janela larga com os assuntos ao lado · [C](2027-01-01-painel-nativo/proposta-c.html): painel rápido no ícone, e a janela só para configurar · [D](2027-01-01-painel-nativo/proposta-d.html), pedida depois: as três num só programa, como modos de ver, sempre com o orbe | **D aprovada** em 2027-01-01, com a gestão dos clientes do hotspot, aprovada no mesmo dia |

`shared/` serve todas as pastas.

## Utilizadores remotos

Substituem as «Senhas de acesso» ([remote-control.md](../../SoT/remote-control.md)): nenhum, um ou vários por computador, cada um com
PIN (só perto), senha ou os dois, os nós de onde pode entrar e o seu acordo. O computador tem um **acordo padrão**; cada
utilizador segue-o ou tem um **acordo específico**, que guarda só as diferenças: o resto continua a acompanhar o padrão. O acesso de
administrador do Windows só se dá à frente do próprio computador.

## Página de um nó: para onde foi cada coisa

Na D o topo e os separadores ficam sempre à vista. Uma opção só resolve-se na própria linha; poucas abrem por baixo dela; o painel
lateral fica para o que tem muitos dados (emparelhamento e identidade). Resumo: acordos, favoritos e
repor a sessão. Acordo, em duas colunas: «O que eu faço lá» (vê-se e pede-se;
decide o outro) e «O que ele faz aqui» (decide-se aqui). Por baixo, as
autorizações do sistema e o atalho para «Utilizadores remotos», onde passaram a viver o PIN e as senhas. Serviços: os que se usam, os que se
oferecem e `*.local.com`. Ligação: canais, emparelhamento e identidade. O gráfico do
tempo de resposta é a própria linha entre os dois computadores, no topo. Revogar: menu «…».

| Hoje | A | B | C |
|---|---|---|---|
| Canais e o que passa em cada um | Ligação | Canais | «Escolher o que passa por cada canal» |
| Acordos, recebidos e enviados | Resumo, «A decorrer» | Controle e ecrã externo | «Entre os dois» |
| Permissões; PIN e senhas | Permissões | Permissões | «O que ele pode aqui» |
| Repor a sessão | Permissões | Controle e ecrã externo | «Emparelhamento, identidade e recuperação» |
| Serviços, `*.local.com` | Serviços | Serviços | «O que eu uso lá» |
| O que lhe ofereço; Terminal SSH | Serviços | Serviços; Terminal SSH | «O que ele pode aqui» |
| Emparelhamento, identidade, certificado, rotas | Ligação | Emparelhamento e identidade | «Emparelhamento, identidade e recuperação» |
| Revogar | menu «…» | sob os botões | menu «…» |

Novo em todas: favoritos nos serviços, «Administrador do Windows» (UAC) e as autorizações do sistema na mesma lista. A razão de
um canal estar desligado abre-se ao carregar em «Sem ligação agora».

## Explorador de ficheiros

### D e E: mais funcionais

Pedidas a 2027-01-01 por A, B e C mostrarem bem mas deixarem fazer pouco. Funcionam de verdade, com dados inventados
(`shared/work/`): as três anteriores ficam como estavam.

| | D | E |
|---|---|---|
| Estrutura | dois lados, cada um num nó ou pasta à escolha | nós em cima, uma pasta por baixo |
| Serve melhor para | copiar e mover muito entre dois sítios | procurar, ver e enviar para qualquer nó |
| Vistas | lista e miniaturas | colunas com pré-visualização, lista e miniaturas |
| Levar um ficheiro | «Copiar para a direita», «Mover» ou arrastar | largar em cima do nó, ou «Enviar para…» |

Nas duas: procurar em todos os nós, filtros, ordenar, escolher vários (Ctrl, Shift ou a caixa), menu do botão direito, copiar,
cortar e colar, mudar o nome, nova pasta, apagar com «Anular», favoritos, criar link, perguntar quando já existe (manter os
dois, substituir ou saltar), fila com pausa e cancelar, e teclado completo. Carregar no nome abre; na linha, escolhe.
Valem as mesmas regras de segurança. Não existem hoje no código: mudar o nome, apagar, mover e criar pastas noutro nó,
procurar em todos os nós, e a pausa. Cada uma pede a permissão de escrita da pasta, e nunca mais do que isso.

### A, B e C

Redesenho das duas páginas de hoje: a pasta recebida, aberta pelo programa, e a página do link. Em baixo troca-se
**Recebida / Link**, o estado (normal, só leitura, vazia, sem ligação; no link também um só ficheiro e link apagado) e o tema.

| | A | B | C |
|---|---|---|---|
| Estrutura | uma coluna | galeria | duas zonas |
| Vista por omissão | lista | grelha | lista |
| Abrir um ficheiro | ecrã inteiro | cinema, com os vizinhos por baixo | janela ao centro |
| Já neste computador | gaveta por baixo da lista | prateleira | zona da direita, viva mesmo sem ligação |

Em todas há lista, grelha e árvore (em A e B, com a árvore e o ecrã largo, o ficheiro vê-se ao lado, como hoje na página do link).

- **Segurança:** um ficheiro de outro nó nunca é interpretado como página na origem do painel. Só há pré-visualização de imagem
  (SVG apenas em `<img>`), som, vídeo, PDF e texto simples. Um programa nunca se abre: mostra-se só a pasta onde fica. «Noutro
  separador» existe apenas no link, como hoje. Na variante link não aparecem nomes de nós nem caminhos.
- **Nova** (não existe no código de hoje):
  - na pasta recebida: pesquisa, ordenar, lista/grelha/árvore, pré-visualização ao carregar, miniaturas, «Guardar e abrir» e
    «Guardar e abrir a pasta», «Já neste computador», marca «Neste computador», estado da ligação e canal;
  - nas duas: seleção de vários com ações em conjunto (no link, descarregar um a um os escolhidos), «Abrir pasta», «Tentar de
    novo», barra de progresso e cancelar, filme de vizinhos (B), arrastar para «Neste computador» (C);
  - só na pasta recebida: arrastar ficheiros do computador para enviar.
- **Cuidado ao implementar:** «Abrir pasta» e «Guardar e abrir» pedem ações novas ao programa; o progresso do envio pede saber
  quantos bytes já foram; miniaturas e pré-visualização na pasta recebida pedem que o programa sirva o ficheiro com o tipo
  decidido por ele, sem o deixar correr como página (hoje vai sempre como anexo).

## Programa nativo: para onde foi cada coisa

Hoje são sete páginas (Início, Transferir, Pastas, Nós, Som, Projetos, Definições), e tudo o que é de um computador está no fundo
da grelha de ecrãs. Nas três propostas abre-se o computador e está lá tudo: ações, o que ele faz aqui, o que eu faço lá e a ligação.
O botão Windows/Linux, em baixo, troca a moldura e as permissões que só existem num deles.

| Hoje | A | B | C |
|---|---|---|---|
| Início, pedidos | Computadores | Computadores | painel do ícone |
| Nós › Ecrãs (grelha) | Computadores, por baixo da lista | Ecrãs | janela, Ecrãs |
| Painel do nó, sessões, meios, permissões, PIN | dentro de cada computador | dentro de cada computador | dentro de cada computador |
| Transferir, Pastas | Ficheiros | Ficheiros e pastas | janela, Ficheiros; o que está a passar, no ícone |
| Som | Este computador › Som e microfone | Som e microfone | janela, Som; ligar e desligar, no ícone |
| UAC (menu do ícone) | dentro de cada computador e em Acessos | dentro de cada computador e em Permissões | dentro de cada computador e em Acordos |
| Definições, Projetos, parar e reiniciar | Este computador › Geral | Este computador | janela, Definições |

Novo em todas: o microfone deste computador, a escolha das placas de som também no Windows, «Permitido desde…» com «Retirar» em
cada computador, e as janelas de administrador dentro da projeção como permissão à parte. A autorização de hoje (administrador e ecrã bloqueado, pela borda)
fica à parte e **não passa para a projeção**. O painel do ícone só fecha ao carregar fora ou no ícone, e mudar um estado não o redesenha. Câmara e celular passam para dentro do
respetivo celular. Projetos, histórico, hotspot e câmara abrem os diálogos de hoje: aqui só se vê onde ficam.

### D: um só programa, três modos de ver

Pedida pelo utilizador para juntar A, B e C. O modo muda a moldura; o assunto aberto, os dados e o orbe ficam.

| Modo | Vem de | Orbe | Para quê |
|---|---|---|---|
| Rápido | C | ao cimo do painel, junto ao relógio | o dia a dia |
| Compacto | A | grande na primeira página, pequeno na barra das outras | tudo numa janela pequena |
| Completo | B | sempre ao cimo da lista de assuntos | mais à vista |

- **O orbe é o de hoje e não muda:** disco claro com o logótipo, brilho, três ondas de 3,6 s, e carregar nele para ou inicia o Bindnet.
  Por baixo ficam o ID, copiar, emparelhar e os três anéis (no Rápido, uma linha).
- **Trocar de modo:** no canto de cima de qualquer modo, em «Este computador» ou no menu do ícone. O último usado fica guardado.
- **Ícone junto ao relógio, no Windows e no Linux:** o logótipo de hoje, com um número (pedidos e ficheiros à espera), um ponto verde
  (sessão a decorrer) ou vermelho (microfone a captar), e a cinzento quando está parado. Carregar abre o último modo; o botão direito abre o menu.
- **Menu:** o de hoje, só com o que se pode fazer agora. Novo: modo de ver, microfone, não incomodar e, no Windows, retirar a cada
  computador a permissão de administrador, com a data. No Windows os submenus abrem ao lado; no Linux, por baixo da linha.
- **«Nós» em vez de «Computadores»:** também lá estão telefones. «Este computador» fica, porque é mesmo este.
- **Carregar no ficheiro abre-o**, e numa pasta ou pen abre-a. Um ficheiro por aceitar ainda não se abre.
- **«Abrir pasta»** em cada ficheiro (a enviar e recebido), pasta e pen: abre o gestor de ficheiros no sítio onde está. Uma pasta desligada
  não se abre.
- **Por confirmar no GNOME:** se a extensão dos ícones separa o clique do botão direito. Se não, um clique abre o menu, que começa por «Abrir o Bindnet».
- **Hotspot, pedido depois:** tem página própria no Completo, é um separador de «Este computador» no Compacto e, no Rápido, uma linha com
  o interruptor. Em cima: ligar e desligar, senha, mudar a rede e ligar um aparelho. Por baixo, os clientes ligados, ausentes e bloqueados.
  Carregar num cliente abre, no mesmo sítio, o perfil, cortar ou repor a internet, mudar o nome, dar mais tempo e bloquear.
- **«Ligar» um cliente** mostra o código e a rede: é o aparelho que entra, daqui não se pode obrigar. **«Desligar»** tira-o da rede sem o
  bloquear e é a única ação que o serviço ainda não tem à parte; as outras já existem no painel web.

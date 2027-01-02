# Propostas de desenho

Aqui nascem as alterações de desenho, antes de qualquer código. A regra está em
[admin-panel.md](../../SoT/admin-panel.md#alterações-de-desenho): 1 a 3 propostas, e o utilizador escolhe.
O método completo, pronto a levar para outro projeto, está em [guia-de-propostas.md](guia-de-propostas.md).

## Como está arrumado

```text
<ecrã>/
  README.md                          notas comuns: para onde foi cada coisa
  index.html                         todas as propostas do ecrã, com o seletor de letras
  <data>-<hora>-<letra>-<nome>/      uma proposta
    ficha.md                         propósito, base, o que muda, estado e decisão
    proposta.html                    o que se edita
    index.html                       cópia completa e fixa: abre sozinha
shared/                              peças comuns, por assunto
```

- **Fazer outra a partir de uma:** `python3 docs/propose/designer/new.py <ecrã> <letra> "<nome>" "<propósito>"`. Cria a pasta com a data e
  a hora, a letra seguinte e a ficha a dizer de qual parte. A de base não muda.
- **Preparar para mostrar:** `python3 docs/propose/designer/join.py <ecrã>`. Quem ainda está a ser desenhada refaz-se dando a letra
  (`join.py <ecrã> F`). As outras ficam como foram mostradas, mesmo que `shared/` mude.
- **Depois da decisão:** muda-se `estado` e «Decisão» na ficha e corre-se outra vez o `join.py`: a tabela sai das fichas.

## Propostas

A hora é a do primeiro registo no repositório.

<!-- propostas -->
| Ecrã | Proposta | Data e hora | O que é | Baseada em | Estado |
|---|---|---|---|---|---|
| [App Android](app-android/README.md) | [A](app-android/index.html#a) · [ficha](app-android/2027-01-02-0150-a-tudo-a-volta-do-orbe/ficha.md) | 2027-01-02 01:50 | Tudo à volta do orbe | app atual e linguagem das páginas aprovadas | guardada, a avaliar depois |
| [App Android](app-android/README.md) | [B](app-android/index.html#b) · [ficha](app-android/2027-01-02-0150-b-ligacao-e-separadores/ficha.md) | 2027-01-02 01:50 | Ligação e separadores | app atual e linguagem das páginas aprovadas | guardada, a avaliar depois |
| [Autorizar o UAC e o PIN](autorizar-uac-e-pin/README.md) | [A](autorizar-uac-e-pin/index.html#a) · [ficha](autorizar-uac-e-pin/2027-01-02-1146-a-escolher-no-acordo/ficha.md) | 2027-01-02 11:46 | Escolher no acordo | Acordo da página de um nó (G) | não escolhida |
| [Autorizar o UAC e o PIN](autorizar-uac-e-pin/README.md) | [B](autorizar-uac-e-pin/index.html#b) · [ficha](autorizar-uac-e-pin/2027-01-02-1146-b-escolher-na-janela-do-windows/ficha.md) | 2027-01-02 11:46 | Escolher na janela do Windows | Acordo da página de um nó (G) | substituída pela C |
| [Autorizar o UAC e o PIN](autorizar-uac-e-pin/README.md) | [C](autorizar-uac-e-pin/index.html#c) · [ficha](autorizar-uac-e-pin/2027-01-02-1350-c-comparar-o-codigo/ficha.md) | 2027-01-02 13:50 | Comparar o código | B, com a confirmação do emparelhamento | aprovada |
| [Janela «O código é o mesmo?»](codigo-de-emparelhamento/README.md) | [A](codigo-de-emparelhamento/index.html#a) · [ficha](codigo-de-emparelhamento/2027-01-02-0110-a-os-dois-ligados/ficha.md) | 2027-01-02 01:10 | Os dois ligados | janela atual e página de um nó (D com o Acordo G) | aprovada |
| [Janela «O código é o mesmo?»](codigo-de-emparelhamento/README.md) | [B](codigo-de-emparelhamento/index.html#b) · [ficha](codigo-de-emparelhamento/2027-01-02-0110-b-dois-ecras/ficha.md) | 2027-01-02 01:10 | Dois ecrãs | janela atual e página de um nó (D com o Acordo G) | não escolhida |
| [Janela «O código é o mesmo?»](codigo-de-emparelhamento/README.md) | [C](codigo-de-emparelhamento/index.html#c) · [ficha](codigo-de-emparelhamento/2027-01-02-0110-c-escolher-o-codigo/ficha.md) | 2027-01-02 01:10 | Escolher o código | janela atual e página de um nó (D com o Acordo G) | não escolhida |
| [Desbloquear um Windows na projeção](desbloquear-windows/README.md) | [A](desbloquear-windows/index.html#a) · [ficha](desbloquear-windows/2027-01-02-0828-a-teclado-na-doca/ficha.md) | 2027-01-02 08:28 | Teclado na doca | C de «Projeção, Ver ecrã e UAC» | não escolhida |
| [Desbloquear um Windows na projeção](desbloquear-windows/README.md) | [B](desbloquear-windows/index.html#b) · [ficha](desbloquear-windows/2027-01-02-0828-b-o-orbe-e-o-fecho/ficha.md) | 2027-01-02 08:28 | O orbe é o fecho | C de «Projeção, Ver ecrã e UAC» | aprovada |
| [Desbloquear um Windows na projeção](desbloquear-windows/README.md) | [C](desbloquear-windows/index.html#c) · [ficha](desbloquear-windows/2027-01-02-0828-c-uma-linha/ficha.md) | 2027-01-02 08:28 | Uma linha só | C de «Projeção, Ver ecrã e UAC» | não escolhida |
| [Página de um nó](detalhe-do-no/README.md) | [A](detalhe-do-no/index.html#a) · [ficha](detalhe-do-no/2027-01-01-1752-a-um-assunto-de-cada-vez/ficha.md) | 2027-01-01 17:52 | Um assunto de cada vez | nenhuma | parte usada na D |
| [Página de um nó](detalhe-do-no/README.md) | [B](detalhe-do-no/index.html#b) · [ficha](detalhe-do-no/2027-01-01-1752-b-lista-com-painel-ao-lado/ficha.md) | 2027-01-01 17:52 | Lista simples com painel ao lado | nenhuma | parte usada na D |
| [Página de um nó](detalhe-do-no/README.md) | [C](detalhe-do-no/index.html#c) · [ficha](detalhe-do-no/2027-01-01-1752-c-os-dois-lado-a-lado/ficha.md) | 2027-01-01 17:52 | Os dois computadores, lado a lado | nenhuma | parte usada na D |
| [Página de um nó](detalhe-do-no/README.md) | [D](detalhe-do-no/index.html#d) · [ficha](detalhe-do-no/2027-01-01-1801-d-topo-separadores-e-painel/ficha.md) | 2027-01-01 18:01 | Topo da C, separadores da A, painel da B | A, B e C | aprovada |
| [Página de um nó](detalhe-do-no/README.md) | [E](detalhe-do-no/index.html#e) · [ficha](detalhe-do-no/2027-01-01-2256-e-quem-entra-numa-faixa-em-cima/ficha.md) | 2027-01-01 22:56 | Quem entra, numa faixa em cima | D | não escolhida |
| [Página de um nó](detalhe-do-no/README.md) | [F](detalhe-do-no/index.html#f) · [ficha](detalhe-do-no/2027-01-01-2256-f-quem-entra-na-linha-do-acordo/ficha.md) | 2027-01-01 22:56 | Quem entra, na linha do acordo | D | não escolhida |
| [Página de um nó](detalhe-do-no/README.md) | [G](detalhe-do-no/index.html#g) · [ficha](detalhe-do-no/2027-01-01-2256-g-quem-entra-no-topo-do-no/ficha.md) | 2027-01-01 22:56 | Quem entra, no topo do nó | D | aprovada |
| [Explorador web de ficheiros](explorador-ficheiros/README.md) | [A](explorador-ficheiros/index.html#a) · [ficha](explorador-ficheiros/2027-01-01-1951-a-lista-limpa/ficha.md) | 2027-01-01 19:51 | Lista limpa, com o caminho no topo | nenhuma | substituída pela F |
| [Explorador web de ficheiros](explorador-ficheiros/README.md) | [B](explorador-ficheiros/index.html#b) · [ficha](explorador-ficheiros/2027-01-01-1951-b-galeria/ficha.md) | 2027-01-01 19:51 | Galeria com miniaturas, centrada no orbe | nenhuma | substituída pela F |
| [Explorador web de ficheiros](explorador-ficheiros/README.md) | [C](explorador-ficheiros/index.html#c) · [ficha](explorador-ficheiros/2027-01-01-1951-c-la-e-aqui/ficha.md) | 2027-01-01 19:51 | Lá e neste computador, com o orbe no meio | nenhuma | substituída pela F |
| [Explorador web de ficheiros](explorador-ficheiros/README.md) | [D](explorador-ficheiros/index.html#d) · [ficha](explorador-ficheiros/2027-01-01-2034-d-dois-lados/ficha.md) | 2027-01-01 20:34 | Dois lados, para copiar e mover | A, B e C | parte usada na F |
| [Explorador web de ficheiros](explorador-ficheiros/README.md) | [E](explorador-ficheiros/index.html#e) · [ficha](explorador-ficheiros/2027-01-01-2034-e-nos-em-cima-e-colunas/ficha.md) | 2027-01-01 20:34 | Nós em cima, colunas e pré-visualização | A, B e C | parte usada na F |
| [Explorador web de ficheiros](explorador-ficheiros/README.md) | [F](explorador-ficheiros/index.html#f) · [ficha](explorador-ficheiros/2027-01-01-2046-f-um-ou-dois-lados-e-links/ficha.md) | 2027-01-01 20:46 | Nós em cima, um lado ou dois, e os links públicos | D e E | aprovada; links públicos refeitos em explorador-publico |
| [Explorador público de ficheiros](explorador-publico/README.md) | [A](explorador-publico/index.html#a) · [ficha](explorador-publico/2027-01-01-2126-a-capa/ficha.md) | 2027-01-01 21:26 | Capa com o orbe e mosaicos | F do explorador web (só os links públicos) | parte usada na D |
| [Explorador público de ficheiros](explorador-publico/README.md) | [B](explorador-publico/index.html#b) · [ficha](explorador-publico/2027-01-01-2126-b-galeria/ficha.md) | 2027-01-01 21:26 | Galeria que se percorre | F do explorador web (só os links públicos) | parte usada na D |
| [Explorador público de ficheiros](explorador-publico/README.md) | [C](explorador-publico/index.html#c) · [ficha](explorador-publico/2027-01-01-2126-c-doca/ficha.md) | 2027-01-01 21:26 | Lista com a doca em baixo | F do explorador web (só os links públicos) | aprovada para o link de ficheiro; parte usada na D |
| [Explorador público de ficheiros](explorador-publico/README.md) | [D](explorador-publico/index.html#d) · [ficha](explorador-publico/2027-01-01-2148-d-inicio-galeria-e-lista-numa-so/ficha.md) | 2027-01-01 21:48 | Início, galeria e lista numa só | A, B e C | aprovada para a pasta; o link de ficheiro é o da C |
| [Programa nativo, Windows e Linux](painel-nativo/README.md) | [A](painel-nativo/index.html#a) · [ficha](painel-nativo/2027-01-01-1901-a-janela-pequena/ficha.md) | 2027-01-01 19:01 | Janela pequena, primeiro os computadores | nenhuma | parte usada na D |
| [Programa nativo, Windows e Linux](painel-nativo/README.md) | [B](painel-nativo/index.html#b) · [ficha](painel-nativo/2027-01-01-1901-b-janela-larga/ficha.md) | 2027-01-01 19:01 | Janela larga, como as definições do sistema | nenhuma | parte usada na D |
| [Programa nativo, Windows e Linux](painel-nativo/README.md) | [C](painel-nativo/index.html#c) · [ficha](painel-nativo/2027-01-01-1901-c-painel-rapido-no-icone/ficha.md) | 2027-01-01 19:01 | Painel rápido no ícone, janela só para configurar | nenhuma | parte usada na D |
| [Programa nativo, Windows e Linux](painel-nativo/README.md) | [D](painel-nativo/index.html#d) · [ficha](painel-nativo/2027-01-01-1915-d-um-programa-tres-modos/ficha.md) | 2027-01-01 19:15 | Um só programa, três modos de ver, sempre com o orbe | A, B e C | aprovada |
| [Programa nativo, Windows e Linux](painel-nativo/README.md) | [E](painel-nativo/index.html#e) · [ficha](painel-nativo/2027-01-02-0844-e-fila-de-nos-no-topo/ficha.md) | 2027-01-02 08:44 | Fila de nós no topo | D | não escolhida |
| [Programa nativo, Windows e Linux](painel-nativo/README.md) | [F](painel-nativo/index.html#f) · [ficha](painel-nativo/2027-01-02-0844-f-o-nome-abre-a-lista/ficha.md) | 2027-01-02 08:44 | O nome abre a lista | D | parte usada na H |
| [Programa nativo, Windows e Linux](painel-nativo/README.md) | [G](painel-nativo/index.html#g) · [ficha](painel-nativo/2027-01-02-0844-g-os-vizinhos-ao-lado/ficha.md) | 2027-01-02 08:44 | Os vizinhos ao lado | D | parte usada na H |
| [Programa nativo, Windows e Linux](painel-nativo/README.md) | [H](painel-nativo/index.html#h) · [ficha](painel-nativo/2027-01-02-1023-h-os-vizinhos-e-a-lista/ficha.md) | 2027-01-02 10:23 | Os vizinhos e a lista | G e F | aprovada |
| [Painel web inteiro](painel-web/README.md) | [A](painel-web/index.html#a) · [ficha](painel-web/2027-01-01-2350-a-orbita/ficha.md) | 2027-01-01 23:50 | Órbita | linguagem das já aprovadas (um nó D, utilizadores remotos C) | guardada, a avaliar depois |
| [Painel web inteiro](painel-web/README.md) | [B](painel-web/index.html#b) · [ficha](painel-web/2027-01-01-2350-b-ligacao-e-separadores/ficha.md) | 2027-01-01 23:50 | Ligação e separadores | linguagem das já aprovadas (um nó D, utilizadores remotos C) | guardada, a avaliar depois |
| [Painel web inteiro](painel-web/README.md) | [C](painel-web/index.html#c) · [ficha](painel-web/2027-01-01-2350-c-mosaico/ficha.md) | 2027-01-01 23:50 | Mosaico | linguagem das já aprovadas (um nó D, utilizadores remotos C) | guardada, a avaliar depois |
| [Projeção, «Ver ecrã» e UAC](projecao-e-ver-ecra/README.md) | [A](projecao-e-ver-ecra/index.html#a) · [ficha](projecao-e-ver-ecra/2027-01-01-2059-a-ilha/ficha.md) | 2027-01-01 20:59 | Ilha: uma só peça que cresce e encolhe | nenhuma | não escolhida |
| [Projeção, «Ver ecrã» e UAC](projecao-e-ver-ecra/README.md) | [B](projecao-e-ver-ecra/index.html#b) · [ficha](projecao-e-ver-ecra/2027-01-01-2059-b-palco/ficha.md) | 2027-01-01 20:59 | Palco: letra grande e imagem ao fundo | nenhuma | não escolhida |
| [Projeção, «Ver ecrã» e UAC](projecao-e-ver-ecra/README.md) | [C](projecao-e-ver-ecra/index.html#c) · [ficha](projecao-e-ver-ecra/2027-01-01-2059-c-doca/ficha.md) | 2027-01-01 20:59 | Doca: tudo na base, ao alcance do rato | nenhuma | aprovada |
| [Pedido UAC e ecrã bloqueado na projeção](uac-e-bloqueio/README.md) | [A](uac-e-bloqueio/index.html#a) · [ficha](uac-e-bloqueio/2027-01-01-2046-a-faixa/ficha.md) | 2027-01-01 20:46 | Faixa: o pedido aparece no seu lugar | nenhuma | recusada |
| [Pedido UAC e ecrã bloqueado na projeção](uac-e-bloqueio/README.md) | [B](uac-e-bloqueio/index.html#b) · [ficha](uac-e-bloqueio/2027-01-01-2046-b-cartao-ao-lado/ficha.md) | 2027-01-01 20:46 | Cartão ao lado: o trabalho continua à vista | nenhuma | recusada |
| [Pedido UAC e ecrã bloqueado na projeção](uac-e-bloqueio/README.md) | [C](uac-e-bloqueio/index.html#c) · [ficha](uac-e-bloqueio/2027-01-01-2046-c-foco/ficha.md) | 2027-01-01 20:46 | Foco: só o pedido, em grande | nenhuma | recusada |
| [Utilizadores remotos](utilizadores-remotos/README.md) | [A](utilizadores-remotos/index.html#a) · [ficha](utilizadores-remotos/2027-01-01-1816-a-lista-e-utilizador/ficha.md) | 2027-01-01 18:16 | Lista à esquerda, utilizador à direita | nenhuma | parte usada na C |
| [Utilizadores remotos](utilizadores-remotos/README.md) | [B](utilizadores-remotos/index.html#b) · [ficha](utilizadores-remotos/2027-01-01-1816-b-quadro-lado-a-lado/ficha.md) | 2027-01-01 18:16 | Todos lado a lado num quadro | nenhuma | parte usada na C |
| [Utilizadores remotos](utilizadores-remotos/README.md) | [C](utilizadores-remotos/index.html#c) · [ficha](utilizadores-remotos/2027-01-01-1834-c-lista-e-depois-o-acordo/ficha.md) | 2027-01-01 18:34 | Primeiro os utilizadores, depois o acordo de cada um | A e B | aprovada |
<!-- fim -->

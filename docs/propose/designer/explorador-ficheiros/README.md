# Explorador de ficheiros

As propostas abrem-se em [index.html](index.html). O propósito, a base e a decisão de cada uma estão na ficha da pasta dela.

## F: a D e a E numa só, com os links públicos

Em baixo troca-se o ecrã: **Explorador**, **Link de pasta** e **Link de ficheiro**, cada um com os seus estados.

| Ecrã | O que se vê |
|---|---|
| Explorador | nós em cima, colunas com pré-visualização; «Dois lados» abre outra pasta ao lado, para copiar e mover |
| Link de pasta | o mesmo explorador só para ver e descarregar: um ficheiro, vários ou tudo; apresentar as imagens |
| Link de ficheiro | o ficheiro à vista e um botão grande; num programa, um aviso em vez da imagem |

- Quem abre um link nunca vê nomes de nós nem caminhos. Com senha, nem o nome da partilha se vê antes de entrar.
- Mantém-se do link de hoje: atualizar-se sozinho, dizer que o dono está desligado e voltar quando ele volta, «Noutro separador»,
  o .zip da pasta. A vista em árvore passou a colunas.
- **Nova** (não existe no código de hoje): senha, prazo, escolher vários num só .zip e apresentar as imagens.

## D e E: mais funcionais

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

## A, B e C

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

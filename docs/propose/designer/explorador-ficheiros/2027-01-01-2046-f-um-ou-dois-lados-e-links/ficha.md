---
ecrã: Explorador web de ficheiros
letra: F
nome: Nós em cima, um lado ou dois, e os links públicos
data: 2027-01-01 20:46
base: D e E
estado: aprovada; links públicos refeitos em explorador-publico
---
# Proposta F · Nós em cima, um lado ou dois, e os links públicos

## Propósito

Juntar a D e a E, e mostrar como ficam o link público de uma pasta e o de um ficheiro.

## O que muda em relação a D e E

- Os nós ficam em cima, como na E; «Dois lados» abre outra pasta ao lado, como na D.
- Página do link de uma pasta: o mesmo explorador, só para ver e descarregar.
- Página do link de um ficheiro: vê-se logo, com um botão grande. Num programa, um aviso em vez da imagem.
- «Ver como fica», ao criar um link.

## O que ainda não existe no código

- Mudar o nome, apagar, mover e criar pastas noutro nó; procurar em todos os nós; pausa nas transferências.
- No link: senha, prazo, escolher vários num só .zip e apresentar as imagens.

## Decisão

Em 2027-01-01 o utilizador pediu para redesenhar só o explorador público, que passou para `explorador-publico/`, e no mesmo dia
aprovou o resto da F para implementar.

## Para reutilizar

Peças: `shared/base/`, `shared/explorer/`, `shared/link/`, `shared/work/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py explorador-ficheiros F "<nome>" "<propósito>"`.

---
ecrã: Explorador web de ficheiros
letra: E
nome: Nós em cima, colunas e pré-visualização
data: 2027-01-01 20:34
base: A, B e C
estado: parte usada na F
---
# Proposta E · Nós em cima, colunas e pré-visualização

## Propósito

Procurar, ver e enviar para qualquer nó.

## O que muda em relação a A, B e C

- Nós em cima; por baixo, colunas com pré-visualização.

## O que ainda não existe no código

- Mudar o nome, apagar, mover e criar pastas noutro nó; procurar em todos os nós; pausa nas transferências.

## Decisão

Pediu-se para a juntar à D.

## Para reutilizar

Peças: `shared/base/`, `shared/explorer/`, `shared/work/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py explorador-ficheiros E "<nome>" "<propósito>"`.

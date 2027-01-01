---
ecrã: Explorador web de ficheiros
letra: D
nome: Dois lados, para copiar e mover
data: 2027-01-01 20:34
base: A, B e C
estado: parte usada na F
---
# Proposta D · Dois lados, para copiar e mover

## Propósito

Copiar e mover muito entre dois sítios.

## O que muda em relação a A, B e C

- Dois lados, cada um num nó ou pasta à escolha.

## O que ainda não existe no código

- Mudar o nome, apagar, mover e criar pastas noutro nó; procurar em todos os nós; pausa nas transferências.

## Decisão

Pediu-se para a juntar à E.

## Para reutilizar

Peças: `shared/base/`, `shared/explorer/`, `shared/work/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py explorador-ficheiros D "<nome>" "<propósito>"`.

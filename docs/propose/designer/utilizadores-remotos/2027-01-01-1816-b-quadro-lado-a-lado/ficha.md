---
ecrã: Utilizadores remotos
letra: B
nome: Todos lado a lado num quadro
data: 2027-01-01 18:16
base: nenhuma
estado: parte usada na C
---
# Proposta B · Todos lado a lado num quadro

## Propósito

O mesmo, para comparar os acordos de todos de uma vez.

## O que tem

- Todos num quadro, lado a lado.

## O que ainda não existe no código

Ver as [notas do ecrã](../README.md).

## Decisão

Mais elegante, mas cresce para o lado; juntou-se à A.

## Para reutilizar

Peças: `shared/base/`, `shared/node/`, `shared/users/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py utilizadores-remotos B "<nome>" "<propósito>"`.

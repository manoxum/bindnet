---
ecrã: Explorador web de ficheiros
letra: C
nome: Lá e neste computador, com o orbe no meio
data: 2027-01-01 19:51
base: nenhuma
estado: substituída pela F
---
# Proposta C · Lá e neste computador, com o orbe no meio

## Propósito

O mesmo, a mostrar o que está lá e o que já está aqui.

## O que tem

- «Lá» e «neste computador», com o orbe no meio.

## O que ainda não existe no código

Ver as [notas do ecrã](../README.md).

## Decisão

Mostra bem, mas deixa fazer pouco: pediu-se algo mais funcional.

## Para reutilizar

Peças: `shared/base/`, `shared/explorer/`, `shared/native/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py explorador-ficheiros C "<nome>" "<propósito>"`.

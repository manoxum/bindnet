---
ecrã: Projeção, «Ver ecrã» e UAC
letra: C
nome: Doca: tudo na base, ao alcance do rato
data: 2027-01-01 20:59
base: nenhuma
estado: aprovada
---
# Proposta C · Doca: tudo na base, ao alcance do rato

## Propósito

Ter os comandos sempre à mão, e as mensagens a nascer do mesmo sítio, sem nada a flutuar no meio.

## O que tem

- Uma doca na base, com o orbe ao centro e os comandos dos dois lados.
- O que precisa de resposta sobe da doca numa folha; a imagem sobe com ela e continua inteira e à vista.
- As mesmas cenas nas três, no Linux, no Windows e no Mac: ver as [notas do ecrã](../README.md).

## O que ainda não existe no código

Ver as [notas do ecrã](../README.md#o-que-é-novo).

## Decisão

Aprovada em 2027-01-01: «Vamos usar a proposta C». Substitui as três do [UAC](../../uac-e-bloqueio/README.md), recusadas em 2027-01-01.

## Para reutilizar

Peças: `shared/base/`, `shared/explorer/` (orbe), `shared/stage/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py projecao-e-ver-ecra C "<nome>" "<propósito>"`.

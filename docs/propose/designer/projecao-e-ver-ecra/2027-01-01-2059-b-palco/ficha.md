---
ecrã: Projeção, «Ver ecrã» e UAC
letra: B
nome: Palco: letra grande e imagem ao fundo
data: 2027-01-01 20:59
base: nenhuma
estado: não escolhida
---
# Proposta B · Palco: letra grande e imagem ao fundo

## Propósito

Perceber o que se passa de longe, também num monitor do outro lado da sala.

## O que tem

- Não há caixas: a imagem recua e desfoca, e a mensagem ocupa o ecrã em letra grande, com o orbe ao lado.
- Em repouso só fica o orbe, pequeno, a um canto; os comandos abrem a partir dele.
- As mesmas cenas nas três, no Linux, no Windows e no Mac: ver as [notas do ecrã](../README.md).

## O que ainda não existe no código

Ver as [notas do ecrã](../README.md#o-que-é-novo).

## Decisão

Não escolhida em 2027-01-01: ficou a C. Substitui as três do [UAC](../../uac-e-bloqueio/README.md), recusadas em 2027-01-01.

## Para reutilizar

Peças: `shared/base/`, `shared/explorer/` (orbe), `shared/stage/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py projecao-e-ver-ecra B "<nome>" "<propósito>"`.

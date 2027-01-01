---
ecrã: Projeção, «Ver ecrã» e UAC
letra: A
nome: Ilha: uma só peça que cresce e encolhe
data: 2027-01-01 20:59
base: nenhuma
estado: não escolhida
---
# Proposta A · Ilha: uma só peça que cresce e encolhe

## Propósito

Ter um único sítio para tudo o que a projeção tem a dizer, sempre no mesmo lugar e sem tapar a imagem.

## O que tem

- Uma cápsula no topo, com o orbe. Em repouso é mínima; cresce para avisar, para a contagem e para o pedido UAC, e volta a encolher.
- Carregar no orbe abre os comandos na própria cápsula.
- As mesmas cenas nas três, no Linux, no Windows e no Mac: ver as [notas do ecrã](../README.md).

## O que ainda não existe no código

Ver as [notas do ecrã](../README.md#o-que-é-novo).

## Decisão

Não escolhida em 2027-01-01: ficou a C. Substitui as três do [UAC](../../uac-e-bloqueio/README.md), recusadas em 2027-01-01.

## Para reutilizar

Peças: `shared/base/`, `shared/explorer/` (orbe), `shared/stage/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py projecao-e-ver-ecra A "<nome>" "<propósito>"`.

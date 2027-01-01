---
ecrã: Pedido UAC e ecrã bloqueado na projeção
letra: B
nome: Cartão ao lado: o trabalho continua à vista
data: 2027-01-01 20:46
base: nenhuma
estado: recusada
---
# Proposta B · Cartão ao lado: o trabalho continua à vista

## Propósito

O mesmo, sem tapar o que se estava a fazer.

## O que tem

- A projeção encolhe e o pedido abre num cartão à direita.

## O que ainda não existe no código

- Tudo menos o aviso e «Recusar»: ver [uac-view.md](../../../../SoT/uac-view.md). As chaves estão escritas, mas nada as usa.

## Decisão

Recusada em 2027-01-01. Pediu-se para refazer, com todas as cenas da projeção e do «Ver ecrã»: ver [projecao-e-ver-ecra](../../projecao-e-ver-ecra/README.md).

## Para reutilizar

Peças: `shared/base/`, `shared/explorer/`, `shared/uac/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py uac-e-bloqueio B "<nome>" "<propósito>"`.

---
ecrã: Pedido UAC e ecrã bloqueado na projeção
letra: C
nome: Foco: só o pedido, em grande
data: 2027-01-01 20:46
base: nenhuma
estado: recusada
---
# Proposta C · Foco: só o pedido, em grande

## Propósito

O mesmo, sem nada que distraia da decisão.

## O que tem

- A projeção sai da frente; ficam o orbe, o pedido e a resposta.

## O que ainda não existe no código

- Tudo menos o aviso e «Recusar»: ver [uac-view.md](../../../../SoT/uac-view.md). As chaves estão escritas, mas nada as usa.

## Decisão

Recusada em 2027-01-01. Pediu-se para refazer, com todas as cenas da projeção e do «Ver ecrã»: ver [projecao-e-ver-ecra](../../projecao-e-ver-ecra/README.md).

## Para reutilizar

Peças: `shared/base/`, `shared/explorer/`, `shared/uac/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py uac-e-bloqueio C "<nome>" "<propósito>"`.

---
ecrã: Pedido UAC e ecrã bloqueado na projeção
letra: C
nome: Foco: só o pedido, em grande
data: 2027-01-01 20:46
base: nenhuma
estado: à espera de decisão
---
# Proposta C · Foco: só o pedido, em grande

## Propósito

O mesmo, sem nada que distraia da decisão.

## O que tem

- A projeção sai da frente; ficam o orbe, o pedido e a resposta.

## O que ainda não existe no código

- Tudo menos o aviso e «Recusar»: ver [uac-view.md](../../../../SoT/uac-view.md). As chaves estão escritas, mas nada as usa.

## Decisão

Por decidir, e também se se implementa.

## Para reutilizar

Peças: `shared/base/`, `shared/explorer/`, `shared/uac/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py uac-e-bloqueio C "<nome>" "<propósito>"`.

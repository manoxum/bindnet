---
ecrã: Pedido UAC e ecrã bloqueado na projeção
letra: A
nome: Faixa: o pedido aparece no seu lugar
data: 2027-01-01 20:46
base: nenhuma
estado: recusada
---
# Proposta A · Faixa: o pedido aparece no seu lugar

## Propósito

Ver e responder a um pedido de administrador do Windows sem sair da projeção.

## O que tem

- Uma faixa por cima da imagem diz o que se passa; o pedido fica no meio, como no Windows.

## O que ainda não existe no código

- Tudo menos o aviso e «Recusar»: ver [uac-view.md](../../../../SoT/uac-view.md). As chaves estão escritas, mas nada as usa.

## Decisão

Recusada em 2027-01-01. Pediu-se para refazer, com todas as cenas da projeção e do «Ver ecrã»: ver [projecao-e-ver-ecra](../../projecao-e-ver-ecra/README.md).

## Para reutilizar

Peças: `shared/base/`, `shared/explorer/`, `shared/uac/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py uac-e-bloqueio A "<nome>" "<propósito>"`.

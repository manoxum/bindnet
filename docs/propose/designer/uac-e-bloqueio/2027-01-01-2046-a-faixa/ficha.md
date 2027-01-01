---
ecrã: Pedido UAC e ecrã bloqueado na projeção
letra: A
nome: Faixa: o pedido aparece no seu lugar
data: 2027-01-01 20:46
base: nenhuma
estado: à espera de decisão
---
# Proposta A · Faixa: o pedido aparece no seu lugar

## Propósito

Ver e responder a um pedido de administrador do Windows sem sair da projeção.

## O que tem

- Uma faixa por cima da imagem diz o que se passa; o pedido fica no meio, como no Windows.

## O que ainda não existe no código

- Tudo menos o aviso e «Recusar»: ver [uac-view.md](../../../../SoT/uac-view.md). As chaves estão escritas, mas nada as usa.

## Decisão

Por decidir, e também se se implementa.

## Para reutilizar

Peças: `shared/base/`, `shared/explorer/`, `shared/uac/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py uac-e-bloqueio A "<nome>" "<propósito>"`.

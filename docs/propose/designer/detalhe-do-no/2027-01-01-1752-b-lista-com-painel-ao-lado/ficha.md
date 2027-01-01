---
ecrã: Página de um nó
letra: B
nome: Lista simples com painel ao lado
data: 2027-01-01 17:52
base: nenhuma
estado: parte usada na D
---
# Proposta B · Lista simples com painel ao lado

## Propósito

O mesmo, para quem prefere ver a lista inteira e abrir só o pormenor.

## O que tem

- Lista simples; o que tem muitos dados abre num painel ao lado.

## O que ainda não existe no código

Ver as [notas do ecrã](../README.md).

## Decisão

Escolhido o painel lateral, só para o que tem muitos dados.

## Para reutilizar

Peças: `shared/base/`, `shared/node/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py detalhe-do-no B "<nome>" "<propósito>"`.

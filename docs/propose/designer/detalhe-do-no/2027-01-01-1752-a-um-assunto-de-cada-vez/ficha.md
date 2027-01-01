---
ecrã: Página de um nó
letra: A
nome: Um assunto de cada vez
data: 2027-01-01 17:52
base: nenhuma
estado: parte usada na D
---
# Proposta A · Um assunto de cada vez

## Propósito

Arrumar a página de um nó, que mostrava tudo ao mesmo tempo.

## O que tem

- Separadores, um assunto de cada vez.

## O que ainda não existe no código

Ver as [notas do ecrã](../README.md).

## Decisão

Escolhidos os separadores desta proposta, que passaram para a D.

## Para reutilizar

Peças: `shared/base/`, `shared/node/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py detalhe-do-no A "<nome>" "<propósito>"`.

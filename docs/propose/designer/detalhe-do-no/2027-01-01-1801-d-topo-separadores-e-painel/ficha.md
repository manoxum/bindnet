---
ecrã: Página de um nó
letra: D
nome: Topo da C, separadores da A, painel da B
data: 2027-01-01 18:01
base: A, B e C
estado: aprovada
---
# Proposta D · Topo da C, separadores da A, painel da B

## Propósito

Juntar o topo da C, os separadores da A e o painel lateral da B.

## O que muda em relação a A, B e C

- O gráfico do tempo de resposta é a linha entre os dois computadores.
- «Permissões» passou a «Acordo», em duas colunas: o que eu faço lá e o que ele faz aqui.
- O PIN e as senhas saíram para «Utilizadores remotos».

## O que ainda não existe no código

Ver as [notas do ecrã](../README.md).

## Decisão

Aprovada em 2027-01-01.

## Para reutilizar

Peças: `shared/base/`, `shared/node/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py detalhe-do-no D "<nome>" "<propósito>"`.

---
ecrã: Programa nativo, Windows e Linux
letra: C
nome: Painel rápido no ícone, janela só para configurar
data: 2027-01-01 19:01
base: nenhuma
estado: parte usada na D
---
# Proposta C · Painel rápido no ícone, janela só para configurar

## Propósito

O mesmo, para o dia a dia se fazer sem abrir janela.

## O que tem

- Painel rápido no ícone; a janela serve só para configurar.

## O que ainda não existe no código

Ver as [notas do ecrã](../README.md).

## Decisão

É o modo Rápido da D.

## Para reutilizar

Peças: `shared/base/`, `shared/native/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py painel-nativo C "<nome>" "<propósito>"`.

---
ecrã: Utilizadores remotos
letra: A
nome: Lista à esquerda, utilizador à direita
data: 2027-01-01 18:16
base: nenhuma
estado: parte usada na C
---
# Proposta A · Lista à esquerda, utilizador à direita

## Propósito

Dar a cada pessoa de fora o seu acesso e o seu acordo, em vez das «Senhas de acesso».

## O que tem

- Lista à esquerda, utilizador à direita.

## O que ainda não existe no código

Ver as [notas do ecrã](../README.md).

## Decisão

Pedida uma combinação com a B, sem a lista fixa ao lado.

## Para reutilizar

Peças: `shared/base/`, `shared/node/`, `shared/users/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py utilizadores-remotos A "<nome>" "<propósito>"`.

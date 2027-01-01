---
ecrã: Utilizadores remotos
letra: C
nome: Primeiro os utilizadores, depois o acordo de cada um
data: 2027-01-01 18:34
base: A e B
estado: aprovada
---
# Proposta C · Primeiro os utilizadores, depois o acordo de cada um

## Propósito

Juntar a A e a B sem lista fixa e sem crescer para o lado.

## O que muda em relação a A e B

- Primeiro a lista; ao abrir um utilizador, o quadro da B só com ele e o acordo padrão.

## O que ainda não existe no código

Ver as [notas do ecrã](../README.md).

## Decisão

Só no painel web: o utilizador decidiu em 2027-01-01 que não se repete nas janelas nativas de cada sistema.

Aprovada em 2027-01-01.

## Para reutilizar

Peças: `shared/base/`, `shared/node/`, `shared/users/`. Uma proposta nova a partir desta:
`python3 docs/propose/designer/new.py utilizadores-remotos C "<nome>" "<propósito>"`.

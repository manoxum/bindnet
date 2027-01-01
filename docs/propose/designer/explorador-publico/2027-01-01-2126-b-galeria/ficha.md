---
ecrã: Explorador público de ficheiros
letra: B
nome: Galeria que se percorre
data: 2027-01-01 21:26
base: F do explorador web (só os links públicos)
estado: parte usada na D
---
# Proposta B · Galeria que se percorre

## Propósito

Ver tudo sem entrar e sair de pastas. Serve melhor quando há muitas imagens.

## O que muda em relação à F

- Uma imagem grande a abrir e, por baixo, cada pasta como parte da mesma página.
- O ficheiro sozinho ocupa o ecrã inteiro, com uma barra por cima.

## O que se mantém

- Só para ver e descarregar; nunca aparecem nomes de nós nem caminhos do dono.
- Procurar, ordenar, escolher vários, descarregar uma pasta, «Noutro separador» e apresentar as imagens.
- Dono desligado, pasta vazia, senha e link apagado. Um programa nunca se abre daqui.

## O que ainda não existe no código

- Senha, prazo, escolher vários num só .zip e apresentar as imagens.

## Decisão

Em 2027-01-01 o utilizador pediu a união das três para a pasta: está na D.

## Para reutilizar

Peças: `shared/base/`, `shared/explorer/orb.*`, `shared/work/data.js`, `shared/public/`.

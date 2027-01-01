---
ecrã: Explorador público de ficheiros
letra: A
nome: Capa com o orbe e mosaicos
data: 2027-01-01 21:26
base: F do explorador web (só os links públicos)
estado: parte usada na D
---
# Proposta A · Capa com o orbe e mosaicos

## Propósito

Receber quem abre o link com uma capa clara, e mostrar pouco de cada vez.

## O que muda em relação à F

- O orbe grande ao centro, o nome e um só botão.
- Um mosaico colorido por tipo de ficheiro, ou por pasta. Cada um abre só o que lá está.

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

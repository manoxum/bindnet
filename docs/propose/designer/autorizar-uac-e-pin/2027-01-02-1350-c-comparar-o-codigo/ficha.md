---
ecrã: Autorizar o UAC e o PIN
letra: C
nome: Comparar o código
data: 2027-01-02 13:50
base: B, com a confirmação do emparelhamento
estado: aprovada
---
# Proposta C · Comparar o código

## Propósito

Começar num só sítio e confirmar com um toque em cada computador, como no emparelhamento.

## O que muda em relação à B

- «Iniciar autorização» no Windows é o único começo. O outro computador abre a confirmação sozinho.
- O código não se escreve: aparece igual nos dois e confirma-se em cada um.
- O UAC e o PIN vêm os dois marcados, só na rede local. Na B o PIN vinha desmarcado.
- A palavra dos pedidos verdadeiros escolhe-se sozinha, e pode mudar-se depois.
- Se faltar confirmar num lado, nada fica autorizado nesse lado, e o outro diz o que falta.

## O que se mantém

- Ver o que está autorizado, retirar cada coisa e voltar a permitir o PIN.
- A janela do Windows mostra exatamente o que se grava, e pede sempre a autorização de administrador.

## O que se perde

- Escrever o código obrigava a olhar para os dois ecrãs. Aqui, quem confirmar sem comparar pode autorizar um computador que não é o seu. É o mesmo cuidado que o emparelhamento já pede.

## O que ainda não existe no código

- Começar pelo Windows, com o outro lado a responder sozinho.
- Confirmar por comparação na janela de administrador, e a palavra escolhida pelo programa.

## Decisão

Aprovada pelo utilizador em 2027-01-02, com o UAC e o PIN já marcados e só na rede local.

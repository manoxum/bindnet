# Projeção, «Ver ecrã» e UAC

Todas as cenas de quem projeta, de quem vê e de quem é visto, num só conjunto. Substitui as propostas de
[UAC e bloqueio](../uac-e-bloqueio/README.md), que foram recusadas em 2027-01-01.

Abrir [index.html](index.html). Em baixo escolhe-se o lugar (**Projetar**, **Ver ecrã**, **No outro lado**), a cena e
o sistema (Linux, Windows, Mac); «Ver tudo» passa por todas. O PIN `0000` mostra o erro.

| Letra | Ideia | Onde vive a mensagem |
| --- | --- | --- |
| A | Ilha | Uma cápsula no topo, que cresce e encolhe |
| B | Palco | Letra grande sobre a imagem desfocada |
| C | Doca | Na base; a imagem encolhe e continua à vista |

## Cenas

- **Chegar**: entrar com PIN, senha ou pedido; à espera; a ligar; sem imagem; não abriu.
- **Usar**: imagem; como sair (Esc 3 s); rato preso; só ver; monitor extra; várias pessoas; alguém lá; largar ficheiros;
  telefone apagado.
- **Falhar**: imagem parada; ecrã preto; contagem; de volta; encerrada.
- **UAC e bloqueio**: pedido; com senha; sem permissão; não confirmado; sem resposta; permitir; código; bloqueado.
- **No outro lado**: pedem para ver; a ser visto; permissões do Mac; janela projetada; parou.

## Regras que as três cumprem

- O orbe de hoje não muda. À volta dele, o anel mostra o tempo; ao canto, um sinal diz o que se passa.
- «Sim» e «Não» carregam-se na imagem do pedido, e só contam 0,8 s depois de «Responder».
- Senhas do Windows e o ecrã bloqueado nunca passam pela projeção. Ver [UAC](../../../SoT/uac-view.md).
- A palavra da pessoa fica fora da imagem, e nunca é enviada.

## O que é novo

Estas partes não existem hoje no código:

- responder ao UAC daqui, com a palavra, o código e o acordo por rede (fase 2, parada até haver escolha);
- os comandos abertos a partir do orbe durante a projeção, e o anel de progresso do Esc;
- pedir mais permissões a partir de «Só ver»;
- «Ver ecrã» numa janela própria em cada sistema: hoje abre no navegador;
- o Mac: o desenho está feito, mas o código está suspenso por não haver um Mac para experimentar.

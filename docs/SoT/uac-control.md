# Controlo remoto dos ecrãs de UAC no Windows

Estado (2026-12-31): fase 1 escrita e verificada só por testes e verificação de tipos; **nunca correu num Windows**.

## O que faz (fase 1)

- O controlo passa **pela borda**, com o ecrã do Windows **à vista da pessoa**: quando aparece um UAC, o rato e
  três teclas (Enter, Escape, Tab) continuam a responder-lhe. Não há imagem remota do UAC.
- Desligado por omissão. Liga-se em cada Windows, à frente dele, com UAC, para os computadores escolhidos.
- **Fora:** bloqueio, início de sessão e Ctrl+Alt+Del (lá escreve-se a senha que abre a sessão inteira); escrever
  texto (um UAC que pede senha responde-se no teclado do próprio computador); celular como controlador.
- **Janelas de administrador já abertas: fora.** `uiAccess` exigiria assinar o agente e instalá-lo em Program Files;
  ele é grande, fala com a rede e vive numa pasta escrevível: comprometê-lo daria todas as janelas elevadas. O
  ajudante assinado é a superfície menor, mas fica para quando for pedido.
- **Fase 2 (não feita):** ver o UAC à distância. Exige captura pelo próprio ajudante e imagem autenticada e cifrada,
  porque o agente não é de confiança: podia mostrar um ecrã falso e levar o controlador a carregar em «Sim».

## Ameaças

O adversário é um programa na conta da pessoa controlada, incluindo código injetado no agente. Quer aprovar um UAC.

| Ameaça | Defesa |
| --- | --- |
| Fabricar um clique | cada gesto é assinado (ed25519); a chave pública está em HKLM, só de administradores |
| Repetir um gesto ou uma sessão | sessão ao acaso por UAC, contador que só sobe, 2 minutos de vida |
| Usar num computador o gesto feito para outro | o controlador tem uma chave por computador controlado |
| Um clique a caminho quando o UAC aparece | nos primeiros 800 ms nada se carrega |
| Usar o ajudante fora do UAC | antes de cada gesto: ecrã seguro, `consent.exe` de System32 como SYSTEM, sessão desbloqueada |
| Atacar o ajudante (corre como SYSTEM) | mensagens de tamanho fixo, sem chave privada, só `ring`; 16 erradas fecham |
| Trocar o executável do serviço | só se liga a partir de Program Files |

**O que não se defende:** quem controla o computador do controlador (tem a chave); quem já é administrador no
controlado; um programa que pede o seu próprio UAC à espera que o aprovem (a pessoa vê o ecrã verdadeiro e
decide); o agente reter ou atrasar gestos (estraga, não aprova); engenharia social ao ligar.

## Peças

- **`bindnet-uac.exe`** (`services/bindnet-remote/uac/`): serviço `BindnetUac` (`LocalSystem`) e, lançado por ele em
  `winsta0\Winlogon` da sessão da consola, o ajudante, que vive o tempo de um UAC. O serviço `Bindnet` não ganha
  direitos. Canal `\\.\pipe\bindnet-uac`: só SYSTEM e o utilizador da sessão, sem clientes da rede, uma instância.
- **Agente controlado:** com o ecrã seguro e chaves em HKLM, liga-se ao canal e só transporta (`UAC`,
  `UAC_GESTURE`). Sem ajudante em 3 s, avisa como sempre (`remote-control.md`, «Janelas de administrador»).
- **Agente controlador:** assina o que passa pela borda (nunca o que vem de um visor). Uma chave por computador em
  `<pasta do agente>/uac/<nó>.key` (0600 no Linux), com o comando para a autorizar em `<nó>.txt`.

## Fluxo

1. **Ligar** (uma vez): no controlador, abrir `uac/<nó>.txt`. No Windows, à frente dele, correr
   `bindnet-uac enable <chave>`: pede elevação, mostra a impressão (SHA-256) da chave, que se compara com a do
   ficheiro, e só com «Sim» (omissão: Não) grava em `HKLM\SOFTWARE\Bindnet\Uac` e cria o serviço.
2. **UAC:** o ajudante confere as condições, abre o canal e envia o desafio (sessão). O agente passa-o a quem
   controla e se apresentou capaz (`signs_uac`). O que estava premido larga-se.
3. Cada gesto vai assinado; o ajudante confere assinatura, contador e condições e faz `SendInput`.
4. O UAC sai ou passam 2 minutos: o ajudante larga o premido e acaba. O seguinte é outra sessão.
5. **Desligar:** `bindnet-uac disable`, ou a desinstalação.

Registo (`Program Files\Bindnet\uac.log`): ligar, desligar, abertura, impressão de quem controlou e contagens.
**Nunca** teclas, posições nem chaves.

## Instalador, versões e nós antigos

- O pacote de Windows leva `app\bin\bindnet-uac.exe` e **não** cria o serviço. Atualizar para-o e volta a arrancá-lo;
  desinstalar retira o serviço e as chaves.
- Sem certificado de assinatura de código: a confiança vem de estar em Program Files; o UAC mostra «editor
  desconhecido» ao ligar.
- `MIN_COMPATIBLE`: sem alteração. `signs_uac` é uma capacidade nova; um nó antigo não a diz e não recebe nada.

## Por provar num Windows real

Carregar no ecrã seguro; a deteção das três condições; mudança de utilizador e RDP; permissões do canal, do registo
e do ficheiro de registo; o serviço a lançar o ajudante na sessão; o antivírus; o atraso até o ajudante estar pronto.

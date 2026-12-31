# Controlo remoto dos ecrãs de UAC e das janelas de administrador no Windows

Estado (2026-12-31): UAC (fase 1) e janelas de administrador escritos e verificados por testes e pela compilação para
Windows; **nunca correram num Windows**.

## O que faz (fase 1)

- O controlo passa **pela borda**, com o ecrã do Windows **à vista da pessoa**: quando aparece um UAC, o rato e
  três teclas (Enter, Escape, Tab) continuam a responder-lhe. Não há imagem remota do UAC.
- Desligado por omissão. Liga-se em cada Windows, à frente dele, com UAC, para os computadores escolhidos.
- **Fora:** bloqueio, início de sessão e Ctrl+Alt+Del (lá escreve-se a senha que abre a sessão inteira); escrever
  texto (um UAC que pede senha responde-se no teclado do próprio computador); celular como controlador.
- **Janelas de administrador** (pedido do utilizador, 2026-12-31): ver a secção própria. Não se usa `uiAccess`, que
  exigiria assinar o agente e instalá-lo em Program Files: ele é grande, fala com a rede e vive numa pasta escrevível.
- **Fase 2 (não feita):** ver o UAC à distância. Exige captura pelo próprio ajudante e imagem autenticada e cifrada,
  porque o agente não é de confiança: podia mostrar um ecrã falso e levar o controlador a carregar em «Sim».

## Janelas de administrador

Autorizam-se **à parte** (`enable-windows`): quem só responde aos UAC não chega a elas. Quem é autorizado pode fazer
nesse Windows tudo o que um administrador faz.

- O serviço mantém pronto um ajudante em `winsta0\Default`. Com uma janela de administrador em foco ou debaixo do
  cursor, e sem um arrasto a meio, ele abre `\\.\pipe\bindnet-uac-window` e envia um desafio (primeiro byte 3, e não 1).
- O controlador passa a assinar o que vai pela borda: rato e **teclado inteiro** (códigos de varrimento). O domínio da
  assinatura é outro: um gesto feito para uma janela nunca aprova um UAC, mesmo que o agente troque os desafios.
- Cada gesto só entra na secretária da pessoa, desbloqueada. A sessão acaba 1 s depois de a janela sair do foco e de
  debaixo do cursor (não com algo premido), logo que apareça um UAC ou o bloqueio, e ao fim de 1 hora; vem outra a seguir.
- **Nada fica preso:** o ajudante repete a tecla (o Windows não repete as injetadas) e larga tudo se passarem 1,5 s sem
  a confirmação assinada (`Hold`), ou quando quem controla sai, cai ou é mandado para casa.
- **Quem não está autorizado** não fica sem rato: o agente vê a assinatura nas chaves de HKLM, deixa de lhe pedir que
  assine e valem as regras de `remote-control.md` (clicar noutra janela). Quem decide é sempre o ajudante.
- **Só pela borda.** Dentro de «Ver ecrã», e a partir do celular, as janelas de administrador continuam fechadas.

## Ameaças

O adversário é um programa na conta da pessoa controlada, incluindo código injetado no agente. Quer aprovar um UAC.

| Ameaça | Defesa |
| --- | --- |
| Fabricar um clique | cada gesto é assinado (ed25519); a chave pública está em HKLM, só de administradores |
| Repetir um gesto ou uma sessão | sessão ao acaso por UAC, contador que só sobe, 2 minutos de vida |
| Entregar só alguns gestos, para compor outra coisa | contador sem buracos e um só fluxo por sessão: faltando um, ou vindo de outro fluxo, larga-se tudo e começa outra sessão |
| Usar num computador o gesto feito para outro | o controlador tem uma chave por computador controlado |
| Um clique a caminho quando o UAC aparece | nos primeiros 800 ms nada se carrega |
| Usar o ajudante fora do UAC | antes de cada gesto: ecrã seguro, `consent.exe` de System32 como SYSTEM, sessão desbloqueada |
| Atacar o ajudante (corre como SYSTEM) | mensagens de tamanho fixo, sem chave privada, só `ring`; 16 erradas fecham |
| Trocar o executável do serviço | só se liga a partir de Program Files |

Só nas janelas de administrador: um programa na conta da pessoa não fabrica teclas, mas pode trazer uma janela de
administrador já aberta para a frente enquanto o controlador escreve, ou tapá-la com outra. A pessoa vê o ecrã e é o
mesmo risco de escrever no próprio teclado. Com o ecrã seguro do UAC desligado no Windows, o pedido aparece na
secretária da pessoa e quem tem `enable-windows` responde-lhe sem a espera de 800 ms. Com dois controladores
autorizados ao mesmo tempo, mexe o primeiro; o outro segue as regras de quem não está autorizado.

**O que não se defende:** quem controla o computador do controlador (tem a chave); quem já é administrador no
controlado; um programa que pede o seu próprio UAC à espera que o aprovem (a pessoa vê o ecrã verdadeiro e
decide); o agente atrasar todos os gestos (chegam mais tarde, pela mesma ordem); engenharia social ao ligar.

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
5. **Janelas de administrador:** o mesmo com `bindnet-uac enable-windows <chave>`, que inclui os UAC.
6. **Desligar:** `bindnet-uac disable`, para tudo, ou a desinstalação.

Registo (`Program Files\Bindnet\uac.log`): ligar, desligar, abertura, impressão de quem controlou e contagens.
**Nunca** teclas, posições nem chaves.

## Instalador, versões e nós antigos

- O pacote de Windows leva `app\bin\bindnet-uac.exe` e **não** cria o serviço. Atualizar para-o e volta a arrancá-lo;
  desinstalar retira o serviço e as chaves.
- Sem certificado de assinatura de código: a confiança vem de estar em Program Files; o UAC mostra «editor
  desconhecido» ao ligar.
- `MIN_COMPATIBLE`: sem alteração. `signs_uac` e `signs_windows` são capacidades novas; um nó antigo não as diz e não
  recebe nada.

## Por provar num Windows real

Carregar no ecrã seguro e escrever numa janela de administrador; o gasto do ajudante à espera (olha 25 vezes por segundo); a deteção das três condições; mudança de utilizador e RDP; permissões do canal, do registo
e do ficheiro de registo; o serviço a lançar o ajudante na sessão; o antivírus; o atraso até o ajudante estar pronto.

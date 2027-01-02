# Travessias pela borda entre computadores

Auditoria só de leitura de 2026-12-31. Caminhos relativos a `services/bindnet-remote/src`, com trabalho ainda sem
commit nessa árvore (as linhas podem mexer). **Nada foi ensaiado em máquinas reais nesta auditoria**: «suportado»
quer dizer que há caminho no código; os resultados reais registam-se no painel de testes (área «Travessias pela borda»).

- **S**: suportado no código. **D**: duvidoso (há código, com lacuna conhecida ou sem prova de que o sistema o
  cumpre). **N**: não implementado.
- A é o dono do que se arrasta, B o destino, C um terceiro. L: Linux (GNOME com a extensão do Bindnet). W: Windows.
  X: Android. macOS suspenso: não traz borda (`wire/messages/abilities.rs:86-90`).

## As nove combinações (A → borda → B)

| A \ B | Linux | Windows | Android |
|---|---|---|---|
| **Linux** | ver abaixo (LL) | ver abaixo (LW) | N |
| **Windows** | ver abaixo (WL) | ver abaixo (WW) | N |
| **Android** | N | N | N |

- **Para Android**: o rato de um computador pode passar para o telefone que esteja na grelha
  (`hub/pilot/targets.rs:24-26`, `hub/peer.rs:251`), mas nada vai na mão: ficheiros (`hub/edgedrop/mod.rs:47`,
  `hub/edgedrop/note.rs:39`), janelas (`hub/appwindow/mirror.rs:25`) e cópia de ficheiros ou imagens
  (`hub/clipboard/incoming.rs:63-69`) excluem celulares.
- **A partir do Android**: a app não tem arrasto pela borda; o `EdgePull` é só o gesto que abre a barra do ecrã remoto
  (`services/bindnet-android/core/.../control/input/EdgePull.kt:6-10`). Há envio por escolha de ficheiros, partilha e
  capturas (`app/.../files/Uploads.kt:26`), que não são travessias.

## Quem mexe o rato (ficheiros, só entre computadores)

| Caso | LL | LW | WL | WW | Prova |
|---|---|---|---|---|---|
| Rato de A: ida | S | S | S | S | `hub/edgedrop/held.rs:49-58`, `hub/edgedrop/offer.rs:29-66` |
| Rato de A: volta sem largar | S | S | S | S | `hub/edgedrop/offer/follow.rs:35`, `offer/home.rs:21-48` |
| Rato de A: reida | S | S | S | S | `hub/edgedrop/offer.rs:51-66` |
| Rato de B (vai buscar a A): ida | D | S | D | S | `offer.rs:37-42`, `hub/edgedrop/land.rs:40-43`; A em L: `held/reach.rs:67-101` |
| Rato de B: volta sem largar | D | D | D | D | `offer/resume.rs:14-39` e `42-71` (arrasto real injetado em A) |
| Rato de B: reida | D | D | D | D | nova travessia do arrasto injetado: `hub/edgedrop/press.rs:38-46`, `held.rs:51` |
| Rato de C sobre A: leva para C | D | D | D | D | igual a «rato de B» (`appwindow/drag.rs:42-47`) |
| Rato de C sobre A: leva para B | N | N | N | N | `appwindow/drag.rs:42-47`, `held.rs:30` (só volta a quem arrasta) |
| Trouxe para si e segue para outro | N | N | N | N | `offer/resume.rs:17-19`, `offer/follow.rs:36` |

- **Portas no computador do meio**: enquanto o rato de A leva a referência por B, A diz a B para onde ela pode seguir (`CARRY` 8,
  `hub/edgedrop/offer/ways.rs`) e B mostra essas portas (`land/ways.rs`). Só o Windows as mostra.
- **Dentro de uma projeção**: cada rato segue a grelha do seu computador. Quem mostra um nó num monitor diz-lhe as portas à volta desse
  monitor (`CARRY` 9, `land/view.rs`) e o nó mostra-as só enquanto é esse rato que mexe (`held/view.rs`; só no Windows). Largar numa
  delas pergunta a quem mostra (`CARRY` 10), que recebe o lote e o guarda ou o passa ao vizinho. Só aceita se dele saiu, há menos de
  5 s, um arrasto largado nessa porta (`land/pull.rs`), e um lote de cada vez. A zona é a da porta desenhada (240 píxeis ao meio da
  borda, 120 de fundo, mais 4 de folga), no tamanho de ecrã que o nó diz, contado como 720 no mínimo. O arrasto tem de começar fora
  dela. Se começou a 36 píxeis ou menos da borda, tem também de ter passado mais para dentro do que ela: pode ser uma barra de
  deslocamento. A Esc anula-o. Um lote que o vizinho não receba fica nas Transferências de quem mostra. Com o rato preso à janela (movimento relativo) não
  se sabe onde largou, e é recusado.
- **Passar a porta com o botão premido, de dentro da projeção** (`land/{beyond,fetch}.rs`): o computador mostrado apanha o arrasto na porta
  e manda `BACK`; quem mostra só o aceita se o seu rato o levou mesmo até lá. A partir daí a referência segue o ponteiro de quem mostra e
  vale o sítio onde o rato está: outro computador da grelha, um monitor daqui (encostado ou não) ou a porta, como antes. Até o `BACK` chegar
  (cerca de 0,1 s) o rato não sai dali: pode ser uma janela ou texto. Ao largar pede-se `SEND` e o lote passa por quem mostra; se demorar mais
  de 25 s a chegar, fica nas Transferências do destino. Levá-lo de volta à janela e largá-lo longe de uma porta não faz nada: o arrasto não
  recomeça lá. O computador mostrado só o apanha nas portas da grelha de quem mostra se este disser `takes_out`. Não há portas com um Linux
  mostrado. **Por ver em máquinas reais.**
- **Efeito de regresso** («A voltar de»): só o pede `offer/home.rs:40`. Sai no regresso com o rato de A e no do
  esqueleto de janela. No regresso de **ficheiros** com o rato de B não sai (`offer/resume.rs:62-71` abre um arrasto
  real e não chama `returning`).
- **Voltar a levar o que já está em casa** com o rato do outro só existe para janelas (`offer/home.rs:53`); com
  ficheiros depende de o sistema aceitar o arrasto injetado.
- **A em Linux, rato alheio**: o regresso é contado por software e não se conta quando a entrada é num monitor à
  parte (`held/reach.rs:73`).
- Prazos: 5 s para o rato passar depois de apanhar e 90 s à vista (`offer.rs:16-18`, `land.rs:17`); a volta por B
  exige empurrão há menos de 3 s (`hub/pilot/homeward.rs:16,50`).

## O que se leva

| Carga | LL | LW | WL | WW | Prova e limites |
|---|---|---|---|---|---|
| Ficheiro qualquer (sem miniatura, `.db`) | S | S | S | S | sem filtro por tipo (`clipboard/files/scan.rs:43-56`) |
| Ficheiro aberto ou a ser escrito | D | D | D | D | se mudar de tamanho, cai o lote todo (`scan.rs:85`, `hub/clipboard/outgoing.rs:133`) |
| Grande (até 512 MB) | S | S | S | S | `clipboard/files/manifest.rs:13` |
| Mais de 32 MB em canal lento | N | N | N | N | `clipboard/files/room.rs:8,19` |
| Vários ficheiros ou pasta | S | S | S | S | 500 entradas, 16 níveis (`manifest.rs:6-7`) |
| Ligações simbólicas, especiais, nomes não UTF-8 | N | N | N | N | saltados sem aviso (`scan.rs:44-50,73`) |
| Nome que o W não aceita | S | N | S | S | recusa a lista toda (`manifest.rs:65`) |
| Ficheiro de imagem | S | S | S | S | é um ficheiro |
| Texto ou imagem arrastados (sem ficheiro) | N | N | N | N | só ficheiros (`dropzone/strip.py:59,110`, `dropzone/screen.rs:136`) |
| Ficheiros virtuais (ZIP aberto, anexo, telefone) | D | D | N | N | W só `CF_HDROP` (`screen.rs:136`); L só com caminho local (`strip.py:66`) |
| Janela em esqueleto: rato de A | S | S | S | S | `hub/appwindow/lift.rs:38-64`; exige acordo de ecrã (`hub/appwindow/gate.rs:16-18`) |
| Janela em esqueleto: rato de B, ida e volta | D | D | D | D | `offer/resume.rs:54-60`, `offer/home.rs:51-66`, `held/reach.rs:83` (em curso) |
| Captura de ecrã (não é arrasto) | D | D | D | D | só pela área de transferência com sessão de ecrã (`hub/clipboard/capture.rs:16-35`), até 32 MB (`clipboard/image.rs:8`) |

No Windows como administrador nenhum arrasto entra na faixa (`dropzone/screen.rs:93`). No Linux sem a extensão não há
referência (`appwindow/linux/strip.rs:42`). Largar em casa numa pasta nunca substitui: um nome que já lá está é saltado
sem aviso (`offer/home.rs:115`).

## Falhas no código, por gravidade

1. Um só ficheiro que não se leia (a mudar, bloqueado, sem permissão) deita fora o lote inteiro.
2. Regresso de ficheiros com o rato do outro computador: sem efeito e dependente de um arrasto injetado.
3. Regresso para A em Linux não é detetado quando o outro entrou num monitor à parte.
4. Um nome inválido no Windows recusa a lista toda, em vez desse ficheiro.
5. Ligações simbólicas, nomes não UTF-8 e nomes repetidos ao largar em casa desaparecem sem aviso.
6. Sem implementação: Android (qualquer sentido), terceiro nó, texto ou imagem soltos, ficheiros virtuais.

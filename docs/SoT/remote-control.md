# Controle remoto (rato, teclado, área de transferência, ecrã e som)

Um só rato e teclado para vários computadores e celulares emparelhados: ao passar
a borda do ecrã, o cursor continua no outro nó. Também se pode abrir o ecrã do
outro numa janela, com som, e controlá-lo ali.

## Quem faz o quê

- **`backend`** (`internal/remotecontrol`, tabela `mesh_remote_control`): o
  emparelhamento de controle, a borda e o interruptor de cada nó. Não vê teclas,
  movimentos nem imagem; pelo gateway leva só bytes cifrados entre os agentes.
- **Agente** (`services/bindnet-remote`, Rust, `bindnet-remote`): corre na sessão gráfica,
  captura, injeta, mostra o ecrã e fala **diretamente** com o agente do outro nó.
- **Programa de computador** (`services/bindnet-desktop/internal/remote`): traz o agente
  dentro de si, lança-o só enquanto houver acordos e fala com ele por linhas JSON
  (`src/ipc.rs`). Sem o programa aberto e com sessão iniciada não há controle.
- **App Android**: rato, teclado e ecrã do computador; e deixa ver e controlar o
  próprio celular sem cabo (ver «Celular pelo app»). Com cabo e adb usa-se o adb.
- **Painel → Ecrãs**: pedir, aceitar, encerrar e posicionar cada nó.

## Emparelhamento de controle

Um acordo **próprio** por cima de um nó já emparelhado, com pedido, aceitação,
validade e fim separados: encerrá-lo não toca nos serviços nem nos ficheiros.

- **Sentido**, visto de cada lado: `receive` (ele controla-me), `send` (eu
  controlo-o) ou `both`. `screen` acrescenta ver o ecrã e ouvir o som.
- **Validade** em minutos, contados da aceitação em cada relógio (0 = enquanto
  durar o emparelhamento, que é sempre o limite). Quem aceita só pode estreitar.
- **Apenas a próxima sessão** (`minutes: -1`, `once.go`): o acordo acaba com a primeira
  sessão que o usar, e depois disso o outro lado tem de pedir de novo. Começa no primeiro uso
  a sério (`started_at`): o rato entra, abre-se o ecrã ou começa a projeção; estar ligado não
  a gasta. Acaba quando se encerra, quando quem controla desliga o interruptor, ou com 60 s
  sem ligação (controle) ou sem projeção (ecrã externo); uma falha mais curta não a acaba.
  Quem aceita pode estreitar qualquer pedido para uma só sessão, nunca o contrário. Um
  Bindnet antigo recusa o pedido como validade inválida.
- **Quem controla liga e desliga quando quiser** (`enabled`), sem nova confirmação
  de quem recebe, enquanto o acordo valer.
- Pode ser pedido junto com o emparelhamento (`planned`: segue quando este for
  aceite) ou a qualquer momento. Qualquer lado encerra; vale logo desse lado e o
  aviso repete-se até chegar. Cada acordo tem a sua chave, que morre com ele.
- **Entre nós** (assinado): `POST /api/mesh/pairing/{id}/control`
  `{action: request|accept|end, grantId, mode, minutes, screen}`, `mode` visto de
  quem envia. Um Bindnet sem esta função responde 404.
- **Celular**: o que o computador pede fica `pending_out` até a pessoa confirmar no app
  (diálogo ou notificação com Aceitar/Recusar). O celular não recebe ligações: vê o pedido
  quando pergunta, a cada 15 s com o app à vista ou com a VPN local ligada. O app também
  pode pedir (`POST`, mesmo corpo) e encerrar, e lê o acordo em
  `GET /api/mesh/pairing/{id}/control` → `{state, grantId, mode, minutes, screen,
  expiresAt}` (assinado, `mode` visto do celular, `expiresAt` em segundos).
- **API do painel** (sessão): `GET /api/remote-control`;
  `POST /api/remote-control/nodes/{id}/{request|accept|end|view}`;
  `PUT /api/{remote-control|external-display}/nodes/{id}` (célula `x`/`y`, interruptor).
- No Linux o sistema pergunta uma vez para deixar injetar e partilhar o ecrã
  (guardado) e, a cada arranque do agente, para capturar (o portal *InputCapture*
  v1 não guarda a escolha). Só pergunta o que o sentido acordado precisa, uma
  janela de cada vez. Partilhar o ecrã sem «Permitir interação remota» não chega
  para controlar, e o painel diz isso. No GNOME, com a autorização dada na instalação,
  não há nenhuma destas perguntas (ver «GNOME: autorização única na instalação»).
- A permissão dos portais fica em nome da aplicação `com.bindnet.Desktop`: o agente
  regista-se com esse nome ao arrancar (`portal/identity.rs`, com a entrada `.desktop`
  que o programa de computador escreve), seja quem for que o arrancou. Espera 2 s pela
  resposta; sem registo, o portal tira o nome da unidade do systemd, como antes.
- A sessão do sistema (`hub/permit.rs`) fecha logo que o acordo acaba, mas aguenta 60 s
  sem canais: reabri-la leva segundos sem imagem nem rato. Sem ligação não entra
  nenhum gesto. Nunca se espera pelo portal com ela trancada, porque ele pode não
  responder. Sem permissão ao fim de 2 s, quem pediu a imagem recebe um aviso.

## Grelha de ecrãs

O painel mostra uma grelha com este computador em `(0, 0)`; cada nó ocupa uma
célula (`x`, `y`; colunas `cell_x`, `cell_y`), numa só modalidade: **controle
remoto** ou **ecrã virtual**. Clicar numa célula escolhe o nó e a modalidade, e
pede a sessão se ainda não existir; arrastar move ou troca.

- O agente navega de célula em célula (`input/grid.rs`), por exemplo
  `A ↔ B ↔ este ↔ C ↔ D`: pela borda vai à célula seguinte nessa direção, só na
  mesma fila. Buracos e nós desligados são saltados.
- **Só se sai por onde a grelha mostra um ecrã**: um nó por baixo do segundo monitor deixa-se
  por cima e mais nenhum lado, e só se entra nele por baixo desse monitor.
  As bordas contam monitor a monitor (`input/edge/borders.rs`): numa que não leva a nada o rato não se capta.
- **Diagonal**: sair junto a um canto (5 % da borda) leva ao nó em diagonal, que
  se atravessa pelo canto oposto, se não houver um ecrã a fazer a esquina entre os dois:
  havendo, passa-se por ele. Sem nó na diagonal, segue-se direito.
- `side` e `position` continuam a ser gravados, derivados da célula, para
  programas antigos. Quem só tem borda recebe uma célula livre nessa direção; por
  isso dois nós na mesma borda passam a estar em fila, e já não a dividem.
- No GNOME o ecrã virtual é colocado do lado da célula (`portal/place.rs`,
  configuração temporária). Só o lado conta, não a distância.
- **Cada monitor na sua célula**: um computador com vários monitores pode separá-los
  (`screens`: nome do monitor → célula; coluna `screen_cells`). O agente anuncia-os
  no `HELLO` (`screens`) e o `ENTER` leva um 4.º byte opcional com o índice do
  monitor, só enviado a quem os anunciou. No Windows os monitores também contam um a um.
  Ao ocupar uma célula, o campo «Ecrã» deixa escolher só um monitor do nó; os outros ficam onde o nó estava, sem
  irem para cima de nenhum outro ladrilho (`lib/displays/grid/single.ts`, `screens/cell/single.py`, `screens/cell/Single.cs`).
- **Monitores deste computador**: o principal fica em `(0, 0)` e os outros
  arrastam-se (`PUT /remote-control/screens`); no GNOME a disposição é aplicada ao
  sistema de forma temporária, e só enquanto nenhum monitor extra tiver saído nesta sessão.
- **Ladrilho largo** (`w`, `h`; colunas `cell_w`, `cell_h`; 0 = uma célula): um nó pode
  ocupar várias células para a direita e para baixo de `x`, `y`, até 5. Entra-se nele a
  partir de qualquer ecrã ao lado, cada um na sua parte da borda (`input/span.rs`), e
  volta-se ao ecrã correspondente. O monitor extra fica ao meio dos que abrange.
- O monitor extra é posto junto ao monitor físico da célula vizinha (`monitorX`,
  `monitorY`, `monitorW`, `monitorH`); sem célula vale `monitorSide`. Só se aplica enquanto
  nenhum monitor extra tiver saído nesta sessão do GNOME (ver «Monitor extra no GNOME»).
- O tamanho ajusta-se puxando as pegas nos lados do ladrilho.
- **A célula é da pessoa, não da sessão**: quando a sessão acaba (daqui, do outro lado, por prazo ou com «Encerrar
  tudo») o nó continua na sua célula, esbatido e com «Sem sessão», e um pedido novo volta a usá-la. Só sai com
  «Retirar» ou quando outro nó é posto no seu lugar; isso limpa a célula das duas modalidades.
- **Sem célula não fica nada aberto**: ao retirar um nó, o agente deste computador acaba o envio do monitor extra
  (a janela no outro fecha-se), fecha a janela «Ver ecrã», deixa de o controlar e esquece o que havia para repor.
  A célula do controle e a do ecrã externo contam em separado: passar de uma modalidade para a outra acaba o que
  era da anterior. Só volta com uma célula nova ou um clique. O acordo não acaba; isso é «Encerrar».
  Só vale do lado de quem retira e para o que ele próprio abriu: o computador visitado não tem na sua grelha quem
  só o usa (`receive`), e para o afastar usa «Encerrar» ou «Encerrar tudo».
- Clicar num nó mostra controlar, projetar e a velocidade do ponteiro. A página Ecrãs só
  tem a grelha; as senhas e quem usa este computador estão em Bindnets (na janela do
  computador, no separador Bindnet).
- **A grelha manda, mesmo com monitores encostados**: se entre dois monitores daqui houver um nó, o rato passa por ele
  e não de um para o outro (`hub/pilot/routes.rs`; `through` em `input/edge/borders.rs`). No GNOME, que não deixa captar
  entre monitores que se tocam, os dois ficam na diagonal enquanto houver nó no meio (`portal/layout/arrange.rs`), o que
  se vê nas definições de ecrã; depois de um monitor extra sair nesta sessão isso já não se pode aplicar. Fica por vedar
  o píxel do canto comum. Sem nó no meio, os monitores que não se tocam ligam-se pelo salto do agente.
- **Nó projetado num monitor daqui** («Projetar neste monitor»): vive na célula desse monitor e só nela; a que tinha
  gravada não conta enquanto durar. Arrastá-lo muda o lugar do monitor, e só sai da grelha ao deixar de o projetar.
  No Linux a janela fica presa a esse monitor (`screen/native/pin.py`): mudar a disposição fazia o GNOME levá-la para outro, e
  ela volta 0,3 s depois de os monitores assentarem. Com o monitor desligado, espera que ele volte.
- **Quem entra só anda pelo que tem no seu mapa** (`input/edge/fence.rs`): entrando num monitor separado, fica nele;
  entrando no nó inteiro, anda em todos menos nos que aqui mostram outro nó. Custa 19 a 24 ns por movimento (17 ns sem cerca).
  A cerca é de quem está a mexer: um gesto recusado não a altera e refaz-se quando mudam os monitores ou o que eles mostram.
  Quem mexe sem ter entrado (o celular como rato) não tem mapa e anda por todos. O tamanho anunciado na apresentação deixa de
  fora o monitor que mostra outro nó. Um nó com UAC ou bloqueio à frente é passado por cima, como um desligado. O que se larga
  num monitor vai para o vizinho desse monitor. No Windows, com um botão premido, o rato passa ao monitor encostado em vez de
  saltar para o nó (uma janela levada à porta vai na mesma para o nó), e um monitor ligado ou retirado é visto de 2 em 2 s. Por fazer: um nó do meio só tem porta do lado por
  onde se entrou, porque não conhece a grelha de quem o controla.
- **A apresentação nova segue por todos os canais** (`link/direct.rs introduce`): cada canal abre com uma, e só por um a antiga ainda
  a caminho noutro chegava depois e ficava a valer (o outro julgava que este computador não se deixa controlar).
- **Arrastar na grelha é um gesto da própria janela**, não um arrasto do sistema: não abre as portas de transferência.
  A mudança grava-se ao largar e o agente aplica-a logo.
- **Aspeto de cada ecrã**, igual em todas as grelhas: a controlar (azul, borda grossa), ligado (verde), nos dois sentidos
  (violeta com setas), à espera (âmbar tracejado), com problema (vermelho, borda grossa), sem sessão ou desligado
  (esbatido), monitor daqui (neutro). A mostrar um nó: moldura interior e o nome do monitor. Escolhido: anel e visto.
- O celular não tem grelha e tem um ecrã só: nele não há nada a ordenar nem a vedar.
- Os monitores virtuais (`Meta-*`) não contam como monitores deste computador.
- A mesma grelha existe no painel web, na janela nativa do Linux
  (`bindnet-desktop/internal/window/native/linux`) e do Windows (`bindnet-desktop/native-window/windows`) e na janela web (`panel/static/grid`).

**Seta de quem é controlado.** No Windows e no GNOME, desde o primeiro gesto remoto até não haver ninguém
dentro, a seta do sistema é a da pessoa pintada no verde do Bindnet; as outras formas ficam. No GNOME é a extensão
que troca o tema do cursor por `bindnet-pointer` (só a seta, herda o resto) e o repõe quando o agente larga o
socket, quando é desligada e no arranque seguinte.

## Ligação entre agentes

Porta **8533/TCP**; canal **22** RFCOMM no Bluetooth. Os dois lados tentam ligar.
Uma firewall no computador tem de deixar entrar 8533/TCP em pelo menos um dos
lados. O app de um celular ligado por USB chega ao agente em `127.0.0.1:8533` (`adb reverse`).
Sem nenhum canal na rede, e só se os dois lados o aceitarem, usa-se a internet direta ou o
gateway (ver «Internet direta» e «Meios de cada sessão»).

- Chave `K = HMAC-SHA256(chave do emparelhamento, "bindnet-control-v1:" ‖ grantId)`. O agente
  recebe `K` do painel com a sessão iniciada, nunca a chave do emparelhamento.
- Pedido: `"BNRC"`, versão `1`, meio (`1` rede, `2` Bluetooth, `3` USB por adb, `4` internet direta),
  papel (`1` quem emitiu o emparelhamento, `0` quem o recebeu), id do
  emparelhamento (16 bytes), chave X25519 efémera (32), `HMAC(K, "client" ‖ anterior)`.
- Resposta: chave X25519 efémera (32), `HMAC(K, "server" ‖ pedido ‖ chave)`.
  Papel igual ao próprio é recusado (evita refletir a ligação).
- Chaves: `HKDF-SHA256(ECDH, sal K, "bindnet-control-v1" ‖ SHA-256(pedido ‖ resposta))`,
  64 bytes: os primeiros 32 de quem liga, os outros de quem atende.
- Moldura: tamanho do cifrado (u32), AES-256-GCM, nonce = 4 zeros + contador u64
  a partir de 0 em cada sentido. Inteiros em big-endian. Conteúdo: tipo (u8) e dados:

| Tipo | Dados |
| --- | --- |
| 1 HELLO | JSON `name`, `os`, `width`, `height`, `accepts`, `addresses`, `bluetooth`; um celular ainda `shares_screen` (omitido se falso) |
| 2 PING / 3 PONG | u64, devolvido igual |
| 10 ENTER | borda por onde entra (u8: 0 esquerda, 1 direita, 2 cima, 3 baixo), posição (u16, 0–65535) |
| 11 LEAVE | larga tudo o que estiver premido |
| 12 MOTION | dx, dy (f32, píxeis) |
| 13 BUTTON / 15 KEY | código evdev (u16), premido (u8) |
| 14 SCROLL | dx, dy (i32, 120 = um passo; positivo desce/direita) |
| 16 HELD | códigos premidos (u16 cada): larga o que já não vem; só repõe modificadores e botões |
| 17 TEXT | texto UTF-8 a escrever |
| 20 CLIPBOARD | texto UTF-8 (máx. 1 MiB) / 21 pedido, sem dados |
| 30 OFFER | JSON `id`, `name`, `size` e, na área de transferência, `clip` (`batch`, `entry`, `dropped`, `carried`, `image`) / 31 ANSWER JSON `id`, `error` |
| 32 CHUNK | id (u32), posição (u64), bytes / 33 ACK id, posição |
| 34 END | JSON `id`, `error` |
| 74 DEBUG_SET | JSON `id` (u64), `on`: ligar ou desligar a depuração do celular, só a quem anunciou `adb` / 75 DEBUG_ANSWER JSON `id`, `result` (`done`, `asking`, `refused`, `expired`, `unavailable`) |
| 76 WINDOW_MOVE | JSON `to` (o `boot` do `HELLO` do computador de destino): quem mostra uma janela solta pede à origem que a passe a outro, só a quem anunciou `window_moves` |
| 40 VIEW | JSON `width` (máx.), `fps`, `audio`: começa ou muda a imagem / 41 VIEW_STOP |
| 42 VIEW_INFO | JSON `width`, `height`, `error` |
| 43 VIDEO | marcas (u8: 1 = imagem-chave), instante µs (u64), H.264 Annex B de uma imagem |
| 44 AUDIO | instante µs (u64), um pacote Opus (48 kHz, estéreo) |
| 45 POINTER | x, y (u16, 0–65535 do ecrã visto) |
| 140 ROUTES | JSON `round` (u32), `addresses` (até 16 `ip:porta`), `certificate` (sha256 em hexadecimal) e, opcional, `flows`; no máximo 4 KiB. Quem não conhece `flows` usa um só fluxo |
| 120 CROWD | JSON `people` (`id`, `name`, `color`, `controls`), `me`, `shared`, `seated`, `refused` |
| 121 CURSORS | por pessoa: `id` (u8), x, y (u16), marcas (u8: 1 tem o rato ou o teclado, 2 o que escrever sai na janela da frente, 4 sítio desconhecido) |

CROWD e CURSORS só vão para quem anuncia `cursors` no HELLO e está a ver o ecrã (ver «Várias pessoas ao
mesmo tempo»).

HELLO é a primeira moldura dos dois lados. Tipos desconhecidos ignoram-se.

## Canais

- Um nó pode ter vários ao mesmo tempo: cada rede em comum (Wi-Fi, cabo, USB-C ou
  Thunderbolt entre computadores, partilha USB do celular), Bluetooth e adb. O
  primeiro canal anuncia os endereços dos outros.
- **Celular por Bluetooth**: o computador publica no BlueZ o serviço
  `b17d0e7a-6c1f-4a6e-9a57-2b9f5a1c8533` (canal 22) e anuncia o seu endereço; o app
  liga-se sozinho, sem emparelhar o Bluetooth à mão. No Android 12 ou posterior pede
  uma autorização. Só o computador em Linux atende.
- O tempo de ida e volta mede-se sempre. **O controle usa o mais rápido** e só
  muda de canal com ganho claro ou se o atual cair.
- **Em uso, o ganho tem de ser provado.** Um rádio parado mede dezenas de vezes mais do que a trabalhar (no
  hotspot, com um celular: 76 ms parado, 1,6 ms com tráfego), e os dois números não se comparam. De 10 em 10 s
  medem-se ao mesmo tempo, e ao mesmo ritmo (20 em 20 ms, menos de 0,7 s), o canal em uso e outro; só se troca
  se o outro ganhar, pela média, em cinco provas seguidas. Um canal que se cala perde a vez logo, como antes.
- **Dois endereços pelo mesmo rádio são um só caminho.** Quem está no hotspot também chega ao computador pelo
  endereço da placa de cabo: vale a placa por onde os pacotes passam, e nunca se troca entre os dois só para
  ganhar tempo.
- **Mudar de canal não para a imagem** enquanto o antigo ainda andar: ela continua por lá até a captura nova ter
  uma imagem completa. Os instantes das imagens nunca recuam, para o outro lado deitar fora o que chegue atrasado.
  Se o canal antigo caiu mesmo, a imagem recomeça e para esse tempo.
- **Imagem, som e gestos por UDP** (QUIC, TLS 1.3), entre computadores e com o celular, ao lado de cada canal TCP de
  rede: um pacote perdido não atrasa os seguintes, e a imagem nunca segura um gesto. O código é um só
  (`p2p/src/near` no agente; o app usa-o pela `libbindnet_p2p.so`). Quem ligou por TCP propõe (`UDP_OFFER`, só a quem
  anunciou `udp`) com a porta e a chave feita para esse canal; o outro responde (`UDP_ANSWER`). As duas seguem pelo TCP
  autenticado e qualquer outra chave é recusada. Sem resposta, tudo continua por TCP. O cabo por adb só leva TCP.
- **Uma paragem do rádio não conta como fila**: uma demora de repente acima de 30 ms só faz encolher o que está em
  trânsito se a volta seguinte também a vir (`quic/rhythm/light.rs`). Medido só na bancada (`udp/bench/air/stall.rs`).
- **Um soluço não recomeça a imagem**: as que chegam juntas descodificam-se todas, que é rápido. Só uma fila de dois
  segundos pede imagem nova, e na janela do computador com metade das imagens por segundo e pedidos cada vez mais espaçados.
- **Ficheiros** entre agentes (até 128 MB), em blocos confirmados um a um, por isso
  mudam de canal a meio sem recomeçar. Sem ligação direta seguem pelo Bindnet, como
  antes, e aí o agente não lhes regula o débito:
  - controle parado: todos os canais ao mesmo tempo;
  - controle em uso: todos os outros canais. Dois endereços na mesma placa de
    rede contam como um só canal;
  - um só canal: divide-se, com pouco em trânsito e débito que baixa assim que o
    tempo de resposta sobe.
- «Em uso» = houve movimento ou teclas há menos de 1,5 s.
- **Imagem e som** seguem pelo canal do controle, à frente dos ficheiros e atrás das
  teclas. Se a rede não acompanha, a imagem recomeça completa, com menos qualidade
  se voltar a falhar, em vez de acumular atraso.
- **Qualidade**: começa em 20 Mbit/s, baixa até 1 Mbit/s numa rede fraca e volta a
  subir quando ela estabiliza (30 s, a dobrar se não resultar). O celular por adb é
  gravado a 12 Mbit/s por cabo e 8 por Wi-Fi, ou menos se o aparelho recusar.

## Serviços, ficheiros e VPN por todos os canais

As ligações de um celular aos serviços do computador (HTTPS: serviços, ficheiros,
internet pela VPN) repartem-se por todos os canais abertos: `src/tunnel/` no agente
e `core/multipath` no app. Se um canal cai, o que faltava confirmar segue por outro
e a ligação continua, sem quem a usa dar por isso.

- **Sessão própria**, na mesma porta 8533, com o mesmo aperto de mão. O
  identificador e a chave derivam da chave do emparelhamento: `HMAC-SHA256` de
  `bindnet-tunnel-v1:id` (16 bytes) e `bindnet-tunnel-v1:key`. Vale enquanto durar o
  emparelhamento, **sem precisar de acordo de controle**. No Bluetooth é outro
  serviço (canal **23**, UUID terminado em `8534`): cada um só aceita uma ligação
  por celular.
- O backend entrega-os ao agente em `tunnels` (`GET /remote-control/agent`); o
  programa de computador lança o agente também só por causa deles.
- **Só chega a `127.0.0.1:443`** do computador, onde o nginx confere o token e a
  assinatura como em qualquer rede.
- **Molduras** (inteiros em big-endian), numa ligação `u32` cujo último bit diz se a
  abriu quem emitiu o emparelhamento:
  - `50` dados: ligação, deslocamento `u64`, marcas `u8` (`1` abre, `2` fim; o fim
    ocupa um lugar), bytes;
  - `51` confirmação: ligação, deslocamento confirmado `u64`, tudo recebido até
    `u64`, pode enviar até `u64`;
  - `52` ligação largada.
- Cada canal tem a sua janela, medida pelo atraso das confirmações (`bulk/pace.rs`).
  Um canal calado há mais de 0,5 s devolve à fila o que levava.
- **O controle tem prioridade**: o meio por onde ele vai fica livre; só sem outro é
  que se partilha, com blocos pequenos e folga. O Bluetooth só leva serviços sem mais
  nenhum canal.
- **Sem canal nenhum** a ligação espera 45 s (8 s se houver gateway, para onde o app
  passa). Para os serviços, o gateway não faz parte do conjunto: passar da rede local para a
  internet recomeça as ligações.
- O app abre os canais com o primeiro uso e fecha-os 60 s depois do último. Se ao fim
  de 1 s não há nenhum, segue pelo caminho direto. Os pedidos curtos (estado, acordos)
  vão primeiro pelo caminho direto, e o portal do hotspot só por ele, porque o
  computador reconhece o aparelho pelo endereço.
- **Entre computadores** os serviços vão por um caminho de cada vez: rede local, internet
  direta, gateway (ver «Serviços entre computadores»). A partilha de ficheiros do agente e o
  controle usam todos os canais.

**Trocar de canal sem se notar**: um canal em uso mede-se a cada 200 ms (parado, 1 s;
10 s nos dos serviços). Sem resposta há 0,5 s perde a vez para outro, mesmo com teclas
premidas; o novo canal repõe os modificadores e os botões. A imagem recomeça logo por uma completa, sem baixar
a qualidade; por Bluetooth começa em 1 Mbit/s. Uma tecla tocada nesse meio segundo pode
perder-se. O que se larga nunca fica para trás: sem canal deixa de ser anunciado como premido no
seguinte, e quem é controlado larga o que estiver premido quando a origem deixa de o confirmar.
Um `HELD` nunca volta a premir uma tecla que se repete (letras, setas, Apagar): um estado velho de quem controla
deixava-a a repetir sem parar. Quem a mantinha premida e a perdeu numa troca de canal tem de a premir outra vez.

**Tecla presa**: só está presa a tecla que o destino continua a introduzir e a origem já não manda. Quem controla,
enquanto tiver teclas ou botões premidos, repete o `HELD` a cada 0,4 s (poucos octetos; sem nada premido não sai
nada). Sem confirmação durante 1,5 s, o destino solta o que estava premido. Uma tecla confirmada dura o tempo que
for. Largar assim só solta: o ponteiro não volta a casa, ninguém sai da sala e o foco não muda. De uma origem
anterior, que não confirma, mantém-se a regra antiga: larga-se se todos os canais ficarem calados durante 1 a 2 s.

## Celular pelo app

Sem cabo, o próprio app mostra o ecrã e executa os gestos, pelo canal que os dois aceitem
(rede local, Bluetooth só para controle, Pangolin ou internet direta). Com cabo e adb, o
computador prefere o adb (rato e teclado completos).

- O app anuncia no `HELLO` `width` e `height` (ecrã real, já rodado), `accepts` (acessibilidade
  ativa e acordo), `shares_screen` e, opcional, `watching` (há onde mostrar imagem; sem o campo,
  vale a largura maior que zero). O computador envia as molduras de sempre (`VIEW`,
  `VIEW_STOP`, `POINTER`, `BUTTON`, `KEY`, `SCROLL`, `MOTION`, `ENTER`, `LEAVE`, `TEXT`, `HELD`)
  e o celular responde `VIEW_INFO`, `VIDEO` e `AUDIO`. Ao rodar, manda um `VIEW_INFO` novo
  seguido de uma imagem-chave.
- **Ecrã e som**: `MediaProjection`, com confirmação no celular a cada sessão, por isso não há
  acesso sem alguém lá. O app pede Android 8 ou posterior; o som só no Android 10 ou posterior e das
  apps que o permitem. Bancos e senhas aparecem a preto; bloquear o ecrã pode parar a captura.
- **Toques, Voltar, Início e texto**: um serviço de acessibilidade próprio, que só injeta durante
  uma sessão e não mexe nos ecrãs que dão autorizações. Com a cortina de notificações, os atalhos
  rápidos ou outro painel do sistema à frente (ou sem se saber qual é a janela da frente) não há
  toques nem teclas, e nenhum gesto começa na borda de cima; Voltar, Início, Recentes e a barra de
  navegação continuam. Instalado fora da loja, o Android 13+ pede um passo extra para o ativar.
- Com o Bindnet ou as definições à frente, os cliques e as teclas do computador são recusados e o telefone diz porquê.
- **O que falta pede-se sozinho**: com um acordo que deixe o computador controlar e a acessibilidade (ou «Deixar
  controlar») desligada, o app pergunta ao abrir e, fechado, avisa por notificação. «Ligar» abre a Acessibilidade do
  Android, onde é sempre a pessoa que confirma: o sistema não deixa um app ligá-la. «Agora não» vale até haver outro
  acordo. O `HELLO` leva `lacks` (`accessibility` ou `switch`) e o computador diz, na grelha, o que falta.
- **Texto**: no Android 13 ou posterior escreve-se como um teclado; antes reescreve-se o texto do
  campo, o que não dá nos campos de senha, e o Enter só no Android 11 ou posterior.
- `VIEW_STOP` do computador com `{"extend":true}` é o fim do monitor extra: o celular fecha a
  projeção e continua a partilhar. Sem dados é «deixa de me enviar o teu ecrã».
- Enquanto se partilha há uma notificação fixa com «Parar»; revogar o acordo corta logo.
- Tudo isto está **por confirmar em aparelho real**.

## Depuração do celular (adb)

No painel («Celular») e no próprio celular liga-se e desliga-se a depuração do Android (`adb_enabled`). A depuração
sem fios do Android não é ligada por aqui.

- O celular só a anuncia (`adb` no `HELLO`, «on» ou «off») com o acordo de controle ativo no sentido certo, o
  interruptor «Deixar o computador pedir a depuração» (desligado por omissão) e a autorização
  `WRITE_SECURE_SETTINGS`, dada uma vez por `adb shell pm grant`.
- **Ligar** só vale por um canal da rede local ou do cabo: nunca pela internet (direta ou gateway), por Bluetooth
  nem por um túnel. O agente escolhe um desses canais e o celular confere por onde a moldura chegou. Pede a entrada
  do Bindnet aberta, e a pessoa aceita no próprio celular, com o bloqueio do aparelho. O pedido cai aos 30 segundos,
  um de cada vez, e depois de uma recusa há um minuto de espera. Com um pedido à espera, o computador não toca em nada.
- **Desligar** vale sempre, por qualquer meio e sem perguntar.
- O painel pede por `PUT /api/remote-control/nodes/{id}/debug` `{"on":bool}`, com sessão e registo de auditoria; o
  pedido vai ao agente em `debugAsk` (`at`, `on`) durante 30 segundos. O estado volta em `debug` (`on`, `state`).
- Desligar a depuração pode fechar a porta do adb por Wi-Fi (`5555`), que não volta sozinha ao religar (visto num
  TCL com Android 11): conta o estado mostrado, não a porta.

## Área de transferência

Dois interruptores por nó, independentes: «Copiar e colar juntos» (texto, ligado por omissão) e «Copiar e colar
ficheiros» (desligado por omissão; campo `clipboardFiles`, ausente = desligado). O de ficheiros tem de estar ligado
nos dois computadores: o que envia e o que recebe aplicam cada um o seu. No controlado liga-se em «Podem usar este computador», no painel
web, ou na secção do nó no painel do programa. Se o outro recusar os ficheiros, o programa avisa quem os copiou,
uma vez até haver um envio que corra bem (o agente conta-o ao programa com `refused`).

**Cada cópia segue logo** (`src/hub/clipboard/shared/`): texto, imagem ou ficheiros copiados aqui vão de imediato para
todos os nós ligados com quem se partilha a área de transferência e que anunciem `shares_copies` no `HELLO`, sem
borda nem foco. O interruptor é o consentimento, nos dois sentidos: também quem só é controlado manda as suas cópias.

- Fica de fora: celulares, quem só vê, sessões fechadas por PIN ou encerradas, e o que um gestor de senhas marcou como
  secreto (no Windows `ExcludeClipboardContentFromMonitorProcessing` e `CanIncludeInClipboardHistory`; no Linux
  `x-kde-passwordManagerHint`). Uma senha copiada de um programa que não a marca segue como outro texto qualquer.
- Seguir logo pede sempre o interruptor da área de transferência. Só com o dos ficheiros ligado, eles continuam a ir ao passar a borda.
- Ficheiros: até 32 MiB por cópia, no envio e na receção. Maiores só seguem ao passar a borda.
- O que chegou de um nó não volta nem é reenviado: ele já o mandou a quem partilha com ele.
- O agente vigia as mudanças enquanto houver um nó com quem partilhar (era só com uma sessão de ecrã). Se o programa que copiou
  ainda a tiver trancada, lê até três vezes.
- `shares_copies` é dito por nó: só o anuncia quem o acordo deixa receber. A quem só vê, ou tem o interruptor desligado, não se envia nada.
- Um pedido feito a um nó que partilha as cópias vale 5 segundos, e acaba quando o rato lá chega: uma cópia nova não se perde por um pedido antigo.
- O que o agente cola para escrever por um celular não é uma cópia e não segue.
- O registo leva uma linha por cópia, com o tipo e o número de nós, nunca o conteúdo nem nomes.
- Limite conhecido: uma resposta com mais de 5 segundos de atraso pode ficar por cima de uma cópia feita aqui entretanto.
- Com um nó antigo fica tudo como abaixo.

Ao atravessar a borda para um nó vai também o
que está copiado aqui; ao voltar, pede-se o dele. Só se aceita o que se pediu há pouco, o que vem de um nó que
pode controlar este computador ou de um com quem se partilham as cópias.

A resposta a um pedido nosso, texto ou imagem, só se escreve se o que está copiado aqui for o mesmo de quando se
pediu, e nunca quando entretanto se mandou algo mais novo ou a nossa imagem ainda ia a caminho: um Print Screen
feito à espera da resposta não se perde. O que quem controla este computador manda sem se pedir escreve-se logo.
Um pedido vale 30 segundos.

**Cadeia de três computadores** (A usa B, e B tem a janela «Ver ecrã» de C), para texto, imagens e ficheiros. Sem
molduras novas; tudo decidido em B (`src/hub/clipboard/chain/`), com os interruptores e permissões de cada par:

- Quando A pede o copiado em B (o ponteiro saiu) e a janela de C está com o foco, B pede primeiro o de C e só
  responde depois de o escrever. C não responde se nada mudou: passados 3 segundos, B responde com o que tem.
- B responde uma só vez a cada pedido. Se aos 3 segundos nada tinha de novo para A, uma resposta atrasada de C
  ainda segue; se já lhe tinha mandado o seu, o de C vai no pedido seguinte. O que segue fora de prazo não se conta
  como entregue (o texto repete-se no pedido seguinte), porque um A antigo pode recusá-lo.
- Em A, a resposta atrasada só se escreve se o copiado for ainda o de quando pediu, também nos ficheiros e nas
  imagens; uma imagem que ninguém pediu, de quem não controla este computador nem partilha as cópias, deita-se fora.
- O que chega de quem controla B passa a seguir também para C enquanto a janela tiver o foco.
- O foco sabe-se pelo que a janela já manda (ganhou ou perdeu o foco, cliques e teclas) e é daquela janela: uma
  nova não o herda. A janela de um nó fechado por PIN não conta. Nada se acrescenta ao caminho do rato e do teclado.
- Limite: com um A antigo (espera 5 s pelo texto e 10 s por ficheiros ou imagem) uma resposta lenta de C só lhe
  chega no pedido seguinte. Por provar em três máquinas reais.

**Imagens** (Print Screen, «copiar imagem»), só entre computadores Linux e Windows que anunciem `copies_images` no
`HELLO`; um nó antigo não as recebe. Seguem o interruptor do texto, «Copiar e colar juntos», nos dois computadores,
e a mesma regra de quem as pode pôr aqui. Vão quando o que está copiado não é texto nem ficheiros.

**Capturas durante uma sessão de ecrã, com um nó antigo** (`src/clipboard/watch`, `src/hub/clipboard/capture.rs`): uma captura não
passa a borda nem muda o foco da janela, seja qual for a ferramenta, por isso o agente vigia as mudanças da área de
transferência. Havendo uma cópia nova que é só imagem, segue logo para os nós com uma janela em uso aqui (com o
foco, ou que o perdeu há menos de 60 s) e para os que estão a ver este computador e mandam nele. O texto e os ficheiros
seguem para ele só à borda e ao mudar de foco. Quem vê aceita sem a pedir a imagem do nó cujo ecrã tem aberto.

- **Linux**: o XFixes do XWayland avisa a mudança, por um programa curto do Python do sistema que só ouve.
- **Windows**: o número de sequência da área de transferência, lido de meio em meio segundo. **macOS**: não há.
- Um nó anterior recusa a imagem que não pediu: de quem está a ver um computador novo, fica como antes.
- Uma janela «Ver ecrã» esquecida ao fundo não leva o que se copia: passados 60 s sem foco deixa de contar.

- Sempre em PNG, até 32 MiB e 64 milhões de píxeis, numa só parte (`clip.image`) pelos blocos confirmados dos
  ficheiros, que cedem a vez ao rato e ao teclado. Fica em memória; não se grava em disco.
- A mesma imagem não se repete nem volta a quem a enviou.
- **Linux**: `image/png` por `xclip` ou `wl-clipboard`. **Windows**: o formato «PNG» ou, sem ele (a tecla Print
  Screen só deixa um mapa de bits), o mapa de bits convertido; ao colar ficam os dois. **macOS e celular**: não há.
- Por provar em máquinas reais, sobretudo o PowerShell no Windows.

**Ficheiros**, só entre computadores Linux e Windows que anunciem `copies_files`; os outros recebem texto.

- Segue primeiro a lista (nomes e tamanhos) e depois cada ficheiro, pelos blocos confirmados dos ficheiros, que
  cedem a vez ao controle. Um lote usa um número aleatório em `clip.batch`; `clip.entry` 0 é a lista.
- Limites: 500 ficheiros e pastas, 512 MB por lote, 16 níveis e lista até 128 KiB. No Windows cada caminho vai até
  200 carateres.
- Só com Bluetooth, internet direta ou gateway abertos, o lote vai até 32 MB. Quem recebe exige ainda que sobrem
  256 MB livres no disco depois do lote.
- No Windows cada ficheiro recebido leva a marca «vindo da Internet» (`Zone.Identifier`, `ZoneId=3`).
- A gravação em disco corre num fio próprio, fora do que leva o rato e o teclado. Ensaio com 20 ms por escrita a
  30 MB/s: teclas (p95) a 24,5 ms com a gravação no fio do controle e a 4,0 ms no fio do disco (3,6 ms paradas).
- A lista é validada inteira antes de se tocar no disco: sem caminhos absolutos, `..`, carateres de controlo, nomes
  repetidos nem, no Windows, nomes reservados. Uma falha recusa o lote. Ao enviar, ligações simbólicas, junções e
  ficheiros especiais ficam de fora.
- O que chega fica em `remote-clipboard/<nó>/<lote>`, na pasta do agente, e só passa para a área de transferência
  com o lote completo, se se conseguiu ler o que estava copiado e a pessoa não copiou entretanto outra coisa. Nada é aberto nem executado. Os lotes
  antigos desse nó saem, e o arranque do agente limpa a pasta.
- Desligar o interruptor dos ficheiros deita fora o lote a meio e cancela o envio.
- **Linux**: a lista `text/uri-list`; ler os ficheiros copiados pede o `xclip`. **Windows**: a lista de ficheiros da
  área de transferência, pelo PowerShell, com os caminhos pela entrada padrão. **macOS e celular**: só texto.
- Não há cortar (os originais ficam). Arrastar e largar para uma janela é um envio à parte (abaixo).

**Por provar em máquinas reais:** copiar e colar entre dois computadores, em Linux (GNOME) e em Windows, e o atraso
do rato e do teclado enquanto um lote segue. Há só testes automáticos, com a área de transferência simulada.

## Porta de transferência

Com um arrasto (ficheiro ou janela) e um vizinho, a borda do lado dele mostra um meio círculo com o nome do destino, ao
meio (240 px ao longo da borda, 120 para dentro). **Só o que entra na porta passa**; no resto da borda vale o que o
sistema faz (mudar de área de trabalho, mosaico, encostar). Ao chegar ao outro computador aparece a outra metade, à
mesma altura relativa. Sem arrasto, o ponteiro passa pela borda toda, como antes.

- **Cada porta é de um monitor** (`on`, a área dele) e só aparece no lado em que a grelha tem lá um nó. Com alguém a
  controlar de fora, só a do lado por onde entrou. Uma extensão do GNOME antiga ignora `on` até se voltar a iniciar sessão.
- GNOME (`extension/door`): o arrasto de ficheiros vê-se pelo ícone que o segue (sem relógio em repouso); enquanto
  dura, a barreira da captura encolhe à porta. Dentro dela, `actionMoveWindow` (usado por extensões como o Desktop
  Cube) e o mosaico do `tiling-assistant` não atuam, e o mosaico do próprio GNOME desfaz-se. A extensão confirma com
  `{"e":"doors"}`: a de uma sessão antiga não o faz e a borda toda continua a passar.
- Windows (`appwindow/windows/portal`): fio próprio; um arrasto de ficheiros reconhece-se pela janela `SysDragImage`
  ou por um ponteiro fora do comum. O Aero Snap desliga-se só enquanto uma janela está dentro da porta.
- Um arrasto que o sistema não dá a ver (sem ícone, XWayland) porta-se como antes.
- **Por experimentar:** o Windows inteiro; em GNOME, a barreira de pressão do Desktop Cube e as barreiras encolhidas
  numa sessão real.

## Largar ficheiros na borda

**Entre dois nós que dizem `ghost`, a travessia é por referência** (só ensaiada em testes e num GNOME isolado):
a faixa apanha os caminhos sem se ver e nunca aceita o largar, o arrasto de cá é cancelado (Escape) e só depois
o rato atravessa. Nada se envia até se largar o rótulo que segue o ponteiro; a pasta é o ambiente de trabalho,
a janela do Explorador (e a subpasta apontada) ou a do Ficheiros do GNOME (só a pasta da janela), senão
Transferências. Escape ou voltar atrás desiste (num GNOME que recebe com o próprio rato, só voltando atrás).
A referência diz onde vai cair e, parada cerca de 0,7 s sobre uma janela que não está à frente, traz essa janela para
a frente (só janelas visíveis em parte; as tapadas por inteiro, com Alt+Tab, sem largar o botão). No GNOME mostra o
ícone do tipo de ficheiro. Largados sobre outra aplicação, os ficheiros guardam-se nas Transferências e arrastam-se
de lá para ela com um arrasto verdadeiro (só cópia, com o botão injetado, sempre solto no fim). Só se faz depois de
largar de facto, com os mesmos acordos e permissões, até 15 s depois, com o ponteiro parado no sítio, a mesma janela
por baixo e nenhum botão premido; nunca em janelas de administrador nem com o ecrã bloqueado; o Escape cancela. Se
não se puder ou a aplicação recusar, ficam nas Transferências. No GNOME pede a permissão do sistema para mexer neste
computador e a extensão nova carregada. Voltar com a referência para o computador que controla não exige que este se deixe controlar.
Cada travessia que não acontece deixa a razão no `agent.log` (linhas `atravessar ficheiros:`, só textos fixos).
O que se segue vale para as versões sem `ghost`.

**Implementado com testes automáticos, ainda não experimentado em máquinas reais.**

Arrastar ficheiros ou pastas do gestor de ficheiros até uma borda que dá para um computador que este controla faz
aparecer uma faixa com o nome dele; ao largar lá, seguem e guardam-se **logo nas Transferências** do destino, sem
pedir para aceitar. Nunca se substitui o que existe («nome (2)»); no Windows mantêm a marca «vindo da Internet».

- Pede o interruptor «Copiar e colar ficheiros» nos dois lados. Desligado cá, a faixa diz porquê; desligado lá, o
  destino recusa e avisa-se. Vai pelo mesmo lote de copiar e colar, com os mesmos limites (500, 512 MB, 16 níveis,
  32 MB em canais lentos, sem ficheiros especiais), mais o campo `dropped`, só a quem anuncia `drops` no `HELLO`.
- O destino só o aceita de quem o controla (um pedido dele não basta). Por isso há faixa só na direção em que se
  controla, e um arrasto feito à distância, no computador controlado, ainda não é apanhado. A regra de quem arrasta é
  a das janelas: o de um nó nunca vai para um terceiro.
- A largada não toca na área de transferência e o lote tem lugar próprio: copiar e colar não o interrompe.
- Com um botão premido, a borda que dá para quem recebe **deixa de levar o rato** para lá (abre a faixa, também num
  arrasto que não seja de ficheiros; fecha-se sozinha). Sem botão premido nada muda.
- **GNOME** (precisa da extensão `bindnet-window@bindnet` carregada): ao bater na borda o rato atravessa como sempre
  e, em paralelo, a extensão diz se o botão está premido; se estiver, o rato volta e a faixa (GTK 4, no Python do
  sistema) é posta pela extensão. **Windows**: o gancho do rato já existente vê o botão premido nesse instante; a
  faixa é uma janela nativa que recebe `WM_DROPFILES`.
- Em repouso não há janela nem relógio, e nada se faz no movimento do rato.
- O destino diz no `HELLO` se tem o interruptor ligado para este nó (`takes_files`, opcional): desligado lá, a faixa
  diz porquê em vez de prometer o envio.
- Com o rato de outro computador a arrastar num computador controlado, a faixa (ou a travessia por
  referência) abre na borda por onde ele entrou, no Windows e no Linux; o destino tem de aceitar, como sempre,
  quem o controla. Como o rato injetado não passa por nenhuma barreira, no Windows pede-a quem injeta; no Linux
  conta-se o caminho do ponteiro (uma soma por movimento) e, com o botão principal premido na borda de entrada,
  pergunta-se à extensão. Num monitor extra ainda não. A apanhar, o ponteiro mostra «copiar», não «proibido».
- Largar confirma-se com um aviso do sistema nos dois lados; um envio que falhe também. Um arrasto
  sem ficheiros no disco (de dentro de um ZIP, de um telefone, de um anexo) mostra o proibido e, no
  Windows, a faixa diz porquê.
- Uma faixa em que nenhum arrasto entrou não volta a abrir durante 5 s: o rato atravessa. Sem isto, um botão que o
  sistema julgasse premido trazia o rato de volta a cada passagem.
- Na captura direta do GNOME, barreiras novas esperam que o rato volte: desligar a captura com ele noutro nó
  puxava-o para casa.

## O que se vê a seguir o ponteiro

- Ficheiros: cartão com a miniatura (imagem, ou a que o gestor de ficheiros já fez) ou o ícone do tipo, o nome,
  quantos mais, o computador de origem e onde vai cair. Janelas: esqueleto proporcional ao monitor do destino, com o
  título e o ícone da aplicação. Claro ou escuro como o sistema (`card.js` no GNOME, `dropzone/ghost` no Windows).
- A miniatura vai em `CARRY` (73) tipo 7: lote, largura e altura (`u16`, 1 a 96) e os píxeis RGBA, só a quem anuncia
  `previews`. Gera-se à parte (`src/preview`), segue uma vez, na fila dos ficheiros, **só depois de o arrasto estar no
  outro computador** (antes de se largar, é o único conteúdo que sai) e nunca por Bluetooth.

## Atravessar o arrasto para o outro ecrã

**Testes automáticos com sistema a fingir; nada disto foi experimentado em máquinas reais.**

Na faixa, largar continua a guardar nas Transferências. Empurrar o arrasto até ao extremo do ecrã **leva-o** para o
outro computador, onde se larga na pasta apontada (gestor de ficheiros ou ambiente de trabalho), sem pedir para aceitar.

1. A faixa lê os caminhos à entrada (GTK com `preload`; Windows com `IDropTarget`). O extremo só conta depois de o
   ponteiro ter estado uns píxeis para dentro (a faixa abre com ele já encostado), e só com o botão principal. Então os
   ficheiros seguem (`Clip::carried`, só a quem anuncia `carries`; esperam em `remote-drops`) e o arrasto local é
   cancelado com Escape. No GNOME só se a extensão carregada disser que o sabe fazer (`carries` na resposta a `held`).
2. A pessoa continua a empurrar, com o botão premido. Atravessado o rato, e só se o sistema ainda vir o botão
   premido, segue `CARRY` (73): `1` e o número do lote. Sem atravessar em 5 s desiste-se (`0` e o número).
3. O destino, com o lote e o `CARRY` do mesmo número (por qualquer ordem), põe uma janela mínima debaixo do cursor.
   Enquanto ela se prepara o ponteiro do nó não mexe, e só se carrega se o cursor estiver mesmo por cima dela
   (Windows `WindowFromPoint`; GNOME a extensão). Começa um arrasto **só de cópia** (`SHDoDragDrop`; `Gtk.DragSource`).
4. O largar do nó larga logo no destino, sem passar pela vez entre controladores. Antes de os ficheiros chegarem:
   desiste-se, com aviso no registo. Escape, saída do nó, queda, perda de controlo ou o interruptor desligado: Escape
   **antes** de largar o botão no destino, e nada se copia. No Windows um gancho de `panic` larga o botão.

As regras de largar na borda valem todas. Um lote cancelado apaga-se logo; um largado apaga-se 10 minutos depois
(o programa de destino ainda o pode estar a copiar) ou no arranque seguinte. Um lote nunca é arrastado por um gesto
que não seja o dele.

### Ir e voltar sem largar (arrasto começado no computador controlado)

Trazidos para casa os ficheiros arrastados no computador controlado, voltar lá com o botão ainda premido recomeça o
arrasto lá, com os mesmos ficheiros e um botão injetado; pode-se largar ou trazê-los de novo, as vezes que se quiser.
Nada é enviado nem copiado antes de largar. Usa o `CARRY` 1 com o número da oferta, só a quem anuncia
`drag_resumes`; com um par antigo, voltar desiste, como antes. O arrasto recomeçado oferece só copiar. Cobre
ficheiros e este sentido; o arrasto começado no computador de quem controla e as janelas ainda desistem ao voltar.
Linux e Windows. **Por experimentar em máquinas reais.**

## Largar ficheiros numa janela

Arrastar ficheiros para a janela «Ver ecrã», o monitor extra ou a janela solta envia-os para o nó dessa janela. Não
pede a permissão «Copiar e colar ficheiros»: é um envio explícito e o destino aceita-o na caixa de entrada antes de
o guardar.

- A página manda um `POST` por ficheiro ao servidor local do visor (`Host` e `Origin` conferidos, segredo próprio de
  cada janela, anulado quando ela fecha). O agente grava-o em `remote-drop/` (pasta privada), envia-o pelo envio de
  ficheiros de sempre, que cede a vez ao controle, e apaga-o. A pasta limpa-se no arranque.
- Limites: 128 MB por ficheiro, 20 ficheiros por largada (contando os de dentro de pastas), um de cada vez.
- Largar uma pasta entra nela e manda cada ficheiro com o caminho relativo dentro dela, num cabeçalho à parte
  (`X-Relative-Path`); quem aceita do outro lado volta a criar essa pasta dentro das Transferências. O caminho
  chega sempre sanitizado (sem `..`, sem absolutos, cada nível com nome só seu) e nunca escolhe onde o ficheiro
  fica enquanto espera aceitação: isso continua a ser sempre um nome ao acaso.
- Só com o nó ligado, e não para celulares. Fechar a janela não cancela o ficheiro que já saiu dela.
- Entre o agente e a janela deste computador usam-se as molduras 128 (segredo) e 129 (percentagem); entre nós nada
  muda.
- Por experimentar num navegador com dois computadores reais.

## Janelas de administrador no Windows

O agente não pede elevação nem `uiAccess`: o Windows recusa-lhe os gestos numa janela de administrador e no ecrã
seguro. Não se contorna; deteta-se e avisa-se.

- De 300 em 300 ms vê-se se o que está em foco é de um processo elevado, se o ecrã seguro está à frente ou se um
  `SendInput` foi recusado há pouco.
- **Windows controlado**: o que estava premido é largado (e a largada repete-se quando voltar a ser aceite). Os dois
  veem o aviso; o outro recebe a moldura `BLOCKED` (72), se anunciar `hears_blocked`. O resto depende do que é:
  - **Ecrã seguro** (UAC, bloqueio): o ponteiro do outro volta para casa e teclas e botões ignoram-se até ele sair.
    Só fica, e responde, quem o dono autorizou nesse Windows ([uac-control.md](uac-control.md)). Enquanto dura, a
    entrada dos outros é recusada (`SENT_HOME`), também com vários a controlar. O segundo byte de `BLOCKED` (1: ecrã
    seguro) fecha a borda de quem controla durante 1 s por aviso, para o rato não ir e vir; é curto para um aviso do fim
    perdido não a deixar fechada. Até 2027-01-01 a entrada era aceite e o rato ficava preso: visto num Windows 11 real,
    onde `SendInput`, `SetCursorPos` e `GetCursorPos` dão erro 5 (acesso negado) enquanto o UAC está à frente.
  - **Janela de administrador em foco**: o ponteiro **fica** e os botões continuam; só as teclas se ignoram. Clicar
    numa janela comum tira o foco à de administrador e tudo volta. Até 2026-12-31 tratava-se como o ecrã seguro: bastava
    abrir um programa como administrador para, à distância, não haver como sair dele. Como o Windows pode ignorar o
    `SendInput` com essa janela em foco, o cursor põe-se com `SetCursorPos` e, antes do clique, pede-se o foco para a
    janela comum debaixo dele (`elevated/escape.rs`). A janela de administrador nunca recebe nada nosso.
    **Por confirmar num Windows real**: se o sistema dá o foco (se não, fica no `agent.log`).
- Enquanto dura, o Windows **continua a anunciar que se deixa controlar** (`accepts`): a recusa passa sozinha. Até
  2026-12-31 um gesto recusado num UAC tirava-o da grelha dos outros nós, e só um gesto aceite o repunha, que já
  ninguém podia mandar: ficava fora até o agente reiniciar.
- **Windows a controlar**: o rato e o teclado voltam a ser só dele e o outro computador larga o que tinha premido.
- O aviso aparece no estado do programa e no botão «Interagir» da janela do ecrã; não há notificação do sistema.
- Por experimentar num Windows real.

## Estado da janela do monitor extra

Quem estende o ecrã pode pedir, no programa, que a janela do monitor extra no outro computador fique maximizada, em
ecrã inteiro ou restaurada.

- O pedido é o `VIEW_INFO` de sempre com o campo `window` (`maximize`, `fullscreen`, `restore`), enviado só a quem
  anuncia `window_state`. O agente de destino intercepta-o: nunca chega à página.
- Só se aplica à janela de monitor extra aberta a pedido desse nó, no máximo uma vez por segundo.
- **Só o Windows o anuncia.** A janela toma por instantes um título provisório, por onde o agente a encontra, e é
  mudada de forma assíncrona. No GNOME não se anuncia e o botão não aparece.
- Por experimentar num Windows real.

## Janela solta (em preparação)

Objetivo: com o controle aceito, arrastar uma janela pela borda faz o outro nó mostrar só ela, sem a barra da página,
e devolver rato e teclado. A aplicação continua a correr na origem.

**Ligado ao centro do agente, ainda não experimentado em máquinas reais.**

- Capacidades no `HELLO`: `windows` (sabe mostrar uma janela) e `window_source` (sabe ser a origem). Só há envio
  quando a origem a tem e o destino anuncia `windows`; qualquer sistema pode ser destino.
- A moldura `WINDOW_OPEN` (70) leva o tamanho e o título. Depois o percurso é o de sempre: `VIEW`, `VIDEO`, gestos e
  `VIEW_STOP`. O visor não tem a barra da página (`frameless`).
- Mudar o tamanho do visor muda o da janela na origem (`WINDOW_RESIZE`, 71), se esta anunciar `window_resizes`. A
  janela nunca sai do monitor de origem e o programa pode impor um mínimo. O visor não muda de tamanho quando é a
  origem que muda: a imagem ajusta-se dentro dele.
- Pede o acordo de controle com ecrã. Os gestos passam pelas verificações de sempre; revogar, perder a ligação ou
  fechar o visor larga as teclas e devolve a janela. Só funciona com um único nó a controlar.
- **Um só rato:** quem controla também pode arrastar, no computador controlado, a janela que quer trazer, mas ela
  **só passa para o próprio nó que tem o botão premido**, nunca para um terceiro, e nunca com várias pessoas a
  controlar. Esse nó já controla e vê o ecrã: não ganha nada que não tivesse. Se não se souber de quem é o arrasto,
  não passa. Quem está sentado no computador continua a levar janelas para qualquer vizinho.
- Cada arrasto que não passa deixa a razão no `agent.log` (linhas `janela:`, sem títulos nem caminhos): onde estava
  o cursor e, sempre que muda, as bordas que recebem e o que falta a cada nó ligado (nome e os três requisitos). Se o destino já vê o ecrã da origem («Ver ecrã» ou monitor extra), a janela não passa e o painel diz
  porquê.
- **Contorno em vez de largar na borda:** se o destino anuncia `window_ghost` (e a referência dos ficheiros), a janela
  arrastada que empurra essa borda fica no sítio (o agente cancela o arrasto com Escape), o rato passa com o botão
  premido e um contorno proporcional segue o ponteiro; só ao largar é que a origem apanha a janela e envia
  `WINDOW_OPEN`. Usa o caminho da referência: `CARRY` (73) tipo 5 (mostrar o contorno) e 6 (devolvê-lo a quem levou a
  janela com o rato dele), com o lote, largura e altura em milésimos do ecrã (u16) e o título; `SEND` e o cancelar
  são os da referência. Os acordos são os de sempre, vistos dos dois lados: no sentido origem → destino o destino tem
  ainda de poder controlar a origem e ver o ecrã. O visor aparece onde o contorno foi largado (no GNOME move-o a
  extensão, que no GNOME é também quem avisa que o ponteiro parou na borda). Com um nó sem `window_ghost`, a janela
  passa como antes. **Por experimentar em máquinas reais.**
- **Largar no monitor que mostra um nó** («Projetar neste monitor»): a janela passa para esse nó, como se tivesse entrado
  pela porta dele, com os mesmos acordos e o mesmo caminho do contorno. Abre lá no lugar normal dos visores, ainda não
  no ponto onde foi largada, e vê-se na projeção. Num monitor só deste computador o Bindnet não faz nada: quem muda a
  janela é o sistema. Desistir com Escape não a envia. Sem acordo que o cubra, fica cá e o painel diz porquê. Se outra
  janela daqui já tapar a projeção, largar ali também envia (por afinar). Igual em Linux e Windows; o fim do arrasto foi
  ensaiado num GNOME 50 à parte com dois monitores. **Por experimentar em máquinas reais.**
- **Faixa lateral na origem:** enquanto a janela está solta, uma pega na borda direita do ecrã abre um painel com a
  miniatura ao vivo, «Desvincular» (como puxá-la de volta: o visor do outro fecha-se) e «Fechar» (pede à aplicação
  que feche). Uma janela de cada vez. Os gestos presos à janela não saem dela. A janela fica no sítio, tapada pela
  cortina (abaixo), porque os gestos são injetados onde ela está. **Por experimentar em máquinas reais.**
- O que depende do sistema de origem está atrás de `src/appwindow/system.rs`: Windows e GNOME 50. Android é só
  destino (por fazer); macOS fica para depois.

### Desfazer o espelho

«Desfazer espelho de janelas» (bandeja e início da janela, em qualquer dos lados) é a saída de emergência e não
depende de o outro lado responder: a origem repõe a janela e manda fechar o visor; o destino fecha o visor e envia
`VIEW_STOP`; o que ia a atravessar cai e o rato volta a casa. Sozinha, a janela volta quando o destino recusa o visor
ou ele não abre (`VIEW_STOP`), quando não pede a imagem em 10 s, quando a ligação ou o acordo acabam e quando a
captura termina.

O visor tem a proporção da janela de origem (`width`/`height` do `VIEW_INFO`; no navegador, o tamanho da imagem).

### Mudar o espelho: o visor nunca é espelhado

Arrastar o visor de uma janela é mover o espelho. O visor leva no título uma marca que não se vê (U+2063), e nenhum
visor (nem «Ver ecrã», nem o monitor extra) passa a ser uma janela espelhada.

- **Para a origem:** o visor fecha-se e a janela volta a ver-se lá, sem cortina. Funciona com origens antigas.
- **Para um terceiro:** o visor pede à origem (`WINDOW_MOVE`, 76). A imagem segue sempre direta da origem para o
  destino; quem pediu não reencaminha nada nem ganha direito nenhum. O anterior só se desliga quando o destino pede a
  imagem; sem isso em 20 s, o espelho fica onde estava. A origem tem de estar ligada ao destino.
- **Autorização na origem:** se o acordo já deixa o destino controlá-la e ver o ecrã, passa sem perguntar. Senão,
  pergunta-se à pessoa sentada na origem, em vermelho, com o nome do computador, o que passará a ver e controlar,
  «Recusar» por defeito e 20 s para responder (sem resposta recusa). Enquanto a pergunta está à vista, os gestos que
  chegam de outros nós não contam. Recusado, o mesmo destino não volta a perguntar durante 30 s.
- **Empréstimo:** aceite, vale só para aquela janela e enquanto durar o espelho (`granted` em `WINDOW_OPEN`, só a
  quem anunciou `window_borrows`). Dá só os gestos presos à janela: nada de ecrã, borda, ficheiros ou área de
  transferência, e nada fica no acordo. Fica no histórico como «janela emprestada».
- Com uma origem sem `window_moves`, o visor diz que é preciso atualizá-la. A pergunta usa o `zenity` no Linux (sem
  ele a resposta é não) e uma janela própria no Windows. **Por experimentar em máquinas reais.**

### Ícone do visor

O visor de uma janela mostra na barra de tarefas o ícone da aplicação de origem com o do Bindnet pequeno no canto;
sem o de origem (origem antiga, ou canal só de Bluetooth), o do Bindnet. A origem manda-o uma vez por visor, num
`VIEW_INFO` (`icon`, 48 × 48 em base64), só a quem anuncia `window_icons`; o destino confere o tamanho, compõe-no e
entrega-o ao visor como PNG. No GNOME em Wayland o visor próprio cria, enquanto está aberto, uma entrada de
aplicação escondida com esse ícone; no Windows o agente dá à janela o ícone e uma identidade própria na barra. Com
o visor no navegador em Linux só muda o ícone da página. **Por experimentar em máquinas reais.**

### Cortina na origem

Enquanto a janela está espelhada, uma tampa opaca com moldura vermelha cobre-a e diz para onde foi («Espelhada em
…»). A janela não sai do sítio: os cliques passam pela tampa e a captura, que é só da janela, não a apanha. Acompanha
mover, redimensionar e ecrã inteiro, esconde-se noutra área de trabalho e sai quando a sessão acaba, a ligação cai, a
extensão é desligada ou o agente morre. Igual em Linux e Windows.

- Esconde o que está na janela e não liberta o espaço. Quem está sentado clica através da cortina na própria
  janela. Com a janela escondida de verdade, o rato dele passa para o que está por baixo, e ela só o apanha no
  instante em que o outro computador lá clica, roda a roda ou arrasta (no Linux o efeito deixa de se poder apanhar;
  no Windows leva `WS_EX_TRANSPARENT`). Não se move nem encolhe. O teclado de quem está sentado continua a ir para
  ela se for a que tem o foco, até clicar noutra. **Por experimentar em máquinas reais.**
- Menus e diálogos da aplicação podem aparecer por cima por instantes; a miniatura da faixa lateral e as vistas do
  sistema (Atividades, Alt+Tab) continuam a mostrar o conteúdo.
- Um ecrã virtual oculto foi posto de parte (2026-12-30): um só rato e teclado, o risco de derrubar o GNOME 50 e, no
  Windows, um controlador por compilar e assinar.
- **Linux:** ensaiado num GNOME 50 sem ecrã. **Windows:** só compilado.

### Origem no GNOME

- Uma extensão do GNOME Shell (`bindnet-window@bindnet`, do instalador) só diz qual janela se arrastou e onde foi
  largada, e põe-na visível no monitor principal, com moldura vermelha, enquanto está solta. Fala com o agente por um
  *socket* na pasta de execução da sessão, que só aceita o `gnome-shell` do mesmo utilizador.
- A imagem é só a dessa janela (`RecordWindow` do Mutter), mesmo tapada; minimizada não há imagem. Os diálogos que o
  programa abre noutra janela não vão.
- Os cliques e a roda só entram se a janela estiver à frente; as teclas só se tiver o foco.
- Só se anuncia `window_source` no GNOME 50 e com a autorização direta dada na instalação. A extensão é carregada no
  início de sessão seguinte à instalação.
- Ensaiado num GNOME 50 à parte, sem monitor: arrasto até à borda, captura só da janela, clique, tecla e
  redimensionamento. **Por experimentar** numa sessão real, com vários monitores, escala fracionária e XWayland.

### Consumo

A representação custa recursos nos dois lados. No Linux a janela solta abre num **visor próprio** (GTK 4, H.264
descodificado por VA-API, `src/screen/native/`): leva rato, teclado, roda, redimensionamento, fecho, área de
transferência ao ganhar e perder o foco e ficheiros largados. Vai dentro do agente e corre no Python do sistema; se
faltar alguma peça abre o navegador, como no Windows e no macOS. Precisa de `python3-gi`, `gir1.2-gtk-4.0`,
`gir1.2-gstreamer-1.0`, `gstreamer1.0-gtk4`, `gstreamer1.0-plugins-bad` e do controlador VA-API da placa.

Medido com o visor próprio, a mesma imagem de 1280×720: 14 % de CPU e 108 MB a 60 imagens/s, 0,6 % e 63 MB a 2
imagens/s. Do envio da imagem até aparecer no monitor do destino (inclui a captura da medição, igual nos dois): visor
próprio 54 a 57 ms (p95 69 a 72), navegador 69 a 71 ms (p95 82 a 114).

Quando há VA-API, a imagem de um ecrã ou de uma janela é convertida e reduzida na placa (`vapostproc`). No ecrã inteiro,
da captura até sair codificada (mediana, duas voltas): a 1920×1080 passou de 101 e 163 ms para 84 e 106 ms, e a CPU da
captura de 54–79 % para 20–25 %; a 1280×720, de 121 e 132 ms para 91 e 85 ms, e de 70–81 % para 19–22 %.

Tabelas anteriores (antes destas duas alterações, para comparação):
Medições de 2026-12-28 num computador com placa Intel, num GNOME à parte sem monitor. CPU em percentagem de um núcleo,
GPU em percentagem de tempo dos motores de desenho e de vídeo, memória em PSS. Não contam o agente nem a rede.

Destino, imagem de 1280×720 (só o visor; o `gnome-shell` soma mais 5 a 9 % de CPU a 60 imagens/s):

| Visor | 60 imagens/s: CPU | GPU desenho / vídeo | Memória | 2 imagens/s: CPU |
| --- | --- | --- | --- | --- |
| Navegador (Chrome, o de hoje) | 40 a 49 % | 7 / 9 % | 330 a 373 MB | 1,5 a 8 % |
| Janela GTK4 própria com VA-API (protótipo em Python) | 9 a 11 % | 5 / 9 % | 159 a 202 MB | 0,3 % |
| `waylandsink` com VA-API, sem moldura nem entrada (limite inferior) | 4 % | 0 / 7 a 8 % | 80 MB | 0,2 % |

A memória do navegador é a de uma instância nova; com ele já aberto, a janela acrescenta menos.

Origem, janela 1280×650:

| Situação | Programa | Captura e codificação | `gnome-shell` |
| --- | --- | --- | --- |
| Parada, só o programa | 0 % | | 0,3 % |
| Parada, solta (2 imagens/s) | 0 % | 2 %, 38 MB | 0,3 % |
| A redesenhar, só o programa | 32 % | | 10 % |
| A redesenhar, solta (como está hoje) | 27 % | 40 %, 45 MB | 31 % |
| A redesenhar, solta, a converter na placa (`vapostproc`, por aplicar) | 30 % | 10 %, 38 MB | 12 % |

O limite de 50 MB e de 5 % de CPU do projeto **ainda não se cumpre** no destino com um visor completo.

## A doca da projeção e do «Ver ecrã»

Proposta C (`docs/propose/designer/projecao-e-ver-ecra`). Feita na janela da projeção do Linux (`screen/native/dock`) e na página do «Ver
ecrã» (`screen/page`, `viewer.html`); no Windows está em curso.

- Tudo o que há para dizer sobe da base e a imagem encolhe: nunca fica tapada. Na janela do Linux isto não pede outro tamanho ao outro nó.
- Com várias coisas a dizer mostra-se a mais urgente (`ORDER`); ao sair, volta a seguinte.
- Em projeção e em ecrã inteiro a doca esconde-se. Abre com o rato parado 1 s ao meio da última linha da imagem, sem botões premidos.
- Em projeção, um traço verde ao meio da base diz que a doca sobe dali. A imagem parada, ou com a ligação caída, fica a 60 % da luz.
- Na projeção do Linux, a doca aberta diz a ligação por onde vem a imagem, a latência dela (ida e volta, não o atraso da imagem) e quantas
  pessoas lá estão. O agente manda-o na moldura `PATH`, só quando muda e no máximo uma vez por segundo; nunca abre a doca.
- Um UAC daqui só se recusa, e «Recusar» fica pronto 1 s depois do pedido. Responder «Sim» daqui ainda não existe ([uac-view.md](uac-view.md)).
- Com o PIN pedido, as teclas voltam sempre à caixa e nenhuma carregada segue para o outro nó.

## Janela da projeção no Windows

«Projetar neste monitor» abre no Windows uma janela própria (`src/screen/win/show/`), como o visor do Linux: cobre logo o
monitor escolhido, sem moldura nem barra de tarefas, e volta a ele quando os ecrãs mudam.

- **Outro processo**: é o próprio `bindnet-remote`, chamado com `projection-window` e o endereço no ambiente. Uma falha da
  placa gráfica leva só a janela, não o controle. Se não abrir em 5 s, abre-se o navegador e o motivo fica no registo.
- **Imagem**: descodificada, convertida e mostrada pela placa gráfica (Media Foundation e Direct3D 11), sem passar pela
  memória do processador. Mostra-se só a mais nova, com prioridade de jogo. Não é o ecrã exclusivo dos jogos: esse pisca ao
  trocar de janela e não deixa pôr avisos por cima.
- **Som**: ligado, direto à saída do Windows; com mais de 60 ms à espera, salta para o presente.
- **No monitor principal** não fica por cima de tudo: os avisos e pedidos deste computador têm de se poder ver.
- **Doca** (`show/notes/`, proposta C): os avisos vivem na base do monitor, com o orbe do Bindnet. Sem nada a dizer ela não
  existe no ecrã. Com um aviso sobe uma linha, ou uma folha se pede atenção (ligação caída, autorização à espera, sem imagem), e a
  imagem **encolhe** para lhe dar lugar; o rato conta na imagem encolhida. Os comandos (Som, Como sair, Encerrar) sobem quando
  o rato fica 1 s ao meio (180 px) da última linha do monitor sem botão premido. Passam por cima da imagem e descem ao sair. «Som» só cala
  esta janela. Cada cena é pura (`scene.rs`, `layout.rs`) e vê-se sem abrir janelas: `BINDNET_DOCK_SHOTS=<pasta> cargo test shots`.
- **Quem e por onde** (`show/notes/company.rs`): a linha de baixo dos comandos junta o que dizem PATH e CROWD, como «USB · 1 ms · 3 pessoas».
  Quando alguém se senta ao outro computador, ou ele recusa um gesto, diz-se durante 4 s. Só se redesenha se a cena à vista mudar.
- **Pega da doca** (`show/image/handle.rs`): um traço verde de 80×4 ao meio da base diz onde os comandos sobem. É pintado na própria
  imagem, antes de ela ir ao monitor, porque uma janela por cima podia tirá-la do modo direto. Não aparece com um aviso à vista.
- **Imagem parada** (`show/notes/veil.rs`): com a ligação caída ou sem imagens novas, um véu preto escurece-a para 60 % até o aviso
  sair. Deixa passar o rato, e em uso normal está escondido.
- **O orbe fica quieto enquanto chega imagem**: a redesenhar-se 30 vezes por segundo atrasava-a. Medido em blocos alternados de 100
  (`show/measure/compare.rs`), metade das imagens até: aviso antigo 11,8 ms, orbe a mexer 18,5 ms. Com ele quieto, 11,9 ms contra
  11,6 ms do aviso antigo na mesma corrida; numa corrida anterior, dois de quatro blocos foram piores (16,5 e 20,5 ms), sem causa
  encontrada. Com a doca escondida a diferença ficou dentro da variação entre blocos.
- **Por fazer**: largar ficheiros na janela. «Ver ecrã» e «Estender» continuam no navegador.

Medido num Windows 11 com placa Intel, 1920×1080 a cerca de 58 imagens/s, do envio pelo agente até ao monitor, três corridas
de 24 medidas (`show/measure/`). O navegador é o Edge em ecrã inteiro:

| | Metade até | 95 % até | A abrir | Processador |
| --- | --- | --- | --- | --- |
| Navegador | 22 a 26 ms | 35 a 36 ms | 1,7 a 1,9 s | cerca de 100 % de um núcleo |
| Janela própria | 17 a 19 ms | 21 a 25 ms | 0,1 a 0,7 s | cerca de 15 % de um núcleo, 111 MB |

Sem esperar pelo monitor (com a imagem a poder cortar-se ao meio) metade chega até 6 ms; não se usa, pela qualidade.

## Teclas do sistema na projeção

Numa projeção, Print Screen, a tecla Windows/Super, Alt+Tab e os outros atalhos vão para a origem, e não para o
computador que mostra.

- **Linux, visor próprio**: pede ao GNOME que não use os atalhos (`inhibit_system_shortcuts`). O GNOME pergunta
  antes; recusando, fica como antes. **Super+Esc** devolve-os.
- **Windows**: com o visor em primeiro plano, um gancho do teclado (`capture/viewer_keys.rs`) apanha a tecla
  Windows, Print Screen, Alt+Tab, Alt+Esc, Ctrl+Esc e Ctrl+W/N/T e manda-os pelo caminho das teclas da janela.
- **Navegador** (quando a janela própria não abre): o primeiro clique põe a janela em ecrã inteiro com o
  teclado preso, e a barra deixa de oferecer «Controlar».
- **Saídas, também com um só ecrã**: manter Esc 3 s, Alt+F4 ou fechar a janela, «Desfazer espelho» e acabar o acordo.
- **O que o sistema não deixa apanhar**: Ctrl+Alt+Del no Windows; no Linux, a troca de consola (Ctrl+Alt+F1…F12).
  No Windows, Win+L e as teclas tratadas pelo firmware do portátil (Fn) podem ficar no computador que mostra.
- A janela «Ver ecrã» e a janela solta ficam como estavam.

## Captura, injeção e ecrã

- **Linux**: portais *InputCapture* e *RemoteDesktop* (GNOME em Wayland testado).
  Imagem e som por GStreamer (no Ubuntu: `gstreamer1.0-tools`,
  `gstreamer1.0-pipewire` e `gstreamer1.0-plugins-ugly`), só para mostrar este
  computador; usa o codificador da placa gráfica se houver. A área de transferência usa `xclip` ou `wl-clipboard`.
- **Placa gráfica Intel (Linux)**: com o pacote `intel-media-va-driver-non-free` o vídeo é codificado na placa. Sem ele é o
  processador que o faz. Medido a 1920×864 e 60 imagens/s, por imagem: 6,3 ms (p95 10) no processador, com 90–97 % de um
  núcleo; 3,1 ms (p95 3,9) na placa, com 15–18 %. A placa só aceita até 1024 imagens entre duas completas.
- **Windows**: `SendInput` e ganchos de baixo nível; cada monitor conta por si. A imagem não
  precisa de nada instalado: `Windows.Graphics.Capture` capta (o ecrã principal ou uma só janela,
  com a seta), a placa gráfica converte para NV12 e o Media Foundation codifica em H.264, na placa
  ou, se ela não souber, no processador (`src/screen/win/`). Pede Windows 10 1903 ou posterior; as
  edições N precisam do «Media Feature Pack»; no Windows 10 o sistema mostra um contorno amarelo no
  que está a ser captado. O som deste computador capta-se pelo WASAPI e comprime-se em Opus no
  próprio agente (`src/sound/win/`). A **câmara, o microfone e o tocar do som de outro nó** ainda
  pedem o GStreamer (MSVC, 64 bits). As teclas presas repetem-se e largam-se ao sair.
- **macOS 13 ou posterior** (Intel e Apple): `CGEvent` para o rato e o teclado, ScreenCaptureKit
  e VideoToolbox para a imagem, e o som do sistema, sem instalar mais nada. Pede «Acessibilidade»
  e, para mostrar o ecrã ou enviar o som, «Gravação do ecrã»; sem elas diz o que falta. É ligado a
  partir do Linux, sem o SDK da Apple (`apple/symbols.txt`). **Nunca correu num Mac real**.
- **Celular por adb** (depuração USB ligada): rato e teclado virtuais (`hid`; o teclado só existe
  enquanto se controla e sai 20 s depois, para não encolher o do ecrã), imagem
  por `screenrecord`, sem som (o Android 11 não o deixa sair por adb) e sem área de
  transferência.
  Com o app instalado, o computador lança antes o gravador dele (`CableRecorder`, por `app_process`), que
  separa as imagens: `BNV1`, e depois tipo (0 imagem, 1 completa, 2 tamanho), 8 bytes de relógio, 4 de
  comprimento e o conteúdo. Se não arrancar, usa o `screenrecord`. O conteúdo protegido fica escondido.
  Quando a imagem passa para o cabo, e ao fechar a janela, o app recebe `VIEW_STOP`: duas gravações
  ao mesmo tempo esgotam o codificador. Se este recusar o tamanho, desce-se até 1280 no lado maior.
- **Texto** com letras que o teclado do outro lado pode não ter é colado; o que
  estava copiado (texto, imagem PNG ou ficheiros) é reposto a seguir.
- O cursor entra longe do canto superior esquerdo, que no GNOME abre a vista geral.
  **Ctrl+Alt+Home** traz sempre o rato de volta.
- Desligar, encerrar ou perder a ligação larga todas as teclas do outro lado.
- **Interagir**, na barra da janela do ecrã, leva o rato e o teclado já para o outro nó, sem atravessar a borda nem
  pedir a permissão de captar o rato: o navegador prende-o na janela. **Esc** (premido, em ecrã inteiro) ou
  **Ctrl+Alt+Home** traz-o de volta. Só aparece a quem pode controlar; se o nó não deixar agora, o botão diz porquê
  (`MAY_CONTROL`, 122, só entre o agente e a janela deste computador).
- A janela do ecrã é uma página em `127.0.0.1`, com endereço de uso único.

## Porquê Rust

Escolhido por medição entre tecnologias, pela latência, pelo peso e por não ter
gestão de memória manual num programa que atende a rede. Para compilar basta o
Docker: `kaxf bin build remote-agent` gera Linux e macOS (amd64 e arm64) e Windows amd64 em
`services/bindnet-desktop/internal/remote/bin/`, fora do git, e `kaxf bin build|install desktop` (com `--build`) já o faz.

## PIN e senha de acesso

O computador controlado dá a cada [utilizador remoto](#utilizadores-remotos) um PIN, uma senha, ou os dois. Quem entra com um deles fica ativo sem ninguém aceitar; sem
eles, o pedido continua a ser aprovado à mão.

| | Abre a quem vem de | Tamanho |
| --- | --- | --- |
| **PIN** | perto: rede local, cabo USB ou Bluetooth | 6 a 12 algarismos |
| **Senha** | qualquer sítio, também gateway e internet direta | 10 a 128 caracteres |

- O pedido é igual nos dois casos. Quem confere vê por onde chegou (`near.go`; no celular
  `Nearby.kt`) e, de longe, nem experimenta o PIN: a resposta não diz se estava certo.
- Um acordo aberto com PIN fica marcado `near`: enquanto valer, não passa pela internet nos dois
  lados. Entrar outra vez com a senha, ou pedir e ser aceite, tira esse limite.

- Exige o emparelhamento aceite: a senha não substitui o emparelhamento.
- No controle abre «o outro controla este» ou os dois sentidos, nunca só o contrário. A validade é a escolhida por quem pede;
  o ecrã e o som só se o acordo de quem entra os incluir.
- Abre também o ecrã externo: projetar neste computador só se o acordo deixar usar este ecrã como monitor; ver nele
  uma extensão deste, só se deixar ver o ecrã. Um Bindnet anterior a isto ignora a prova e pergunta ao dono.
- Guarda-se a chave derivada (PBKDF2-SHA256, 200 000 voltas, sal por emparelhamento),
  nunca a senha. Pela rede vai uma prova ligada ao pedido (`proof`), que não serve
  para outro nem reabre um controle encerrado.
- 5 erros, de PIN ou de senha, bloqueiam os dois 15 minutos e avisam o dono.
- **Perto, ao entrar com o PIN**: rede local, USB ou Bluetooth, **ou o mesmo IP público** (STUN do painel;
  desligado, só conta o resto). Nunca pelo gateway nem por um fio. Quando a ligação mostra a origem, é essa que
  conta. Quando só mostra a ponte dos contentores (o agente entrega em `127.0.0.1:443`, e o Docker esconde a
  origem), a ponte não vale por si: conta o `publicAddress` que o pedido declara. **Risco assumido**: um nó
  emparelhado e comprometido pode mentir nesse campo e experimentar PIN de longe; travam-no os 5 erros em 15
  minutos, com aviso ao dono. A «reposição da sessão» continua a só aceitar a senha nesse caso.
- Um pedido que diz trazer um PIN (`pin`) e não está perto recusa-se sem verificar nada («este PC não o vê como
  perto; use a senha») e **não conta** como tentativa. O bloqueio que o celular aplica ainda não faz isto.
- O dono pode repor as tentativas sem esperar: no painel do computador (`POST
  /api/remote-control/nodes/{id}/password/reset`, só com sessão de administrador, com auditoria) e, para o bloqueio
  que o celular aplica, no app. Nunca há rota entre nós para isto, e é recusado enquanto o nó bloqueado controla
  quem repõe.
- Mudar o PIN ou a senha não encerra um controle já ativo; suspender, apagar ou dar menos acesso encerra-o.
- A tabela entra na cópia de segurança.

### Voltar a entrar com o ecrã apagado

Quando o ecrã de um celular se apaga, a entrada fecha-se: nem imagem nem gestos, também pelo cabo. A janela do ecrã pede **o PIN ou
a senha que o Bindnet deu** a quem controla. Certo, acende o ecrã. Sem nenhum definido, um clique acende-o.

**O bloqueio do próprio aparelho** (PIN, senha ou padrão) desbloqueia-o a pessoa no ecrã dele, com o rato: puxa para cima e carrega nas
teclas que lá aparecem. O Bindnet não pede, não envia nem escreve esse PIN; quem conta os erros é o Android.

- O HELLO do celular leva `gate` (código a provar). `UNLOCK` (123) responde com a prova do código, feita com a chave do acordo.
  `UNLOCKED` (124) é um byte: 0 entrou, 1 errado, 2 tentativas a mais, 3 não acendeu, 4 de longe o PIN não serve.
- Cada código vale uma tentativa e 5 erros param-nas 15 minutos. Nada do que se escreve vai para registos nem disco.
- Bloqueado, o app deixa tocar no ecrã de bloqueio, menos no terço de cima, onde abrem os atalhos rápidos. Uma app aberta por cima dele segue as regras de sempre. O
  teclado do computador só escreve ali pelo cabo; sem ele, usa-se o rato.
- A confirmação para mostrar o ecrã dura enquanto alguém o vê e até 8 horas depois, ou até «Parar» ou ao fim do acordo. Algumas
  versões do Android acabam com ela ao bloquear: nesse caso confirma-se outra vez no celular.
- Só com PIN definido, de longe (gateway ou internet direta) não se volta a entrar: defina também uma senha.
- **Por fazer**: o mesmo em nós Linux, Windows e Mac.

### O PIN e a senha do celular

No app, em **Nós**, por baixo do computador, definem-se o PIN e a senha com que ele entra no celular. Quem os escrever
no pedido (painel ou programa) controla o celular, projeta nele e usa a câmara e o microfone sem ninguém
confirmar lá.

- O celular não recebe ligações: o computador junta a prova ao pedido (`passwordProof` em `GET /control`, `/display` e
  `/devices`) e ele confere-a quando pergunta, no máximo 10 s depois. A prova só existe em memória no
  computador; se ele reiniciar, confirma-se à mão.
- O celular guarda só a chave derivada, cifrada com o resto do estado (`access/EntryPassword.kt`). **Um pedido
  com PIN ou senha nunca abre uma pergunta no celular**: ou entra, ou é recusado com o motivo (`reason`: `none`, `wrong`,
  `far`, `locked`, `partial`), que aparece a quem o escreveu; o acordo que havia volta a valer. 5 pedidos errados deixam-na sem efeito 15 minutos.
- Ecrã e som, e câmara e microfone, são duas opções da senha. Guardá-la liga «Deixar controlar» e, com a primeira,
  «Deixar ver».
- Uma entrada com senha avisa sempre numa notificação. «Encerrar tudo» no celular retira a senha.
- **O que o Android não deixa dispensar:** o toque que autoriza a captura do ecrã, a cada vez; o serviço de
  acessibilidade, ligado uma vez; e a câmara e o microfone só começam com o app à vista. Fora dele, a notificação do
  pedido começa-os com um toque.
- Os outros nós da lista só trocam ficheiros com o celular, por isso não têm senha.

A prova leva a chave do emparelhamento: quem a capture na rede não consegue experimentar PINs nem
senhas em casa. Quem tenha acesso à base de dados consegue, e um PIN curto cai depressa.

## Monitor extra

Em vez de controlar o computador, o outro aparelho passa a ser um monitor a mais
dele. Vale em qualquer sentido do acordo, mesmo sem «ver o ecrã»:

- **no computador principal**: janela da bandeja, **Ecrãs** → **Monitor extra** →
  **Usar**. O clique é a autorização e dura enquanto o aparelho se mantiver ligado;
  só dá acesso ao monitor novo, nunca ao ecrã principal. Um celular ligado por cabo
  (adb) abre o app sozinho; sem isso, abra o app e toque em **Abrir como monitor**;
- **no aparelho que já pode ver o ecrã** (acordo com ecrã): o ícone de monitor no
  celular ou o botão **Monitor extra** na janela do computador.

O monitor começa vazio: arrasta-se uma janela para lá (ou Super+Shift+seta). Enquanto
um nó for monitor, a borda deixa de lhe passar o rato e o teclado.

Para um celular sem acordo de controle ativo, o **Usar** da bandeja cria o acordo com a
validade escolhida e sem «ver o ecrã».

- O computador principal cria um monitor virtual (portal ScreenCast, fonte
  `VIRTUAL`) com as proporções do aparelho, até 1920 de largura. Arruma-se em
  Definições → Ecrãs, como um monitor real; o rato e o teclado são os dele.
- Só imagem: o aparelho não envia toques, rato nem teclado, e não há som.
- O monitor existe enquanto o aparelho o estiver a ver.
- Só quando o computador principal é Linux com um portal que ofereça monitores
  virtuais. Na primeira vez o sistema pede autorização. Um Windows ou um Mac pode ser o monitor de outro,
  mas criar um monitor extra neles **não é prometido** (pede um controlador assinado ou interfaces
  privadas do sistema).
- Uma falha de rede recomeça a imagem e o sistema pode recriar o monitor,
  devolvendo por instantes as janelas ao ecrã principal.

## Repor a sessão

O que um computador abriu (o monitor extra e a janela «Ver ecrã») volta sozinho, só com a sessão ainda ativa, em dois
casos:

1. **Falha até 5 minutos**, seja por onde for que o outro volte: a janela aberta fica à espera e, depois de o programa
   reiniciar, o agente reabre-a (`restore.json` guarda o que estava aberto e quando foi visto).
2. **«Repor a sessão» ligado no acordo desse nó (detalhes do nó) e o outro perto**, passado esse prazo: o agente diz `awaitingPin`, o backend
   pergunta ao outro, sem prova (`POST /api/mesh/pairing/{id}/restore`), e com `ready` ou `nosecret` carimba
   `restoreApproved`. O computador visto é então avisado (o pedido leva `restored`) e fica registo de auditoria.
   De longe (`far`) ou com o PIN bloqueado por tentativas (`locked`) nada volta sozinho.

- **Perto** é a rede local, USB ou Bluetooth, **ou o mesmo IP público** (servidor STUN do painel; desligado, só
  conta o resto). Com CGNAT, hotéis ou cafés o mesmo IP público não prova que estejam no mesmo sítio; a identidade
  continua garantida pelas chaves do emparelhamento.
- Fechar a janela à mão, encerrar ou revogar a sessão apaga o que havia para repor. Celulares abrem-se à mão.

## Acordos nos detalhes do nó

A página de um nó tem quatro separadores (`?tab=`): **Resumo** (pedidos, acordos em vigor, serviços favoritos e
«Repor a sessão»), **Acordo**, **Serviços** e **Ligação** (canais e emparelhamento). O topo mostra os dois lados, o
tempo de resposta e os canais, com as ações. O desenho é a proposta D de `docs/propose/designer/`.

No Acordo há dois lados. «O que eu faço lá» decide-o o outro: mostra o que este nó sabe (controle, ecrã, serviços,
SSH) e deixa pedir; ficheiros e pastas veem-se no painel dele, porque os nós ainda não trocam essa parte. «O que ele
faz aqui» decide-se aqui: as permissões, o que já pode entrar, e o PIN e as senhas. O painel lateral (`?open=`)
guarda só o que tem muitos dados. A página Ecrãs fica com a grelha, os pedidos e o histórico.

Uma alteração que alarga um acordo ativo **não o tira**: o pedido leva `replaces`, o outro guarda-o à parte e
responde `kept`; o que vigora continua até aceitar. Aceitar substitui o acordo; recusar ou cancelar apaga só a
proposta; encerrar o acordo apaga as duas. Reduzir continua a valer logo, sem perguntar. Com um Bindnet antigo de
um dos lados, o pedido substitui o acordo como antes. Celulares não mudam.

## Atualizar sem derrubar

**Hoje.** O instalador anuncia-se (ficheiro `updating`), o agente avisa os outros (`AWAY`, só a quem disse `away`) e
só depois se fecham os programas: do outro lado lê-se que este está a atualizar. A janela já aberta espera até
5 minutos e volta sozinha. A primeira atualização a partir de uma versão antiga ainda não avisa.

**No Windows, o agente fica durante a troca** (`handover.rs`). O instalador fecha o programa de computador, mas não o agente, que
passa a correr sozinho com os últimos acordos. O agente novo, mal recebe os acordos dele do Bindnet já atualizado, pede-lhe o lugar
por um evento do Windows, só dentro da sessão da mesma pessoa, e espera até 2 s que saia. Regras:

- Só fica com uma atualização anunciada há menos de 10 minutos; fora disso, fechar o programa fecha o agente, como sempre.
- Sem ninguém que o renda, sai ao fim de 5 minutos. Entretanto não recebe acordos novos nem revogações: o Bindnet daqui está parado.
- Nada se guarda em disco, nem chaves nem acordos; o agente novo passa por todas as verificações de sempre.
- Não abre o `adb` nem usa a pasta do programa, que está a ser trocada.
- A janela do instalador é de administrador: o rato chega-lhe, mas as teclas só com a autorização de `uac-control.md`. O pedido de
  autorização do Windows tem também as regras desse documento.

Medido antes: 22 s sem controlo. Ensaiado com dois agentes sem acordos: o antigo fica, e sai entre 0,1 e 0,6 s depois de o novo arrancar.
**Por medir numa instalação real**, e só a partir da segunda: a primeira ainda parte de um agente que não sabe ficar.

**Proposta, por fases** (a decidir):

1. **Fechar só no fim.** Descompactar e preparar tudo com o programa a correr e fechá-lo só para a troca. No Linux
   e no macOS basta mudar a ordem (a troca já é por renomeação); no Windows os ficheiros em uso pedem pastas lado a
   lado. A falta passa de minutos a segundos.
2. **Passar o testemunho.** O agente novo arranca com o antigo ainda ligado, abre canais novos, e só então o antigo
   sai; a janela mantém o último quadro. Pede que portas, permissão do sistema e placa de som se possam passar.
3. **Guardião da ligação.** Um processo pequeno e estável fica com os canais, as chaves e a permissão do sistema; o
   agente substitui-se por baixo dele. É a única que não corta nada, e a mais cara.

Em qualquer fase, o que recria o hotspot ou o gateway corta a rede por eles e não se esconde.

## Voltar a perguntar ao retomar

**Em construção e desligado** (`panel_config.session_resume` diferente de `on`): o backend e o agente já o sabem;
o programa de computador, o celular e os painéis ainda não. Liga-se quando todos souberem autorizar.

- Uma sessão fica autorizada quando o acordo fica ativo (aceitar, pedir, PIN ou senha), ao repor, ou com
  «Autorizar» (`POST /api/remote-control/nodes/{id}/session/authorize`; `lock` bloqueia).
- Por nó (`GET`/`PUT …/nodes/{id}/session`): retomar sem perguntar até `0` (nunca), `2` (omissão) ou `15` minutos
  de falha, e voltar a perguntar ao fim de `reaskHours` (`0` = nunca). A regra e os casos para as três linguagens
  estão em `remotecontrol/resume/` (`testdata/vectors.json`).
- As autorizações vivem só em memória: o backend que reinicia volta a perguntar. «Encerrar tudo» tranca todos.
- O agente recebe em cada nó `session` (`authorizedAt`, `0` = trancado; `resumeMinutes`, `reaskHours`, `epoch`) e
  diz `gated` no estado; o PIN ou a senha que receber entra por `POST /api/remote-control/agent/unlock`, como prova
  ligada à chave do acordo, com as tentativas erradas e o bloqueio de sempre (o PIN só perto).
- As pastas partilhadas daqui recusam-se enquanto o nó está trancado.
- No agente (`hub/session/`): um nó trancado fica sem os gestos, o ecrã, a janela solta, o monitor extra, o som e a
  área de transferência daqui; o que este computador faz nele continua. Recebe no `HELLO` a entrada (`gate`) que a
  prova tem de repetir. O agente mede as falhas (a contar a suspensão), e o `boot` do `HELLO` distingue um
  recomeço de quem pede; um nó antigo não o diz e qualquer queda volta a perguntar. Autorizações anteriores ao
  arranque do agente não valem. A prova segue para o programa (`unlock`) e a resposta volta por `unlocked`.

## Três sessões por emparelhamento

O emparelhamento é a relação de confiança (chaves), sem prazo: dura até alguém o revogar. Por cima
dele há três sessões, cada uma com pedido, validade e fim próprios; acabar com
uma não mexe nas outras, e pode pedir-se de novo mais tarde.

| Sessão | O que dá | Onde fica | Rota entre nós |
| --- | --- | --- | --- |
| Serviços | usar os serviços oferecidos | `mesh_pairings` (`offer_expires_at`) | a do emparelhamento |
| Ecrã externo | um nó mostra uma extensão do ecrã do outro, sem o controlar | `mesh_external_display` | `/api/mesh/pairing/{id}/display` |
| Controle remoto | rato, teclado e, se acordado, ver o ecrã | `mesh_remote_control` | `/api/mesh/pairing/{id}/control` |

- Ecrã externo: `mode` `send` = o outro é um monitor meu; `receive` = sou um
  monitor do outro. Segue o mesmo ciclo do controle (`internal/remotecontrol`,
  `Kind`). O painel usa `/api/external-display`; «view» é «Projetar».
- Um nó só com esta sessão é «apenas para projetar»: o agente recebe-o sem
  sentido de controle e nada do que ele mande mexe neste computador.
- A validade dos serviços retira só a oferta: o emparelhamento e as outras
  sessões continuam. Um emparelhamento pode nascer sem serviços.

## Utilizadores remotos

Quem entra neste computador sem ninguém aceitar é um **utilizador remoto** (painel, **Nós → Utilizadores**;
`internal/remotecontrol/users`). Tem nome, PIN e/ou senha, de onde pode entrar (qualquer nó emparelhado, ou só
alguns), um acordo, e pode ser suspenso sem se apagar.

- **Quem entrou sabe-se pelo segredo**: por isso dois utilizadores que entram do mesmo nó não podem ter o mesmo PIN
  nem a mesma senha. Fica registado quando e por que nó entrou pela última vez.
- **Acordo padrão**: um só por computador. Quem o segue muda com ele; quem tem um **específico** guarda só as
  diferenças. Mudar uma linha na página de um utilizador cria-lhe um específico e nunca mexe no padrão.
- **O que o acordo decide hoje**: mexer no rato e no teclado (ligado de origem), ver o ecrã e ouvir o som (ligado) e
  usar este ecrã como monitor (desligado). Sem rato, entra só para ver. Ficheiros, pastas, administrador do Windows
  e SSH **não** estão no acordo de um utilizador: continuam a decidir-se por nó.
- **Tirar acesso vale logo**: suspender, apagar ou dar menos encerra o que esse utilizador abriu. Mudar o nome, o PIN
  ou a senha não encerra nada. Uma sessão aceite à mão não pertence a nenhum utilizador e não é tocada.
- Os erros contam-se **por nó**, não por utilizador: 5 seguidos bloqueiam o nó 15 minutos.
- As senhas que já havia passam sozinhas a utilizadores na primeira leitura, com as mesmas chaves, os mesmos nós e o
  mesmo que davam antes (um acordo específico, se for diferente do padrão). Uma senha criada só para um nó fica com
  o nome dele; quando não se sabe o segredo, só se pode trocar ou retirar.
- Cada ligação a um nó guarda a chave derivada desse nó (`mesh_remote_user_node`), a conta de sempre: quem pede não
  muda. O segredo fica em `mesh_access_password`, em claro na base de dados, para se poderem ligar mais nós depois. A
  API só diz se existe.
- **Rotas**, só com sessão do painel: `GET` e `POST /api/remote-users`, `PUT` e `DELETE /api/remote-users/{id}`,
  `PUT /api/remote-users/standard`. As antigas (`/api/remote-control/passwords` e `/nodes/{id}/password`) continuam
  a responder, por cima dos utilizadores, para as janelas e o app.
- **Onde se gere**: só no painel web. As janelas têm uma entrada que o abre; a do Windows já a tem.
- **Por fazer**: a janela do Linux, a página local e o app ainda mostram a lista antiga.

## Acesso ao emparelhar, e a senha depois

O primeiro emparelhamento **não tem campos de senha**, em nenhum dos lados nem em nenhuma
plataforma. Pedir e aceitar deixam só escolher as sessões a pedir, os meios e a **velocidade do
rato** no outro nó (`PUT /api/remote-control/nodes/{id}/pointer-speed`, que não exige acordo).
O que falhar avisa à parte e não desfaz o emparelhamento.

**O que cada lado pede não se perde nem se repete:**

- O celular diz no próprio pedido de emparelhar o que quer e o que deixa (`wish`: controlar, ser ecrã
  externo, `allow` = o computador também o controla, duração). A janela de aceitar no computador mostra-o já ligado: aceitar ali chega, e o pedido
  não volta a aparecer depois. Desligado ali, aparece ainda como pedido normal.
- O que o computador escolhe ao aceitar fica **planeado** enquanto se compara o código e segue
  para o celular assim que o emparelhamento vale. A pessoa confirma-o lá.
- Se os dois querem sentidos contrários, juntam-se num acordo «nos dois sentidos» (`crossed`):
  cada pessoa só confirma a parte que ainda não aceitou. Recusar a do outro mantém a própria.

Assim que o emparelhamento vale, cada lado oferece criar o seu PIN ou senha (pode dizer «Agora não»); o painel não
pergunta se já há quem entre de qualquer nó. Fica sempre em «Utilizadores remotos» no painel (no app, em Nós e no
ecrã do computador). Pode ser a mesma nos dois lados, ou cada um a sua:

- **Nova**: cria um utilizador que só entra a partir desse nó.
- **Já criada**: deixa um utilizador que já existe entrar também a partir dele. No celular escolhe-se uma das últimas
  dez criadas nele, guardadas no estado cifrado do app.
- O backend recusa ligar uma senha a um nó cujo emparelhamento ainda não vale (`errNotTrusted`).

Depois de emparelhar, o celular repete as escolhas com `paired: true`. O computador já as viu e decidiu ao
aceitar: se as aceitou, ficam ativas; se não, o pedido é ignorado e não aparece nenhum cartão. Só um pedido
feito de propósito (sem `paired`) se mostra. Um pedido com a senha certa entra mesmo que haja outro por
responder, nos dois sentidos. Um app antigo não envia `paired` e continua a mostrar o cartão.

## Entrar noutro nó

«Controlar», «Estender», «Ver ecrã» e «Entrar» abrem sempre a mesma escolha, em todas as
plataformas: **PIN** (não aparece se o nó só estiver ligado pela internet), **Senha** ou **Pedir
e esperar**. O sentido e a duração escolhem-se só ao emparelhar e repetem-se daí em diante; sem
nada combinado, valem enquanto durar o emparelhamento. Quem aceita um pedido aceita-o como
veio, ou só desta vez.

**Uma sessão só entre computadores** (`remotecontrol/together.go`): o que a senha ou o PIN abrem, abre-se
nos dois tipos (controlo e ecrã externo), e encerrar ou cancelar um encerra o outro, de qualquer lado.
A mesma credencial já abria qualquer deles; uma senha sem «ver o ecrã» continua a não mostrar o ecrã do
outro. Recusar um pedido recebido recusa só esse. Com «Pedir e esperar» cada tipo é pedido e aceite à
parte, porque quem aceita só dá o que leu. Com celulares nada muda. Um Bindnet antigo recebe os dois
pedidos como sempre e encerra um de cada vez.

Num acordo ativo que já dá tudo não há nada a escolher: só «Encerrar». «Entrar» aparece se falta
usar o outro nó, ver o ecrã dele, ou se foi aberto com PIN. Usa
`POST /api/remote-control/nodes/{id}/adjust` (e em `/api/external-display/…`) com os termos novos:

- **Mais acesso, ou entrar de novo** é um pedido novo, que o PIN, a senha ou o outro lado abrem. O
  acordo atual acaba quando o pedido segue; recusado, não volta. Se não chegar a seguir, fica.
- **Menos acesso** (já sem botão, mantido na API) vale logo: a chave mantém-se e o prazo nunca se
  alarga. O outro nó recebe `narrow`, repetido até chegar; um Bindnet antigo recusa-o, mas a
  redução vale na mesma deste lado.
- O agente larga a imagem que estiver a correr assim que o acordo deixa de incluir o ecrã.

## Monitor extra no GNOME: captura

- O monitor virtual é criado pelo portal e mantido vivo por uma captura descartada.
- A imagem enviada vem de `org.gnome.Mutter.ScreenCast.RecordMonitor` sobre esse monitor: a captura do próprio monitor virtual não entrega imagem quando só o ponteiro se mexe.
- O pipeline passa por `glupload` (DMABuf). Com buffers em memória o mutter só grava em `g_idle_add`, e durante um arrasto o telefone deixava de receber imagem.

**O monitor extra fica vivo.** É criado um por nó e mantém-se enquanto houver sessão de ecrã
externo, mesmo que o telefone saia do ecrã ou perca a ligação; por isso fica no sítio da grelha
e uma mudança de célula move-o. Enquanto ninguém o vê é um ecrã do sistema como os outros:
janelas e ponteiro podem lá ficar.

**A disposição só se muda enquanto nenhum monitor virtual tiver saído** (`layout/intact.rs`). O
GNOME 50.1 cai, com a sessão toda, num `ApplyMonitorsConfig` feito depois de um monitor virtual
ter saído. Aconteceu três vezes a 2026-12-27, com 30 ms, 1,7 s e menos de 1 s de intervalo:
esperar não chega. Por isso:

- depois de «Encerrar» o ecrã externo, de o tamanho pedido mudar ou de o programa reiniciar, o
  monitor seguinte fica onde o GNOME o puser e a grelha dos monitores daqui também não se
  aplica, até terminar e voltar a iniciar sessão;
- a marca é `$XDG_RUNTIME_DIR/bindnet-virtual-monitor`, com a identidade do GNOME em curso e o
  número do programa que criou o monitor (ou `retirado`). Sem a conseguir ler, não se mexe em nada;
- nunca chamar `ApplyMonitorsConfig` fora de `place::rearrange`, nem retirar um monitor sem
  `layout::spoil`.

**Salto do ponteiro** (`layout/jumps.rs`, `capture/`). Se o monitor extra não está onde a grelha o
quer, o agente põe uma barreira da captura (InputCapture) na borda pedida do monitor físico e
outra na borda oposta do extra, e larga logo o ponteiro do outro lado. Não muda os ecrãs, por
isso vale também depois de um monitor ter saído. Limite: onde o GNOME deixou o monitor
encostado (em regra à direita), o ponteiro continua a passar também por aí.

A queda não se reproduz num GNOME isolado (`--headless`), que não usa a placa gráfica.

**Os testes não abrem janelas**: `Viewer::start` recebe quem abre o navegador.

## Velocidade do ponteiro

`pointerSpeed` (25 a 400 %, 0 = automática) é uma escolha de quem controla, por nó. O agente multiplica o movimento antes de o enviar; automática é 200 % num celular e 100 % num computador. O touchpad do app Android tem a sua própria, guardada por emparelhamento (150 % por defeito). O monitor extra usa o ponteiro do próprio computador e não é afetado.

Nos painéis é uma barra de 25 a 400 %, de 25 em 25, que só grava ao largar; «Automática» repõe o 0. A página não se refaz enquanto se puxa.

## Meios de cada sessão

Cada lado escolhe, por emparelhamento e por sessão (serviços, controle remoto, ecrã externo),
por que meios aceita ligações: `network` (rede local), `usb`, `bluetooth`, `p2p` («Internet
direta») e `gateway` («Internet (Pangolin)»). Podem ser vários ao mesmo tempo e nunca nenhum.
Escolhe-se ao emparelhar e muda-se depois, no painel, na janela do computador e no app.

- **Por defeito**: a internet direta vem aceite nas três sessões, também nos acordos que já
  existiam (migração `20261228000000_mesh_media_p2p`, uma única vez); o gateway aceita-se nos
  serviços, e no controle e no ecrã externo só se alguém o escolher.
- **Vale o que os dois aceitarem.** O controle e o ecrã anunciam-se no `HELLO`
  (`control_media`, `display_media`); os serviços, no `status` (`offerMedia`). Um Bindnet
  antigo não anuncia nada: conta como aceitando os outros meios, **nunca** `p2p`. Como deitava
  fora a lista inteira ao ver um nome que não conhecia, o backend só inclui `p2p` em
  `offerMedia` para o app e para quem envia `X-Bindnet-Media: p2p` no pedido do `status`.
- Cada lado aplica a sua escolha ao que recebe, mesmo que o outro a ignore. Nos serviços é o
  backend que decide (`access/authorize.go`), pelo meio que o nginx declara em
  `X-Bindnet-Entrance` e nunca pelo que o cliente escreve. Um pedido só conta como `p2p` se o
  agente deste computador o confirmar (ver «Serviços entre computadores»); aceitar só `p2p` não
  abre a rede local nem o gateway.
- Guarda-se em `mesh_session_media`. Rotas do painel: `GET` e `PUT
  /api/remote-control/nodes/{id}/media`.
- **Gateway**: `GET /api/mesh/pairing/{id}/agent`, com a assinatura do emparelhamento, muda de
  protocolo (`Upgrade: bindnet-agent`) e o backend liga os dois agentes. A cifra e a
  apresentação são as de sempre, de ponta a ponta: o backend só leva bytes. Abre-se com uma
  sessão ativa que aceite `gateway` ou `p2p` (num celular, também quando os serviços aceitam
  `p2p`); fecha em até 2 s se deixar de ser aceite ou se mudar o que pode levar. Só se tenta
  sem nenhum outro canal; cada tentativa falhada dobra a espera a partir de 5 s, até 1 minuto
  (até 5 minutos quando só há `p2p`), e volta a tentar-se logo que os canais caem. Os agentes
  marcam a rede local de novo, e voltam à internet direta, no segundo seguinte a uma mudança
  de rede ou à perda de um canal. Um acordo aberto com o PIN nunca passa por aqui (o registo
  do backend di-lo). Onde o backend não chega ao agente (Docker Desktop no Windows) não há
  este meio.
- **Atrás de um NAT**: quando o outro computador não é alcançável (ligado, por exemplo, por USB
  a um celular que está no hotspot deste) e já abriu ligações em espera até cá, o backend faz a
  mesma ponte por uma delas, sem precisar de gateway. Para os agentes o meio continua a ser
  `gateway`: a sessão só leva ecrã, rato e teclado se o acordo aceitar `gateway`.

## Internet direta (`p2p`)

Liga os dois nós sem intermediário, por QUIC (biblioteca `noq`), ALPN `bindnet-direct/1`; liga
quem emitiu o emparelhamento. Quando falha, fica o Pangolin, se o gateway for aceite.

1. **Apresentação.** Pelo canal do gateway, já cifrado entre os agentes, trocam `ROUTES`
   (endereços e a impressão do certificado efémero). O Pangolin não os lê. Com só `p2p` aceite,
   por esse canal só passam `HELLO`, `PING`, `PONG` e `ROUTES`: nenhum dado da sessão, imposto
   dos dois lados pelo agente e pelo app.
2. **Canal.** Antes do QUIC deita-se fora tudo o que não venha de um endereço dado pelo par
   autenticado; o certificado confere-se pelo sha256 recebido; por dentro corre o aperto de mão
   de sempre (meio `4`). Revogar fecha o canal.
3. **STUN.** Cada lado descobre o seu IP e porta públicos em `stun.cloudflare.com:3478`, que se
   muda em Configurações (`panel_config.remote_control_stun`; vazio desliga; `PUT
   /api/remote-control/stun`). Chega ao agente no campo `stun` de `GET /remote-control/agent` e
   ao app no `GET /api/mesh/pairing/{id}/control`.
   O painel e o programa mostram o endereço P2P do computador (`GET /api/remote-control/stun/address`, com
   sessão): o servidor pergunta-o por um socket que fica aberto até 90 s depois da última pergunta. É também por ele
   que se emparelha sem gateway ([pairing.md](pairing.md), «Emparelhar pelo Endereço P2P»).
4. **Estado.** O agente pode contar por nó `p2p: {state: connecting|connected|failed, reason}`,
   com `reason` `no_udp`, `nat`, `refused`, `no_stun`, `old_peer` ou `timeout`; o canal de pé
   aparece como `links[].kind = "p2p"`. Sem endereços nem dados pessoais.

5. **Caminho mais rápido.** Tentam-se ao mesmo tempo os endereços IPv6 e IPv4, e fica o de menor atraso
   medido, não o primeiro que abriu. Se outro for melhor várias medidas seguidas, ou se este se calar,
   muda-se sem cortar a ligação. Dois nós no mesmo país não dão a volta por fora: os dados vão de um ao outro.
   O STUN só se usa ao preparar o encontro (cerca de 47 ms, até mais 150 ms) e nunca leva dados. Atrás do mesmo
   NAT da operadora (CGNAT) que não devolva pacotes a si próprio, só o IPv6 atravessa; senão, gateway.
6. **Filas.** O compasso de envio mede a fila que ele próprio faz no router e recua antes de os gestos
   esperarem. Um gesto perdido repete-se ao fim de uma ida e volta e meia, entre 2 e 10 ms.
7. **Mudar de qualidade** não para a imagem: a captura antiga continua até a nova ter a primeira imagem.
   Antes parava cerca de 1,5 s, o que explica (por análise do código, ainda sem medida) a imagem mais velha
   numa rede de 6 Mbit/s.

Não há portas abertas no router (UPnP desligado). O par emparelhado passa a ver o IP público
deste computador. **Por confirmar em aparelho real e em redes com NAT.**

### Limites de atraso

Ida e volta de uma moldura de controle, p95, em repouso e com carga: USB 0,5 ms; hotspot 1 ms; rede local e
Bluetooth 15 ms; internet direta 25 ms. Ao programa cabem 100 µs, dos dois lados. Entre países a distância
sozinha pode passar os 25 ms (medido daqui à saída do país: cerca de 47 ms), e isso o programa não encurta.

## Serviços entre computadores

Os serviços web, os ficheiros e as pastas de outro computador vão por: rede local, internet
direta e gateway. O caminho que não responde dá a vez ao seguinte sem ninguém fazer nada.

- **Caminho de um pedido.** O nginx entrega-o ao backend, que abre TLS até ao nginx do outro nó pelo primeiro
  meio que responder (ver [Transporte entre computadores](pairing.md#transporte-entre-computadores)). Pela
  internet direta quem leva é o agente, e só bytes cifrados: não vê o conteúdo nem dá acesso novo. Do outro
  lado só se chega a `127.0.0.1:443`, com o nome do canal dos emparelhados.
- **Entrada local do agente.** É a porta 8533 pela ponte do Docker (`10.91.0.1`), sem pastas
  montadas nem portas novas. Cada ligação começa por `BNGW` e `2` (abrir), `3` (perguntar se esse nó
  nos está a usar) ou `4` (perguntar por que meio chegam as ligações dele) e
  prova, nos dois sentidos, a posse de uma chave derivada do emparelhamento
  (`HMAC-SHA256` de `bindnet-tunnel-v1:entrance`) sobre números novos: outro programa ou outra
  pessoa da máquina não a usa, nem repete uma ligação que tenha visto.
- **Acesso.** Um pedido que chega por `127.0.0.1` ao canal só conta como `p2p` se o agente
  responder, com a mesma prova, que esse nó tem agora ligações abertas por lá. Nada do que vem no
  pedido conta. Guarda-se só o «sim», e por 1 s. O meio decide-se ao abrir a ligação: se ela mudar de canal a
  meio, continua com o meio que tinha. Só se pergunta ao agente por quem trouxe um token válido. Um pedido
  sem endereço que se perceba, ou por uma entrada desconhecida, conta como gateway, o meio mais aberto; um
  endereço público conta como rede local, porque os endereços IPv6 de uma rede local também o são.
- **Endereços das pontes.** O nginx vê com o endereço de uma ponte do Docker o que o agente lhe entrega, mas
  também outras ligações, como as IPv6. O agente conta ao painel esses endereços (`bridges`), e um pedido
  visto assim só é `p2p` se o agente o confirmar.
- **Malha desligada.** Desligar a malha não fecha o canal `p2p` entre os agentes: os pedidos por ele é que são
  recusados no destino.
- **Apresentação.** Se ainda não há canal, abre-se com o primeiro uso por `GET
  /api/mesh/pairing/{id}/services` (`Upgrade: bindnet-agent`), pelo gateway; é preciso que pelo
  menos um dos lados o tenha. Um nó antigo responde 404 e fica-se pelos caminhos de antes.
- **Quedas.** Um canal mudo perde-se ao fim de cerca de 8 a 10 s. O que se pode repetir (`GET`,
  `PUT`…) segue pelo caminho seguinte; `POST`, `PATCH` e `LOCK` que já possam ter chegado dão um
  502 e não se repetem. Num envio de ficheiro, o mesmo: só segue por outro caminho se não saiu inteiro.
- **Rede local.** Os endereços do outro nó tentam-se ao mesmo tempo, 1,3 s no total, e o pedido vai só ao
  primeiro que abrir. O que não abre fica 30 s para o fim da lista; sem mais nada, volta a tentar-se.
- **Memória.** As ligações de todos os nós juntos guardam no agente até 4 MiB em cada sentido, e cada uma até
  2 MiB (nunca menos de 16 KiB); com mais de 8 MiB por ler acaba a que mais guarda. 4 MiB em viagem dão
  200 Mbit/s com 160 ms de ida e volta.
- **Prioridade.** O rato e o teclado passam à frente de tudo. Os serviços vão atrás do rato, da imagem e do som, também quando só há som.
- **Sem agente** (ninguém com sessão iniciada), ou onde o backend não lhe chega (Docker Desktop),
  valem a rede local e o gateway. Um computador com serviços e `p2p` aceite passa a
  ter o agente a correr mesmo sem acordo de controle.
- **No backend** o ponto de entrada é `pairing.Service.DialAny` (rede local, internet direta,
  gateway); quem recebe sabe o meio por `RequestMedium`. Código em `internal/agentlink` (a
  conversa com o agente) e `internal/meshdirect`; no agente, `src/tunnel/entrance`.

## Canais e velocidade

O agente conta o que passa em cada canal (`link/meter/`) e dá, por canal, o tempo de ida e
volta, o que recebe e envia agora e o máximo já visto (`receivedKbps`, `sentKbps`, `bestKbps`),
também para os canais dos serviços (`services`). Vê-se nos detalhes do nó em Bindnets e na
página Ecrãs. Contar é somar dois números por moldura: não há sondagens a ocupar o canal.

Cada canal diz também o tipo de conteúdo que passou nos últimos 2 s (`carries`, ausente num agente antigo): controle,
imagem, som, área de transferência, ficheiros e serviços. Olha-se só para o tipo da moldura, nunca para o conteúdo. No
celular vê-se em Nós → computador → Canais, em «Abertos agora».

## Um nó como placa de som

Ao projetar para um nó com o som ligado, ele aparece neste computador (Linux com PipeWire) como
mais uma saída, «<nome> (Bindnet)». Escolhe-se nas definições de som, para tudo ou para uma só
aplicação, e desaparece ao fechar a projeção. **Nunca toma o lugar da saída por defeito.**

- Som em Opus, blocos de 5 ms e 128 kbit/s, à parte do vídeo (`sound/card.rs`).
- Na fila de saída o som passa à frente da imagem e atrás do controle; guarda no máximo 100 ms
  e deita fora o mais antigo.
- Só no Linux; no Windows e no macOS envia-se uma cópia do som (abaixo).

## Placas do celular: a câmara e o micro no computador

A câmara e o microfone de um celular emparelhado aparecem no computador como dispositivos
normais, «<nome do celular> (Bindnet)», em qualquer programa. É a placa de som ao contrário.

**Autorização.** Cada um tem a sua (`mesh_phone_devices`), desligada por omissão e nos
emparelhamentos que já existiam. Controle, ecrã e som não a incluem. O computador só **pede**;
quem autoriza é o celular, por quanto tempo quiser: só agora (`-1`), 1 hora (`60`) ou sempre
(`0`). Um pedido sem resposta vale 5 minutos. Mesmo com «sempre», a captura só começa com um
toque no celular. A exceção é um pedido feito com a senha do celular e com o app à vista (ver «O PIN e a senha do celular»). «Só agora» acaba com o uso (ou 1 minuto depois de
a ligação cair, ou ao fim de 5 minutos sem começar). «Encerrar tudo», dos dois lados, também as retira.

**Ligação.** Cada autorização tem uma sessão só dela na porta 8533, com o aperto de mão de
sempre, e `S` = chave do emparelhamento:

- id: os primeiros 16 bytes de `HMAC-SHA256(S, "bindnet-card-v1:id:" ‖ grantId)`;
- chave: `HMAC-SHA256(S, "bindnet-card-v1:key:" ‖ grantId)`.

Retirar a autorização mata a chave e fecha a ligação. O prazo segue em `expiresAt` e é cumprido
dos dois lados sem perguntar a ninguém: pelo agente e pelo celular, a cada segundo. Nada disto passa pelas filas do controle,
da imagem ou do som, e nas do Wi-Fi vai abaixo deles. Só se aceitam **rede e USB**, e só
se o ecrã externo também os aceitar: a imagem de uma pessoa não sai pela internet, nem pela direta (`p2p`).

| Tipo | Sentido | Dados |
| --- | --- | --- |
| 90 DEVICE_INFO | celular → PC | JSON `width`, `height`, `fps`, `facing`, `torch`, `options`; começa o uso e repete-se quando muda. O micro envia `{}` |
| 91 DEVICE_SET | PC → celular | JSON `turn` e `quality` (`720p`, `1080p`, `4k`). A lente e a luz só se mudam no celular |
| 92 DEVICE_STOP | ambos | acabou; do PC pode levar o motivo em texto |
| 93 CAMERA | celular → PC | marcas (u8: bit 0 imagem-chave, bits 1 e 2 quartos de volta à direita até ficar de pé), número (u32), instante µs (u64), H.264 Annex B de uma imagem |
| 94 MICROPHONE | celular → PC | número (u32), instante µs (u64), um pacote Opus (48 kHz, mono) |
| 95 DEVICE_ACK | PC → celular | número (u32) da última entregue ao descodificador, 1 se é precisa uma imagem-chave (u8) |

90 a 99 ficam reservadas para isto. O celular só tem em trânsito o que ainda não foi confirmado
há 150 ms (imagem) ou 100 ms (som): depois disso **larga** em vez de acumular, baixa o débito e
recomeça por uma imagem-chave.

**No computador (Linux).** O dispositivo só existe enquanto chega imagem ou som: sai ao parar,
3 s depois de a ligação se calar, ao retirar a autorização e se o agente morrer. Tem a
prioridade mais baixa, por isso não toma o lugar do que está em uso; se não houver mais nenhum,
o sistema usa-o por ser o único.

- **Micro**: fonte do PipeWire (`bindnet.microphone.<emparelhamento>`), por `pw-play`. Nunca
  espera mais de 10 ms de som por usar.
- **Câmara**: se existir um dispositivo v4l2loopback com «Bindnet» no nome, usa-o e serve todos
  os programas; senão é uma fonte de vídeo do PipeWire (`bindnet.camera.<emparelhamento>`), que
  só vêem os programas que o usam. O agente **não** carrega nem instala o módulo. Para o ter:
  `modprobe v4l2loopback devices=1 card_label="Bindnet" exclusive_caps=1` (pede administrador).
- O tamanho é o do começo do uso: mudar a qualidade a meio muda o que chega, não o dispositivo.
  Com o celular de pé, a imagem fica ao centro, com barras.
- `cardSupport` no estado do agente diz o que falta, em texto pronto a mostrar.

**Rotas do painel** (com sessão):

| Rota | Corpo e resposta |
| --- | --- |
| `GET /api/phone-devices` | `{phones:[{id,name,camera,microphone}],agent,support}` |
| `POST /api/phone-devices/nodes/{id}/{device}/request` | `{"minutes":-1\|0\|60…}`: pede; decide-se no celular |
| `POST /api/phone-devices/nodes/{id}/{device}/stop` | para o uso ou desiste do pedido; o prazo continua |
| `POST /api/phone-devices/nodes/{id}/{device}/end` | retira a autorização |
| `PUT /api/phone-devices/nodes/{id}/camera` | `{"quality":"720p"\|"1080p"\|"4k"}`; devolve o pedido em vigor |

`device` é `camera` ou `microphone`. Cada um traz `state` (`none`, `active`, `denied`, `ended`),
`minutes`, `grantedAt`, `expiresAt`, `startedAt`, `asked`, `askedMinutes`, `wish` e `live` (nulo
sem o programa aberto): `{state:"on"|"off", method:"v4l2"|"pipewire", problem, width, height, fps,
facing, torch, options, links}`. `support` é `{camera:{method,problem},microphone:{method,problem}}`;
`method` vazio quer dizer que não dá, e com `method` o `problem` é só um aviso.

**Rotas do celular** (assinadas): `GET /api/mesh/pairing/{id}/devices` e `POST` no mesmo caminho
com `{action:"allow"|"deny"|"end", device, grantId, minutes}`.

O agente recebe as ligações dentro de cada entrada de `tunnels` (`cards`), para o programa de
computador as passar sem precisar de mudar.

**Medidas** (2026-12-27, PipeWire isolado e sem prioridade de tempo real, com sinal de teste).
Com o agente final: a câmara entrega todas as imagens pedidas; o micro tem 4 a 9 falhas curtas em
15 s (até 10 ms cada, 0,2 a 0,5 % do som; num ensaio chegaram a 46), e a mesma fonte sem o agente
tem 3 a 4. Com um protótipo dos mesmos elementos, da imagem codificada até o programa a ler: 720p
mediana 9,4 ms (p95 13,7), 1080p 19 a 23,5 ms (p95 23 a 25); primeira imagem 66 a 103 ms. O
descodificador trabalha por fatias: por imagens, como vem de origem, eram 375 ms. Por medir: o
atraso com o agente final, a captura e a codificação no celular, o caminho todo pelo Wi-Fi e o
v4l2loopback.

## Projetar o som: a placa «Bindnet»

No computador (Linux com PipeWire) há sempre uma saída de som chamada **«Bindnet»**. O menu **Som** (painel,
bandeja e janelas) escolhe para que nós projeta e em que saídas daqui toca também. Sem nada escolhido, toca em
todos os nós ligados; sem nenhum que possa tocar, sai neste computador (`sound/aside.rs`), para não se perder.

- **Ligar:** «Projetar o som» no Bindnet, ou escolher «Bindnet» nas definições de som do sistema: é o mesmo, e o
  estado do agente diz qual está em uso (`soundOn`). Desligar volta à saída usada antes. Mudar só os destinos
  nunca muda a saída em uso.
- **Quando existe:** enquanto o programa estiver aberto e houver um nó com sessão de ecrã externo, mesmo sem
  ligação, ou uma saída daqui escolhida. Um nó entra na placa quando se liga, sem a interromper.
- **Cada nó é também uma placa**, «<nome> (Bindnet)», para tocar só nele. Todas têm a prioridade mínima: nunca
  tomam o lugar da saída em uso, e sem ninguém a usá-las não enviam nada. Saem sozinhas se o programa morrer.
- **Escolha:** `{enabled, outputs, nodes}` em `panel_config` (`remote_control_sound`), por
  `PUT /api/remote-control/sound`; `switch: true` diz que a pessoa ligou ou desligou, e o backend muda `turn`. Os
  nomes das saídas são conferidos no backend e outra vez no agente, porque entram na configuração do servidor de som.
- **Quem distribui** é o PipeWire (`combine-stream`). O som não passa pelo agente a caminho das saídas locais.
- **Um nó** toca com a sessão de ecrã externo (este computador como quem projeta) e por meios que essa sessão
  aceite. Recebe só som, em molduras `SPEAKER` (47, iguais a `AUDIO`). Quem sabe tocar anuncia `speaker` no
  `HELLO`. Se também for monitor extra, o som não vai repetido.
- **No computador que recebe** toca-o o GStreamer, com 30 ms de reserva. **No celular** toca com o ecrã do
  computador aberto ou, com «Tocar aqui o som do computador» ligado em Ecrã externo, também com o app fechado
  (`SpeakerService`). Só mantém o aparelho acordado enquanto há som, e parado não ocupa o melhor canal.
  Se o computador for também a coluna Bluetooth do celular, o som voltava para ele e dava voltas sem se ouvir:
  `SoundRoute` reconhece-o pelo endereço ou pelo nome da saudação e toca nos auscultadores ou no altifalante
  (também no som do ecrã). Só nesse caso impõe a saída; nos outros decide o Android.
- **Atraso primeiro:** cada saída toca logo que o som chega. Não se atrasam as mais rápidas para acertar com as
  mais lentas, por isso em salas diferentes pode notar-se uma diferença. O som que não couber na fila perde-se.
- Uma saída desligada (auscultadores, HDMI) continua escolhida para quando voltar.
- **Windows e macOS não têm a placa** (pediria um controlador instalado no sistema). Ligar «Projetar o som»
  envia uma cópia de tudo o que toca aos nós escolhidos (sem nada escolhido, a todos os que o possam tocar): não
  se escolhe a aplicação nem saídas deste computador, e continua a ouvir-se nele. Painel e janelas escondem essas
  escolhas. Nada disto foi experimentado num Windows ou num Mac real.
- Ensaio isolado, sem hardware: `shares_with_every_target` em `sound/card.rs`.

## Várias pessoas ao mesmo tempo

Vários nós veem e controlam o mesmo computador ao mesmo tempo que a pessoa sentada nele. **Cada um precisa do
seu próprio acordo**: outro já estar ligado não abre nada a ninguém. **Com uma só pessoa a controlar, tudo passa
como antes**, sem árbitro nem cursores desenhados.

- **Um ponteiro e um teclado só.** O GNOME (mutter 50) tem um único assento: o ponteiro vive em
  `meta-seat-impl.c`, e tanto o portal como o `libei` injetam nesse («mutter default seat»). No Windows o
  `SendInput` também escreve num fluxo único. Por isso os cursores são desenhados por quem vê, por cima da imagem.
- **Cada um tem o seu cursor**, com o nome e uma cor que sai do identificador do nó (`hub/crowd/colors.rs`): é
  sempre a mesma, exceto se dois presentes calharem na mesma, e aí o segundo usa a livre seguinte. O próprio
  cursor responde logo; os dos outros chegam em CURSORS, no máximo a cada 8 ms.
- **Mover só mexe o cursor desenhado.** Clicar ou rodar leva o ponteiro verdadeiro até lá e faz a ação
  (`hub/crowd/arbiter.rs`, `turn.rs`, `waiting.rs`). Consequência: com mais gente, passar o rato por cima de um
  botão não o realça nem abre dicas.
- **Vez.** Quem prime um botão ou uma tecla fica com o ponteiro até largar, mais 0,4 s depois de um clique e
  0,3 s depois de uma tecla; só mover o próprio cursor não prende nada. Uma ação de outro espera até 1 s pela vez e depois desiste, com aviso. Quem escreve
  sem parar cede entre teclas a quem espera há 0,5 s. Uma coisa premida sem mais gestos há 10 s, ou há mais de
  60 s, larga-se se outro quiser a vez. Perder a ligação larga tudo já.
- **Foco do teclado.** A janela da frente é uma só. O teclado é de quem clicou ou escreveu por último; outro só
  escreve depois de clicar, ou se o dono estiver parado há 10 s. As teclas recusadas dizem com quem está.
- **A pessoa sentada tem prioridade**: ao mexer no rato ou no teclado, o que os outros tinham premido larga-se e
  ninguém age durante 0,8 s. No GNOME sabe-se pelo tempo sem atividade (`org.gnome.Mutter.IdleMonitor`, a cada
  0,1 s), descontando o que o próprio agente injetou; só se pergunta com duas ou mais pessoas a controlar. No
  Linux, o sistema repete sozinho uma tecla injetada e conta a repetição como atividade: enquanto um nó tiver uma
  tecla dessas premida, a pessoa sentada não é detetada (senão mandava-se o ponteiro a casa a meio da escrita). No
  Windows usa-se `GetLastInputInfo` e no macOS o relógio de eventos do Quartz (nenhum experimentado). Noutros ambientes não
  se deteta.
- **Uma captura e uma codificação** (`screen/cast`) para todos os que pedem a mesma largura, fps e débito. Quem
  chega precisa de uma imagem completa: abre-se uma segunda captura ao lado e troca-se quando ela a dá, sem parar
  a dos outros. Quem tem rede mais fraca, ou pede outra qualidade (o celular pede 30 imagens/s), tem a sua. O som
  continua a ser codificado por pessoa, e o monitor extra é só de quem o usa.
  O compasso da imagem (`screen/pace.rs`) é de cada um; a captura partilhada segue quem tiver espaço primeiro, e quem
  fica para trás desce de qualidade e passa a ter a sua.
- **Limite de pessoas** (`remote_control_max_guests` em `panel_config`, 4 por omissão, 0 = sem limite, máximo
  32): `PUT /api/remote-control/guests {max}`. Baixá-lo não põe ninguém fora.
- **Só ver** (`view_only` no acordo): `PUT /api/remote-control/nodes/{id}/view-only {viewOnly}`. Vale logo, larga
  o que a pessoa tinha premido e também lhe tira a área de transferência; as outras não dão por nada. É deste
  computador e não vai ao outro nó. Aceitar um pedido novo à mão repõe o controle; entrar por senha não.
- **Quem está cá** vê-se em **Ecrãs → Controlam este computador** (painel e as três janelas): cor, o que cada um
  faz, «Pode controlar», encerrar e o limite. O agente diz `viewing`, `acting` e `color` por nó.
- **No celular** os gestos são os mesmos. Com companhia, o touchpad sobre a imagem mexe o cursor do celular em vez
  do ponteiro do computador. Sem a imagem aberta não há onde o desenhar: o touchpad mexe o ponteiro verdadeiro
  quando está livre, tal como quem passa a borda do ecrã.
- **Um nó antigo** controla como antes: não vê os cursores dos outros, mas os outros veem o dele, e o ponteiro
  verdadeiro segue-o quando está livre.
- **Celular controlado por adb**: só o controla o computador que tem o cabo, com um rato virtual. Um segundo rato
  `hid` move o mesmo ponteiro do Android, por isso não há várias pessoas.
- **No ecrã controlado** só se vê o ponteiro verdadeiro.
- **Num Windows visto de fora** a imagem só leva o ponteiro quando não é quem vê a mexê-lo (`src/screen/win/whose.rs`): outro computador, a
  pessoa sentada ou outro programa. Com o rato de quem vê sobre a imagem, desenha-o ele, e a imagem vai sem ele.
- **Nada fica preso**: tudo o que está premido no sistema pertence sempre a alguém presente, e «largar» nunca se perde
  (`hub/crowd/tests/stress.rs` confirma-o com milhares de gestos ao acaso, saídas e pausas).
- **Se a captura partilhada falhar**, todos os que a viam recebem o motivo; quem vê outra qualidade não dá por isso.
- Medições: `gesture_delay` (`hub/tests/delay.rs`), `picture_delay` (`screen/cast/tests/delay.rs`) e, com um GNOME
  isolado, `crowd_bench` (`hub/crowd/bench`). Em 2026-12-27, com um só controlador, da moldura à fila do sistema:
  mediana de 1,8–2,5 µs antes e 2,2–2,6 µs depois. A plateia acrescenta 1–2 µs a cada imagem. O atraso até ao ecrã
  e o CPU com várias pessoas continuam por medir.

## Fim da projeção no celular

O celular sai do ecrã de projeção quando ela acaba no computador: o agente envia `VIEW_STOP` ao fechar o monitor
extra, e o app confirma também pelo acordo, se a mensagem se perder (`core/control/Projection.kt`).

## Histórico de transferências

Cada computador guarda o que enviou e recebeu, no rasto auditável (`mesh_trace`, canal `files`, o mesmo prazo do
rasto). Regista o programa do computador quando um envio ou descarga da fila acaba (bem, falhado ou cancelado) e
quando o que se largou na borda chega ou falha: sentido, primeiro nome, quantos, bytes, o outro computador e o
resultado. **Nunca o conteúdo.** A rota (`POST /api/trace/transfers`) exige a sessão do painel e fixa no servidor o
canal, a origem, o utilizador e o endereço. Lê-se no painel web, em «Histórico» (`GET /api/trace?channel=files`); as
janelas mostram só os recentes, com a seta do sentido.

Por fazer: a área de transferência de ficheiros entre computadores e o que só passa pelo celular sem a fila deste
computador não ficam registados; um registo que falhe (Bindnet parado, sem sessão) não se repete.

## Histórico de sessões

Cada nó guarda o seu registo de quem controlou ou viu o ecrã de quem, dos dois lados. Nada passa entre nós.

- **O que fica**: nó, tipo (controle ou ecrã externo), sentido, início, fim, usos (controle, imagem, som, ficheiros) e os canais pela
  ordem em que mudaram (até 40). **Nunca** texto, teclas, nomes de janelas ou de ficheiros, nem imagens.
- **Caminho**: o agente junta `sessions` ao estado que já contava uma vez por segundo (`src/hub/usage.rs`); o programa envia-o por
  `PUT /agent/status`, e o backend (`internal/remotecontrol/history`) observa em memória e escreve à parte, de 5 em 5 s. No caminho da
  imagem e do controle só se marca uma variável por gesto.
- **O que é uma sessão**: uso efetivo; um acordo ativo e parado não conta. Uma falta até **5 min** (Wi-Fi, pausa) continua a mesma
  linha e mudar de canal fica nela. Um agente calado mais de 15 s, ou um backend que caiu, deixa a sessão terminada na última hora
  conhecida, com `approximate` (gravada de 15 em 15 s).
- **Retenção**: 90 dias e 2000 linhas (`mesh_session_history`). «Limpar» apaga só as terminadas e deixa um evento na auditoria
  (`remote_history_cleared`). A tabela não tem ligação ao emparelhamento, para sobreviver ao fim dele, e não entra nas cópias.
- **Rotas**, só com sessão do painel: `GET` e `DELETE /api/remote-control/history`.
- **Celular**: guarda à parte o que ele próprio fez (`filesDir/sessions.json`, 90 dias e 200 linhas), com as mesmas regras.

## Encerrar tudo

`POST /api/remote-control/end-all` (botão no painel, nas três janelas e, para o que é seu, no app):

1. suspende todos os utilizadores remotos, para nenhum pedido novo ser aceite sozinho. Continuam na lista, com o PIN, a senha e o
   acordo, e voltam a entrar quando os ligar;
2. encerra todos os acordos e pedidos de controle e de ecrã externo, nos dois sentidos, pelo mesmo `End` de cada sessão: valem logo
   neste nó, e o aviso ao outro repete-se até ser entregue. Um «aceito» que chegue depois é recusado;
3. fecha as sessões no histórico e escreve `remote_control_end_all` na auditoria.

O fim chega ao agente pela configuração de sempre: o monitor extra sai uma só vez, por `keep_monitors`, sem mexer na disposição dos
ecrãs (`rearrange`). O programa não corta nada antes de o Bindnet confirmar, porque uma falha tirava e recriava o monitor; se ele não
responder, a janela diz que pode ter ficado alguma sessão por encerrar. No celular, os canais fecham já, a senha guardada é esquecida e o fim por entregar fica em disco: até o
computador o confirmar, nenhum acordo antigo volta a valer nesse celular e um pedido novo entrega primeiro o fim. Emparelhamento,
serviços, VPN e ficheiros não mudam.

## GNOME: autorização única na instalação

No GNOME, os portais voltam a perguntar (o *InputCapture* não guarda a autorização). Por decisão do dono do projeto, quem autorizar
na instalação deixa o agente falar direto com o compositor (`org.gnome.Mutter.InputCapture`, `RemoteDesktop` e `ScreenCast`); daí
em diante só há o aceitar ou recusar entre Bindnets. São API privadas do Mutter, sem garantia entre versões.

- **Autorização:** o instalador de Linux (`kxf-setup` do programa de computador, ou a instalação do `bindnet-native`) mostra o que se
  autoriza, numa janela ou no terminal, e só com um sim escreve `gnome-direct-access` na pasta do programa
  (`~/.config/bindnet-desktop`). Sem forma de perguntar, não há autorização.
- **Via usada:** direta só com o ficheiro **e** no GNOME; caso contrário, ou se a via direta falhar, os portais, como antes. Com o
  ecrã bloqueado o GNOME não abre sessões: espera-se, sem passar aos portais.
- **Sessão que o sistema fecha** (sinal `Closed`): o agente larga logo o ecrã partilhado e o monitor extra, para nada captar um nó
  do PipeWire que já não existe. Depois do ecrã bloqueado reabre sozinho. Depois de «Parar» no GNOME só volta com um pedido novo
  (desligar e voltar a ligar o acesso; no monitor extra, encerrar o ecrã externo).
- **Só o nó pedido:** sem a ligação própria do portal, cada `pipewiresrc` leva `node.dont-fallback` e `node.dont-reconnect`; sem
  isso o gestor de sessões ligava a captura à fonte por omissão, que pode ser a câmara.
- **Recuperar o rato e o teclado:** Super+Shift+Escape (GNOME) ou Ctrl+Alt+Home (Bindnet).
- **Revogar:** apagar o ficheiro (a desinstalação também o apaga). O agente fecha em poucos segundos o controle, a captura e o
  monitor extra, e não faz aparecer a pergunta do portal sem haver quem a peça.
- **Diferença para o portal:** é partilhado o monitor principal, sem escolha. Se esse monitor sair (desligado ou
  tampa fechada), o GNOME fecha a sessão e ela é tratada como parada.
- Os eventos captados continuam a chegar pelo EIS; os gestos injetados vão do agente ao Mutter sem passar pelo portal.

## Transporte pela borda: ida e volta sem largar

O que se leva (ficheiros ou o esqueleto de uma janela) tem quatro estados: apanhado (5 s para atravessar),
do outro lado, de volta em casa e largado. Voltar pela mesma borda com o botão premido tira a referência do
outro lado e passa-a a seguir o ponteiro onde a coisa está; atravessar outra vez repõe-na. Só ao largar se
decide: em casa nada se envia; uma janela vai para onde está o ponteiro; ficheiros largados numa aplicação
arrastam-se para ela, numa pasta copiam-se (nunca se movem nem substituem) e na pasta de origem não acontece
nada. Escape e queda de ligação acabam o transporte; no GNOME, o Escape com o rato em casa não chega à
referência. No regresso, a porta é âmbar, com anéis tracejados e a seta para dentro (`hub/edgedrop/offer/`).

**Por um vizinho até outro computador.** Com o botão premido, o rato pode atravessar um computador e seguir para o próximo da
grelha: a referência sai do primeiro e aparece no segundo, com número novo, se este aceitar ficheiros; senão desiste-se. Só para
ficheiros levados pelo rato deste computador, e nada se envia antes de largar.

**No monitor que mostra um nó** («Projetar neste monitor», ou outra janela de visor): o que se traz por uma porta e se larga na
janela é para esse nó e vai direto para as Transferências dele, com as regras da porta: interruptor ligado nos dois lados e este
computador a controlá-lo. Sem elas, ou com dois visores de nós com o mesmo nome, vale o envio pela janela, que o outro lado
aceita. Um arrasto do sistema feito diretamente para a janela continua a ser esse envio. **Por experimentar em máquinas reais.**

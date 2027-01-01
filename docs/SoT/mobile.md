# Celular Android (`services/bindnet-android`)

App Android que usa os serviços e a VPN de computadores Bindnet (até **cinco**
emparelhados, **um em uso** de cada vez), em qualquer rede, sem estar no hotspot dele. É só cliente: não expõe serviços, não
encaminha para terceiros e não entra na busca de servidores da malha. O emparelhamento segue
[pairing.md](pairing.md); aqui fica o que é próprio do celular.

## Obter o app

- Painel → Bindnets → **Obter o app**: um QR por canal, com o APK que vem na
  imagem do `backend` (`GET /api/mesh/mobile-app` lista-os): **Internet**
  (gateway, `/_bindnet/app/bindnet.apk`), cada **IP** da rede local (o mesmo
  caminho, em HTTP) e **Wi-Fi do Bindnet** (`bindnet.local.com`).
- A descarga não pede sessão: o APK não tem segredos. Pelo IP o nginx só serve
  este ficheiro; o resto responde 404.
- `services/bindnet-android/release.sh` gera o APK (R8) em `services/bindnet-backend/mobileapp`,
  que se versiona com o código para todos os Bindnets entregarem o mesmo.
  **A chave de assinatura tem de ser sempre a mesma**: o Android recusa atualizar
  um app assinado com outra. Sem `BINDNET_KEYSTORE`, usa-se a chave de
  desenvolvimento da máquina.

## Emparelhar

- Três entradas no app: procura na rede local (começa sozinha ao abrir o ecrã),
  **QR** do painel (Bindnets → Parear celular) e endereço escrito (IP ou gateway). O dono aceita sempre no
  painel. O pedido leva `mobile: true`.
- O app mostra por que caminho os dois se encontraram e o que mais tentou: no pedido, na espera, no código e em «Avançado»
  ([regras](pairing.md#por-que-caminho-se-encontraram-pairingpath)).
- **Começado no computador** (Bindnets → Procurar celular): o app, enquanto está
  aberto e sem computador (ou no ecrã de emparelhar outro), atende na porta **8532** da rede local só o nome e o
  fingerprint (`GET /discover/info`, a busca do `worker` com essa porta) e um
  pedido (`POST /_bindnet/pairing/inbox`). O dono escolhe os serviços ao pedir
  (`POST /api/mesh/mobile-phones`), a pessoa aceita no celular e este responde
  com `POST /{id}/accept` assinado, como entre dois Bindnets. Em segundo plano, ou já
  emparelhado e fora desse ecrã, o app fecha a porta e não aparece. Com o Wi-Fi em poupança de
  energia um celular demora segundos a responder e o `worker` dá 0,7 s a cada
  endereço: o app mantém o Wi-Fi desperto enquanto a porta está aberta
  (`AwakeWifi`) e `SearchPhones` insiste até cinco voltas.
- Na aceitação o dono escolhe **tudo** (por defeito num celular) ou **só alguns
  serviços**. «Tudo» (`mesh_pairings.offer_all`) acompanha sozinho o que o
  computador passar a resolver; muda-se depois em Serviços do emparelhamento.
- «Tudo» = os nomes com site no nginx deste computador (`local.com`, `bnet.com`
  ou outros), expostos na malha ou não. Os nomes de outros Bindnets só entram
  se o dono deles permitir repartilha. Não inclui portas sem site no nginx.

**Fim decidido no computador**: o app pergunta o `status` uma vez por minuto e também logo que o
computador responda 401, 404 ou 410 a outro pedido (`core/pairing/Ended.kt`, `state/NodeSync.kt`).
Confirmado o fim, esquece o emparelhamento, fecha a VPN e o controle, avisa e volta ao ecrã de
emparelhar. Sem rede não conclui nada.

**Acesso ao emparelhar**: ver «Acesso ao emparelhar, e a senha depois» em
[remote-control.md](remote-control.md).

**Endereço P2P:** o ecrã de emparelhar e as Definições mostram o endereço e a porta por onde a internet vê o
celular, perguntados ao servidor STUN só enquanto o ecrã está aberto (antes de emparelhar, o da Cloudflare;
depois, o do computador, e nada se este o desligou). A porta muda a cada abertura e a cada rede. Com uma ligação P2P
em curso mostra o endereço dela, que é o que o computador tem de colar. Para emparelhar e voltar a ligar por
este caminho, ver [pairing.md](pairing.md), «O telefone pelo Endereço P2P».

**Vizinhos próximos:** quem emparelhou com o computador mas não com este celular não aparece nos nós, nos
ficheiros nem nos destinos de envio. O atalho «Vizinhos próximos» lista-os; escolher um só serve para trocar
ficheiros através do computador, e não cria nenhum emparelhamento.

**Quem aparece na procura:** só o que está à mão. O telefone e o computador varrem a rede local,
o cabo USB (partilha de internet por USB) e uma rede por Bluetooth, se houver; túneis e VPN ficam
de fora. Ao mudar de rede, a lista esvazia-se e a procura recomeça. Por Bluetooth sem essa rede
ainda não se encontra nem se emparelha: os canais Bluetooth do Bindnet exigem um acordo já feito.

## Vários computadores

Cada computador emparelha-se como o primeiro (QR, ID, busca na rede, endereço ou pedido do computador), pelo
atalho «Emparelhar outro computador» em **Início** (tocar no nome do computador) ou em **Nós**.

- **Limite de 5**, verificado ao guardar (`Computers.add` e `NodeStore.save`) e antes de qualquer pedido à rede,
  também nos pedidos que chegam de fora (ligação `bindnet://`, QR, notificação, porta 8532). O mesmo computador
  não se emparelha duas vezes; um emparelhamento acabado ou fora de validade dá o lugar ao novo.
- **Um em uso.** O Android só dá uma VPN, por isso o app fala só com o computador escolhido. Os outros ficam
  guardados e não alcançam o celular: é sempre o celular que liga. Se um deles terminar o emparelhamento, o app
  sabe-o quando for escolhido.
- **Mudar** fecha o que era do anterior (VPN, ligações, controle, ecrã, som, câmara, micro, pastas, transferências,
  notificações por responder, acordos e avisos). Com transferências ou gravações a meio, o app pede para esperar.
- **Por computador**: chaves, validade, senha de acesso guardada, senha de entrada no celular, meios aceites,
  VPN do servidor, favoritos, «Deixar ver»/«Deixar controlar», avisos no computador e pastas deste celular.
  Um computador novo começa com a VPN e os interruptores desligados.
- **Para todos**: «Ligar/Desligar», «Esconder da rede», guardar ou copiar sozinho o que chega, apps dos avisos e
  histórico.
- **Desemparelhar** tira só o computador em uso, apaga as suas chaves neste celular e passa ao usado antes dele.

## Como um nome chega ao computador

1. O app abre uma VPN local (`VpnService`, rede `198.18.0.0/16`) que só leva o
   DNS e os nomes do computador. Os outros nomes vão ao DNS da rede.
2. O TLS da app ou do browser termina **no próprio celular**, com um
   certificado do nome assinado pela CA do computador (ver abaixo).
3. O pedido segue por outro TLS, verificado, pelo primeiro canal que responda:
   - **direto** (IP do computador, 443): SNI e Host
     `mesh-direct.bindnet.internal`, conferido com a CA do par;
   - **gateway** (Pangolin): certificado público do gateway.
4. Leva `X-Bindnet-Host: <nome>` e `X-Bindnet-Pairing: <token>`. O nginx pergunta
   ao backend (`auth_request`) se o emparelhamento vale para o nome e entrega ao
   site local (443, ou 80 se só tiver HTTP). Nome desconhecido: 421; sem
   permissão: 403; HTTP em claro no canal direto: 404.

Os projetos em desenvolvimento publicados ([projects.md](projects.md)) são sites locais como os
outros: aparecem em Serviços se o acordo for «Tudo» ou incluir o nome.

## Certificado

- O celular confia na **CA do computador**, a mesma que o hotspot distribui
  ([certificates.md](certificates.md)): quem já a instalou não faz nada.
- `POST /api/mesh/pairing/{id}/certificate` (assinado; `{name, publicKey}`)
  devolve um certificado de servidor de 60 dias, só para nomes libertados. A
  chave privada nunca sai do celular e nada é guardado no servidor.
- **Limite do Android**: desde o Android 11 nenhuma app instala uma CA. O
  `CertificateAssistant` (serviço de acessibilidade, que a pessoa autoriza) faz
  os toques nas definições e escolhe o ficheiro (o seletor abre em «Recentes»,
  que não o mostra: vai pelo menu lateral a «Transferências»). **Nunca** confirma o aviso nem
  toca no ecrã do código, só trabalha a pedido do botão e desliga-se no fim.
  «Fazer à mão» abre as definições na linha certa, sem essa autorização.
- Browsers que ignoram as CAs do utilizador (Firefox, por defeito) e apps que
  não confiam nelas continuam a recusar.

## VPN do servidor

- O celular **pede**, o dono permite no painel (`mesh_mobile_vpn`: `none`,
  `requested`, `allowed`, `denied`) e escolhe a saída ou deixa o celular escolher
  o país. Depois de uma recusa só há novo pedido ao fim de 10 min.
- `GET /_bindnet/pairing/{id}/vpn` (assinado, `Upgrade: bindnet-vpn`) →
  `backend` (`internal/mobilevpn`) → `GET /vpn/mobile` do `vpn-egress`. Molduras:
  tamanho (2 bytes), tipo (1 byte: pacote, estado, ping) e conteúdo. O backend
  revalida a permissão a cada 10 s e corta o canal.
- No `vpn-egress`, `mob0` (MTU 1400, `10.98.0.0/24`) só encaminha para `tun*`, só
  para destinos públicos, e nunca fala com o contentor nem com a rede do
  computador. Cada celular fica preso à sua política como um dispositivo do
  hotspot ([vpn.md](vpn.md)).
- **Kill switch**: com a VPN ligada, sem canal ou sem túnel não há internet; o
  IPv6 fica bloqueado e o DNS público também vai pelo túnel. A rede local do
  celular continua acessível.

## Portal do hotspot

- O separador «Wi-Fi» do app faz o que faz o portal cativo
  ([hotspot-clients.md](hotspot-clients.md)): saldo, cotas, movimentos, avisos e
  vouchers. `GET /api/mesh/pairing/{id}/portal`, `POST …/portal/redeem` e
  `POST …/portal/read`, assinados (`internal/mobileportal`).
- Um voucher que troca o perfil do celular pede confirmação: a resposta (assinada)
  traz `conflict` e o app pergunta antes de repetir o pedido com
  `confirmSwitch: true`. O app envia sempre `confirmSwitch`; quem não o envia é um
  app antigo e recebe um 409 em texto, a dizer que o voucher não foi gasto e onde
  confirmar.
- O dispositivo é o cliente do hotspot com o **IP de origem visto pelo nginx**,
  nunca um MAC ou IP enviado pelo app. Pelo gateway, ou fora do hotspot, a
  resposta é `connected: false`.
- Depois de emparelhado, o app fala com a rede local por TLS (443, CA do
  computador): quem fica sem crédito tem a porta 80 desviada.

## App

- **Navegação:** barra Início · Ferramentas · **Captar** · Ficheiros · Nós. Serviços, Internet, Controlar, Ecrã externo e
  Sessões abrem-se do Início; o nó, do mapa em Nós ou da linha da ligação. O orbe do Início liga e desliga.
- **Ferramentas pela sessão de controle:** **Slides** (seguinte, anterior, ecrã preto, começar e sair), **Média**
  (tocar ou pausar, faixas e volume) e **Ditar** (reconhecimento de voz do Android; o texto mostra-se antes de ser
  escrito). Só usam teclas e texto que o computador já aceita, pedem a autorização de Controle e contam no histórico
  de sessões.
- **Tema** claro, escuro ou do sistema, em Definições. «Captar» abre a câmara ou envia da galeria, ficheiros e o que estiver copiado.
- Kotlin e Compose: `core/` (protocolo, DNS, TCP, TLS; JVM pura, com testes) e
  `app/` (Android). Só em retrato, normal ou invertido.
- Liga sozinho depois da aceitação e ao abrir, até a pessoa desligar. «Abrir no
  navegador» liga primeiro, se for preciso.
- **Recentes**: ligado, o app não aparece na lista (`keepOutOfRecents`). No TCL,
  limpar um app dali força a paragem (`com.tct.onetouchbooster`): a ligação cai
  e nada chega até ser aberto. A exclusão da otimização de bateria não o evita.
- **Canais**: o app testa todos ao mesmo tempo (estado assinado pelo computador
  e, na rede local, também o TLS dos serviços) e mostra quais funcionam, o
  tempo de resposta, o motivo da falha e qual está em uso.
- Compilar: `cd services/bindnet-android && ./gradlew :core:test :app:lintDebug
  :app:assembleDebug` (JDK 17 e Android SDK em `ANDROID_HOME`). Não faz parte do
  Compose nem das imagens Docker.

## Controle remoto

- `core/control/` (protocolo, canais, gestos) e `app/control/` + `ui/Control*.kt`:
  rato, teclado e ecrã do computador, com som. O acordo pede-se e encerra-se no
  app; o protocolo está em [remote-control.md](remote-control.md).
- **Ver e controlar o celular** sem cabo: o app partilha o ecrã (`MediaProjection`, com
  confirmação no aparelho) e executa os gestos por um serviço de acessibilidade, com uma
  notificação «Parar». Com cabo e adb o computador usa o adb. Detalhes e limites em
  [remote-control.md](remote-control.md#celular-pelo-app). Android 8 ou posterior (som só no 10 ou posterior);
  por confirmar em aparelho real.
- **Internet direta**: o app usa-a pela biblioteca nativa `libbindnet_p2p.so`
  (`core/direct/NativeDirect`), com os sockets fora da VPN do app; sem a biblioteca no APK não
  há este meio. O servidor STUN chega no `GET /api/mesh/pairing/{id}/control`.
- Os atalhos (Ctrl+C e semelhantes) assumem um teclado QWERTY no computador.
- **Tocar aqui o som do computador** (`control/speaker/`): interruptor em Ecrã externo. Um serviço em primeiro
  plano recebe só o som, também com o app fechado. No computador escolhe-se este celular em «Som».
- **Sessões** (Início): o que este celular fez com o computador e «Encerrar tudo», que funciona sem rede e se
  entrega depois; regras em [remote-control.md](remote-control.md). O registo fica só no celular.

A depuração (adb) liga-se e desliga-se no app, no ecrã do computador emparelhado, depois de dada uma vez a autorização a partir de um
computador: `adb shell pm grant com.bindnet.node android.permission.WRITE_SECURE_SETTINGS` (perde-se ao desinstalar).
O computador só a pode pedir com «Deixar o computador pedir a depuração» ligado (ver `remote-control.md`).

## Placas do celular

**Ferramentas → Câmara no PC** (ou o ecrã do nó → Placas do celular) empresta a câmara e o microfone ao computador. Cada um liga-se à
parte: só agora, 1 hora ou sempre. Quando é o computador a pedir, chega uma notificação que abre
este ecrã; nada começa sem um toque aqui. O Android pede a sua própria autorização da câmara e do
microfone na primeira vez.

- No ar, há uma notificação permanente «No ar · <computador>» com **Parar**, também com o app
  fora do ecrã (serviço em primeiro plano, tipos `camera` e `microphone`). Se o Android fechar o
  app, a captura acaba e não volta sozinha.
- Câmara: 720p, 1080p ou 4K a 30 imagens por segundo, só as que a câmara e o codificador do
  aparelho suportam; virar e luz. A imagem fica direita com o celular de pé ou deitado.
- Microfone: Opus mono em pacotes de 20 ms (o codificador do Android não faz mais curtos), com a
  redução de ruído do aparelho quando existe. Precisa do Android 10.
- No ar, o cartão mostra a imagem que segue para o computador e a onda do microfone. A pré-visualização é uma
  saída à parte da câmara, até 720p, e só recebe imagem com o ecrã à vista (`CameraPreview`).
- O escudo do cabeçalho mostra o que está autorizado e retira-o.
- Nada fica gravado, e só vai pela rede local ou pelo cabo USB.
- A câmara é uma só: enquanto o computador a usa, «Captar» diz onde a parar, e volta a mostrar a
  imagem quando fica livre; com «Captar» aberto, a placa não começa e diz porquê.

## Câmara

Abre-se em «Captar» (Foto, Vídeo, Código, Documento) e em Ficheiros. `core/capture/` tem a lógica sem Android (estado, ficheiros temporários, destinos,
códigos, folhas), `app/camera/` liga-a à câmara (`device/`: Camera2 e MediaRecorder) e `ui/camera/` só desenha.
Sem dependências novas: a CameraX não está em cache; o leitor é o zxing-cpp que o app já traz.

- **Gravar áudio e ecrã** (também em «Captar»): num serviço em primeiro plano, com aviso permanente e **Parar**, até
  120 MB. Uma gravação por enviar perde-se se o app for fechado ou atualizado. O Android pede autorização a cada gravação do ecrã. Antes de enviar revê-se e escolhe-se o destino; o
  ficheiro fica na pasta privada das capturas, apaga-se depois de enviado ou descartado e nada vai para a galeria.
- **Foto e vídeo**: vídeo até 60 s ou 100 MB, H.264 720p a 6 Mbit/s com AAC. Revê-se, escolhem-se um ou vários nós e
  «Guardar lá» ou «Pronto a colar»; o envio é o de Ficheiros (`Uploads`), com progresso, cancelar e repetir.
- **Privacidade**: a fotografia sai sem EXIF (localização, aparelho, hora), só com a orientação (`JpegCleaner`). Os
  ficheiros vivem na pasta privada `no_backup/captures` e são apagados quando o último envio acaba ou é cancelado,
  ao desistir, e todos ao arrancar o app. Um envio falhado guarda o ficheiro até se repetir ou cancelar.
- **Permissões**: câmara ao abrir o ecrã; microfone ao gravar (recusado, o vídeo fica sem som). A câmara só está
  ligada enquanto a imagem se vê; sair do app para a gravação e fica com o que já havia.
- **Códigos** (QR, Aztec, Data Matrix, PDF417, EAN, UPC, Code 128): o conteúdo é entrada não confiável, com limite de
  tamanho e sem caracteres de controle (`ReadCode`). Primeiro mostra-se; nada abre sozinho. Só `http`/`https` sem
  utilizador no endereço abre no navegador; um convite do Bindnet segue o emparelhamento de sempre, com confirmação;
  voucher, rede Wi-Fi (Android 11+, o sistema pergunta), copiar e enviar o texto a outros nós.
- **Documento**: até 20 folhas; encontra os cantos (ou arrastam-se), endireita, tira a sombra e junta num PDF.
- **Tempos**: `adb logcat -s bindnet` mostra a abertura até à primeira imagem e o disparo até ao ficheiro.
- O leitor do emparelhamento (`QrScannerActivity`, abaixo) continua à parte.

## Avisos no computador

**Ferramentas → Avisos no PC** mostra no computador emparelhado os avisos deste celular. Desligado por omissão e sem
nenhuma app escolhida: a pessoa liga, dá o acesso às notificações nas definições do Android e escolhe as apps. Numa
instalação por fora da loja o Android 13 ou posterior pode pedir que se permitam antes as definições restritas.

- **Não saem** avisos secretos (no aviso ou no canal), fixos, resumos de grupo, marcados só para o aparelho, de outro
  perfil, do próprio Bindnet nem de apps por escolher.
- **Códigos de verificação** e, com o ecrã bloqueado, o que o celular foi configurado para esconder vão sem título nem
  texto e sem resposta. Se o Android não deixar ler essa escolha, o conteúdo fica no celular. A deteção de códigos é
  por palavras e formatos: prefere esconder a mais, mas não é infalível.
- **Só pela rede local, pelo cabo ou Bluetooth, ou pela internet direta**, com o TLS verificado; nunca pelo gateway,
  que abre o TLS a meio do caminho; o computador recusa-os por aí. Só o «desligado», sem conteúdo, vai por qualquer canal.
- **Envio:** quando os avisos mudam (`PUT /api/mesh/pairing/{id}/notices`, assinado, com a resposta assinada). Não há
  consulta nova: a lista de ficheiros, que o app já pede, diz se o computador perdeu o retrato ou tem pedidos.
- **Escolher as apps:** com ícone e procura; as já escolhidas ao abrir ficam em cima. «O que nunca sai» resume as regras acima.
- **No computador** ficam só em memória (30 por celular, 1 h sem notícias do celular), nunca na base de dados nem em registos.
  Aparecem no painel (**Nós → Celular**), na janela do Linux (**Nós → Celular**) e como aviso do sistema.
- **Responder** usa apenas a resposta que a própria notificação oferece; **dispensar** tira-a do celular. Só vale
  para um aviso ainda ativo, com sessão no painel; o pedido expira em 2 minutos. Com o app fora do ecrã e ligado,
  chega em cerca de 10 s.
- Desligar os avisos, tirar o acesso, desligar a ligação ou desemparelhar apaga-os no computador.

## Capturas de ecrã

Com «Oferecer capturas» ligado (Definições, desligado por omissão), cada captura de ecrã faz
aparecer um aviso do Bindnet por cima da app aberta: **Enviar** ou **Copiar no computador**,
sem passar por «Partilhar». Tocar no aviso abre a escolha do destino. O aviso sai ao fim de um minuto.

- O cartão de captura é do Android e não aceita botões de outras apps: por isso é um aviso à parte.
- Pede a permissão de ver imagens, só ao ligar o interruptor. O app olha apenas para o nome, a
  pasta e a hora da imagem mais recente; o conteúdo só é lido ao tocar em «Enviar» ou «Copiar».
- Funciona enquanto o app está vivo, o que a ligação ao computador garante.

## Ficheiros, QR e visibilidade

- **Ficheiros** (`files/`, `ui/File*.kt`, `core/Files.kt`): envia ficheiros, fotos e
  vídeos, texto ou links (seguem como `.txt`), escolhidos no app ou por
  «Partilhar» do Android; guarda em Transferências/Bindnet.
  - **Para copiar**: «Partilhar» abre a escolha do nó e entre «Área de transferência» e
    «Como ficheiro» (`ShareSheet`). No ecrã Ficheiros a escolha é «Para copiar», e
    «Copiado» envia o que está copiado no celular. O que chega para copiar traz «Copiar»
    na notificação (`Clips`). Regras em [lan-tools.md](lan-tools.md).
  - `TransferQueue`: um envio de cada vez (limite do computador), e as descargas
    numa fila própria. Mostra velocidade e tempo que falta, cancela e repete.
    Continua com o app fora do ecrã enquanto o Android não o fechar.
  - `TransferHistory`: as últimas 100 transferências e a preferência «Guardar
    sozinho o que chegar» em `files.json`, na pasta privada do app. Esta só
    abrange o que foi enviado a este celular, uma tentativa por ficheiro e sessão.
  - Com a ligação ligada, pergunta de 10 em 10 s e avisa do que chegou. O lado
    do computador está em [lan-tools.md](lan-tools.md).
- **Notificações** (`notify/`): uma por ficheiro, com «Receber» e «Recusar», e
  uma para o pedido de um computador, com «Aceitar» (pede o ecrã desbloqueado no
  Android 12+) e «Recusar»; respondem sem abrir o app (`NoticeReceiver`). Não há
  serviço de push externo: sem a ligação ligada e com o app fechado nada chega.
  «Recusar» um ficheiro só o esquece no celular; o computador não é avisado (o que
  era para copiar é apagado lá). O
  pedido de emparelhamento continua a só chegar com o app aberto.
  - **Outros nós da malha** (`NodePicker`): no topo escolhe-se com quem trocar, o
    computador emparelhado ou outro nó a que ele chega (computadores, os outros
    celulares dele e os celulares de outros nós). Passa tudo pelo computador, que
    tem de ter libertado «Tudo» a este celular; sem isso, ou com um computador
    antigo, a fila não aparece.
  - «Receber da malha» (desligado por omissão) deixa os outros nós enviarem a este
    celular. O que vem deles mostra o remetente e nunca é guardado sozinho.
- **Serviços remotos**: em Serviços, os nomes que vêm de outros nós aparecem
  agrupados pelo nó de origem. São os que o dono desse nó deixa repartilhar.
- **QR do convite**: `bindnet://pair?f=<fingerprint>&n=<nome>&g=<gateway>&c=<canais>`,
  sem `https://` nem a porta 8531. A forma antiga (`?d=<JSON em base64url>`)
  continua a ser aceite; um app anterior a esta alteração não lê a nova.
- **Leitura do QR** (`QrScannerActivity`, `QrDecoder`): o painel escuro fazia a
  câmara queimar o QR, por isso mede-se a luz ao centro com -1 EV. Lê o
  **zxing-cpp** (3.0.2, a última com o Kotlin 2.2 do projeto); o
  zxing-embedded fica só com a câmara. No painel (`brandQr.ts`), correção M, verdes
  escuros e margem de 4 módulos: não clarear as cores nem encolher o QR.
- **Esconder da rede** (`NodeState.hidden`): fecha a porta 8532, e a escolha
  sobrevive a desligar-se de um computador. Emparelhado, a porta só abre no ecrã
  de emparelhar outro computador.
- **Pastas** ([folders.md](folders.md)): em Ferramentas → Pastas (ou no computador, em Nós), as que o computador
  oferece e as deste celular que ele pode abrir.

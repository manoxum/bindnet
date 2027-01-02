# Emparelhamento entre Bindnets (`services/bindnet-backend/internal/pairing`)

Nenhum Bindnet entra na malha de outro só por ser configurado ou encontrado
na busca: os dois têm de se emparelhar. Não há modo legado: peers sem
emparelhamento ativo não trocam rotas nem serviços.

## Ciclo de vida

- **Pedido** (`POST /api/mesh/pairings`, sessão): o emissor indica o
  endereço (`IP:porta` da descoberta ou a URL do gateway Pangolin) e os seus
  termos. O backend gera um par X25519 e envia ao backend do outro nó
  (`POST /api/mesh/pairing/inbox`, porta do painel, ou
  `<gateway>/_bindnet/pairing/inbox`) o **mínimo**: identidade (fingerprint,
  nome), a chave pública, a CA pública, os termos (incluindo os serviços que
  oferece, que o outro precisa de ver para decidir) e **um único caminho de
  resposta**: o IP de origem que este computador usa para chegar àquele
  canal (pedido direto) ou o gateway próprio (pedido pelo gateway do outro).
  Os outros canais e o gateway num pedido direto só seguem **depois de
  aceite**, pela sincronização assinada. Fica `pending_out` de um lado e
  `pending_in` do outro (no máximo 20 pedidos pendentes recebidos; um novo
  pedido do mesmo fingerprint substitui o anterior). O IP de origem do
  pedido vira o canal do recetor.
- **Aceitação** (`POST /api/mesh/pairings/{id}/accept`, sessão): o recetor
  escolhe os seus termos, que só podem estreitar a proposta (só oferece se
  o outro pediu para usar; só usa se o outro ofereceu). Gera o seu par de
  chaves, calcula a chave partilhada e envia a aceitação assinada; só
  depois de o emissor a validar os dois lados ficam `active`.
- **Fim** (`POST /api/mesh/pairings/{id}/end`, sessão): recusar
  (`pending_in`), cancelar (`pending_out`) ou revogar (`active`). Vale logo
  deste lado (`declined_local`, `cancelled_local`, `revoked_local`) e o
  outro é avisado (`*_remote`); a revogação remota exige assinatura. Se o
  aviso falhar, o ciclo de sincronização volta a tentar.
- **Remover registo** (`DELETE /api/mesh/pairings/{id}`): só para
  emparelhamentos terminados.
- **Sincronização** (a cada 30s): cada lado consulta o estado do outro
  (`GET /api/mesh/pairing/{id}/status`, assinado) e atualiza ofertas,
  validade, gateway e o estado. A resposta a um pedido assinado vem também
  assinada (cabeçalhos `X-Bindnet-Timestamp`/`X-Bindnet-Signature`, método
  `RESPONSE`) e traz os **canais** e a **CA** do outro; só uma resposta
  com assinatura válida atualiza esses dois (os canais anunciados
  substituem os guardados). `lastContactAt`/`lastError` mostram se o outro
  responde. Um 401/403/404/410 só marca o fim remoto se um canal confirmar
  (`GET /api/mesh/pairing/identity`, público: fingerprint e, com a localização ligada, nome) que quem
  responde é mesmo o Bindnet esperado; o IP guardado pode ser agora de outro
  servidor, e a recusa dele não revoga nada. Um Bindnet mais antigo, sem
  `/identity`, nunca fica revogado por este caminho.

## Por que caminho se encontraram (`pairing/path`)

Cada pedido regista o caminho usado, o tempo desde que a pessoa pediu e o que mais se tentou. Os dois lados veem-no: ao
aceitar, ao comparar o código, durante a procura e, depois, no emparelhamento (painel, janelas do computador e app).

| Caminho | O que é |
| --- | --- |
| `lan`, `vpn`, `internet` | canal direto: rede local, VPN (100.64/10) ou endereço público |
| `gateway` | o endereço `https://` do outro |
| `opened` | uma ligação que o outro já tinha aberta até aqui |
| `public` | procura na rede pública (DHT): só localiza, nunca é o caminho usado |
| `p2p` | internet direta (UDP furado) |
| `mesh` | através de outros Bindnets |

- Cada alternativa diz o resultado (não o encontrou, sem resposta, respondeu por outra porta…) e o tempo que levou. «Ainda
  sem resposta quando o pedido seguiu» quer dizer que outro caminho serviu antes.
- **Nunca leva endereços, nomes nem IDs**, só tipos e tempos.
- O emissor manda-o no pedido, em `way` (opcional, não assinado, só para mostrar). O recetor fica com as tentativas do
  emissor, mas o caminho usado é o que ele próprio viu o pedido fazer; palavras desconhecidas deitam-se fora.
- Guarda-se no JSON de `mesh_pairings.handshake` e fica depois de ativo; é o do emparelhamento, não muda se mais tarde
  passarem a falar por outro canal (esse está em «Canais»). Um emparelhamento anterior, ou vindo de um nó antigo, mostra
  só o que se sabe.
- No diário: `[backend] emparelhamento: pedido enviado: …; alternativas: …`, e o mesmo para recebido e não entregue.

## Sincronização em tempo real

- Quando uma oferta muda (`PUT /api/mesh/pairings/{id}/offer`), o backend avisa o
  outro lado com um pedido assinado `POST /api/mesh/pairing/{id}/changed` (por
  canais ou gateway, como o `status`). Quem recebe sincroniza logo
  (`syncNow`: o mesmo `status` assinado, sem esperar pelo ciclo) e reconcilia os
  túneis. O ciclo periódico passou de 30 s para 10 s e é a rede de segurança
  (um Bindnet mais antigo, sem `/changed`, responde 404 e fica no ciclo). O
  `dns-provider` consulta os pares de 5 s em 5 s (rotas marcadas paradas só
  após 45 s sem resposta). Um serviço novo oferecido por um par aparece em
  segundos.
- **Notificações do emparelhamento** (centro de notificações, ver
  [operations.md](operations.md#centro-de-notificações-do-painel)): pedido
  recebido, emparelhamento ativo, terminado pelo outro lado, serviços
  oferecidos/retirados pelo par, par sem resposta/de volta.

## ID do Bindnet (`pairing/bindnetid`)

É o que a pessoa lê e escreve em vez de um endereço: 12 algarismos, `SHA-256("bindnet-id-v1:" + fingerprint)`,
primeiros 8 bytes, módulo 10¹² (`bindnetid.Of`; no Android `core/peer/BindnetId.kt`, com os mesmos casos de teste).
Vê-se em `GET /api/mesh/id` (sessão), na busca (`bindnetId`) e no app (o do celular).

- **Resolução.** `POST /api/mesh/pairings` com um ID procura-o entre os Bindnets da busca na rede local/USB e os que
  se anunciaram. Dois fingerprints diferentes com o mesmo ID: recusa. Depois do pedido, quem respondeu tem de ter esse
  ID, senão o pedido cancela-se. Com a localização desligada, o outro não se encontra pelo ID.
- **Fora da rede local** o ID só se resolve com «Encontrar pelo ID pela internet» ligado nos dois (desligado por
  omissão), pela DHT pública: ver [find-by-id.md](find-by-id.md). Sem isso usa-se a opção avançada.
- **Segurança.** O ID não é segredo nem prova: sai do fingerprint, que é público na rede, e outro aparelho pode
  anunciar o mesmo. Quem protege é o código de 6 dígitos confirmado dos dois lados e as chaves do emparelhamento.
  Adivinhar um ID não dá nada: só serve para pedir, com sessão no painel, um emparelhamento na própria rede.
  Revogado o emparelhamento, o ID não reabre nada.
- **Publicação.** `/discover/info` já não dá o gateway; o «Endereço P2P» só se pede quando se abre a opção avançada.

## SSH pela malha (`ssh_*.go`)

Um Bindnet pode oferecer o SSH do seu computador a um nó emparelhado, sem abrir
portas nem criar contas no host. Tudo corre sobre a ligação assinada do
emparelhamento (canais diretos ou gateway), por isso não há nome nem túnel novo.

- **Conta dedicada por nó** (aba *SSH* do nó, `PUT /api/mesh/pairings/{id}/ssh`):
  utilizador `bn-<nome>` e senha gerada (160 bits, mostrada **uma vez**; só o
  hash `scrypt` fica em `mesh_ssh_peers`). Cada conta tem um **mapeamento**:
  `host_user` (utilizador do host cujos privilégios o nó herda; **nunca root**, escolhido num select alimentado por `GET /api/mesh/ssh/host-users`, que lê o `/etc/passwd` do host montado só para leitura em `/host-passwd` e valida o nome ao gravar) e
  `start_dir` opcional. «Desligar» apaga a senha.
- **Gateway SSH do Bindnet** (`golang.org/x/crypto/ssh`): o nó entra no gateway com
  a conta dedicada; o Bindnet abre a sessão no `sshd` do host (`target`, por
  omissão `10.91.0.1:22`) **como `host_user`**, com uma chave própria (tabela
  `mesh_ssh_gateway`) cuja pública o dono põe uma vez no `authorized_keys` desse
  utilizador (a aba mostra a linha). Passam sessões (shell, exec, sftp); `direct-tcpip`
  (redirecionamento de portas) é recusado; um shell abre em `start_dir`. O worker
  não ganha acesso novo ao host.
- **Aprovação por ligação**: o outro Bindnet pede `GET /api/mesh/pairing/{id}/ssh`
  (assinado, `Upgrade: bindnet-ssh`; nginx tem a location própria no canal direto
  e no gateway). Fica um pedido `pending` em `mesh_ssh_requests`, com aviso no sino e
  nos canais externos; o dono aprova/nega na aba (`POST /api/mesh/ssh/requests/{id}/decision`)
  em 60 s, senão nega. **Nó de confiança** (`trusted`) dispensa a aprovação, mas
  continua a exigir utilizador e senha. Só se serve com o modo da malha a enviar; só
  se usa a receber.
- **Lado cliente**: a aba abre uma porta em `127.0.0.1` (≥1024, guardada e reposta no
  arranque) que liga ao gateway do outro nó: `ssh -p <porta> <utilizador>@127.0.0.1`
  com a conta que o dono lhe deu.
- **Fim do acesso**: uma sessão aberta fecha em 1 a 3 s se o dono retirar o SSH, trocar a
  conta ou a senha, terminar o emparelhamento ou parar de enviar (`watch.go`); se a base
  não responder durante cerca de 10 s, também fecha.
- **Chaves de anfitrião** (`mesh_ssh_host_keys`, pacote `hostkeys`), nos dois saltos:
  - *gateway do outro nó*: ele assina a chave com a chave do emparelhamento na resposta que
    abre a ligação (`X-Bindnet-Ssh-Host-Key` e `-Signature`, presas ao pedido). A primeira
    fica guardada. Um nó antigo não assina: a pessoa confirma a impressão digital. Vale para
    o terminal do painel; na porta local quem confere é o `ssh` da pessoa.
  - *`sshd` deste computador*: a primeira de cada destino fica guardada.
  - Chave diferente: recusa antes de enviar a senha e explica, mesmo que venha assinada. Só
    se esquece a antiga com a mesma prova (`POST /api/mesh/ssh/host-keys/forget`).
- Limites: sem redirecionamento de portas nem agente.

### Terminal no painel (`meshssh/terminal`, página `/terminal`)

Um cliente SSH dentro do backend, ligado ao navegador por WebSocket. Usa o mesmo caminho da
porta local (`dialSSHPeer`): ligação assinada, aprovação do dono, conta dedicada. Não há rota
nova no worker nem acesso novo a nenhum computador.

1. `POST /api/mesh/terminal/tickets` com a senha do painel e, se estiver ligado, o segundo passo dá um bilhete de uso único, de
   30 s, preso à sessão e ao nó. A senha errada tem o travão das configurações (`secondstep.Prove`).
2. `GET /api/mesh/terminal/ws` (sessão, HTTPS e origem do painel). A primeira mensagem leva o
   bilhete, o utilizador e a senha do SSH; nunca vão no endereço.
3. O backend abre o túnel, confere a chave, autentica e pede um pseudo-terminal.

- **Limites**: 8 terminais, 4 por nó. 30 min sem escrever fecham (aviso 1 min antes; a saída
  não conta como atividade). Fecha também ao sair do painel, ao terminar o emparelhamento e
  ao parar de receber.
- **Contrapressão**: até 256 KB por desenhar no navegador; cheio, deixa-se de ler do SSH e o
  programa espera. Cada salto SSH guarda até 2 MB (constante da biblioteca), por isso, com um
  programa a escrever sem parar, o Ctrl+C só se vê depois de desenhado o que já vinha.
- **Auditoria**: `mesh_terminal_opened`, `_closed` (motivo e segundos), `_refused` e
  `_identity_refused`, com nó, conta e endereço. Nunca o que se escreveu nem o que apareceu.
- **Navegador**: xterm.js, carregado só nessa página. OSC 52 pede um clique antes de escrever
  na área de transferência e nunca a lê; colar tira caracteres de controle; só abre ligações
  http e https, e mostra o destino quando o texto o pode esconder (OSC 8).

## Modo da malha (ligar/desligar por sentido)

`MESH_MODE` (`dns_config`, painel «Malha» na página Bindnets, vale em
segundos): `both` (padrão), `receive` (só usa os serviços dos outros),
`send` (só oferece os seus) ou `off`. Os emparelhamentos ficam ativos em
qualquer modo (estado, canais, chaves e termos continuam a sincronizar); só
pára o tráfego. Sem **envio**: o `authorize` recusa o token do outro, o
`status` anuncia oferta vazia (os termos guardados voltam ao religar) e o
dns-provider responde a `/discover/routes` com lista vazia. Sem
**receção**: o dns-provider não consulta ninguém (as rotas remotas saem da
tabela) e o backend não cria túneis (os existentes saem no ciclo de 20 s).
O acesso do próprio computador aos seus serviços não é afetado.

## Repartilha (A→B→C)

C é o dono do serviço, B o emparelhado que o usa e o repassa, A quem o recebe
por B. São precisas **duas escolhas**, e basta uma cair para o acesso acabar:

1. C marca que B pode **repartilhar** o serviço. `offerReshare` é um
   subconjunto da oferta (`mesh_pairings.offer_reshare_services`; o outro lado
   guarda-o em `peer_offer_reshare_services`) e define-se em «Adicionar
   serviços» (`PUT /api/mesh/pairings/{id}/offer` com `reshare`).
2. B escolhe repassá-lo a A («Repartilha» na página do Bindnet;
   `PUT /api/mesh/pairings/{id}/relay`). Fica em `mesh_relay_offers`, preso ao
   fingerprint do dono: outro nó com o mesmo nome não herda a escolha.

Regras em `internal/pairing/relay` (escolhas e anúncios), `pairing/access`
(autorização) e tráfego em `internal/meshrelay`.

**Anúncio.** Só no `status` assinado, no campo opcional `relay`: `services` (o
que repasso a quem pergunta, com o dono) e `targets` (a quem repasso os
serviços de quem pergunta). Um campo vazio diz «conheço a repartilha»; um
Bindnet antigo não o envia. O que o par disse fica em `mesh_relay_peers`. Uma
mudança avisa logo os afetados (`POST /{id}/changed`).

**Limites.** Há no máximo **um intermediário**: o que chega repassado nunca
volta a sair. Quem recebe confirma: A larga anúncios cujo dono seja ele próprio
ou B; B recusa (508) um pedido que já venha a favor de outro, ou cujo dono seja
A ou B; C recusa um pedido com mais do que uma origem, ou cuja origem seja C ou B.

**Dois caminhos.** O emparelhamento direto que ofereça o nome ganha sempre,
mesmo que não responda. Entre intermediários ganha o que responde e, entre
esses, o emparelhamento mais antigo.

**Pedido.** O túnel de A leva o pedido à entrada direta de B
(`mesh-direct.bindnet.internal`, 443) com `X-Bindnet-Host`, o token A–B e
`X-Bindnet-Relay-To: <fingerprint do dono>`. O nginx de B entrega-o ao backend
(`/_bindnet_relay`, só interno), que confere tudo e abre TLS com C, verificado
pela CA de C, com o token B–C e `X-Bindnet-Relay-For: <fingerprint de A>`. C só
aceita se o serviço ainda estiver marcado para repartilhar por B.

**Fim do acesso.** Não depende de A. C recusa logo os pedidos novos; B corta
também as ligações abertas assim que recebe o aviso de C, ou no ciclo de 10 s se
o aviso se perder. O corte em B é imediato. Um prazo que acaba sozinho corta até
5 s depois.

**O que cada um vê.** B decifra o tráfego ao passar, como já fazia nos túneis
dele e dos celulares: quem administra B pode ler e alterar o que A e C trocam.
C vê o nome e o fingerprint de A e o último uso, mas é B quem os diz: um B
alterado pode omiti-los e fazer passar o pedido por seu. A marca «repartilhar»
é, por isso, confiança em B. O acesso dos celulares de B não leva a indicação.

**Nós antigos.** B antigo não anuncia nada e recusa o pedido. Um C antigo não
saberia que o acesso é a favor de outro: B não o repassa e o painel pede que o
atualizem.

API do painel (sessão): `GET /api/mesh/relays` (o que repasso, o que posso
repassar, o que recebo, quem usa os meus), `PUT` e
`DELETE /api/mesh/pairings/{id}/relay` (`?service=`). O uso conta-se em memória,
desde o arranque do backend.

Ensaio com três nginx reais: `internal/meshrelay/edge/run.sh <pasta vazia>`.

## Canal funcional

`GET /api/mesh/pairings/{id}/channels/status` (sessão) testa cada canal do
emparelhamento ativo em paralelo (4 s cada): só é **funcional** o canal em
que o outro Bindnet responde ao `status` com o fingerprint certo e a
assinatura da chave do emparelhamento. Devolve, por canal, `working`,
`latencyMs`, `manual`, `gateway` e o `error`. O painel (cartão
«Emparelhamento») lista os canais com os funcionais em destaque e no topo, e
refaz o teste de 30 em 30 s.

## Reforço de canal

Num emparelhamento ativo, «Reforçar canal» (`POST
/api/mesh/pairings/{id}/channels`, `{"address": "host:porta" | "https://..."}`)
acrescenta à mão mais um caminho até o outro Bindnet. Antes de guardar, o
backend testa o canal com um `status` assinado: tem de responder o outro
Bindnet (fingerprint igual), com a **assinatura da chave do emparelhamento**
e estado ativo; senão recusa com o motivo (inalcançável, outro servidor,
sem prova da chave — por exemplo um Bindnet mais antigo). Os canais ficam em
`mesh_pairings.manual_channels` (máx. 8), entram na ordem de tentativa com os
restantes e **a sincronização não os substitui** (só substitui os anunciados
pelo outro). `DELETE /api/mesh/pairings/{id}/channels?address=` remove um.

## Canais voláteis e re-localização

Os canais (IPs) mudam de um dia para o outro; o que não muda é o
fingerprint e a chave partilhada do emparelhamento (par X25519 trocado no
pedido/aceitação, que assina pedidos e respostas dentro da validade). Quando
todos os canais de um emparelhamento ativo e válido falham, o backend (no
máximo de 5 em 5 minutos) pede ao worker uma busca na rede
(`POST /network/peer-scan`), procura o **fingerprint** do emparelhamento e
experimenta o endereço novo: só o adota se o outro responder ao `status`
com assinatura válida (o fingerprint localiza, a assinatura prova). Limite:
a busca não vê um Bindnet com a localização desligada (ver abaixo); esse
só se reencontra indicando o endereço à mão. Emparelhamentos terminados ou
expirados nunca são reavivados por isto.

O backend corre numa ponte Docker (`10.91.0.x`) e não vê as interfaces do
computador: os IPs reais e o IP de origem para um destino vêm do worker
(`GET /network/host-addresses?to=IP`). O nginx marca por onde entrou o
pedido de emparelhamento (`X-Bindnet-Channel: direct|gateway`) e dá o IP
real em `X-Forwarded-For` (só se confia nele no canal direto).

## Termos e direção

Cada lado decide, ao emitir e ao aceitar:

- se o outro pode usar os seus serviços e **quais** (nomes de
  `mesh_exposures`; um nome de zona cobre os subdomínios);
- se, com «todos», dá também **todos os serviços locais** (`offer_local`, só entre Bindnets e só na oferta de um acordo
  ativo): cada `*.local.com` deste computador ganha um nome na zona da malha que só esse acordo vê e usa;
- se quer usar os serviços do outro;
- quais abre também com o nome local (`local_names`, «Abrir também como *.local.com»). Com `offerLocal` no `status` (ele partilha todos os serviços locais, guardado em
  `peer_offer_local`) nascem sozinhos, salvo com `local_names_off`; sem ele, nenhum por omissão: ver
  «Nomes locais de outro nó» em [dns.md](dns.md). Só diz respeito a quem recebe e nunca se envia;
- a validade dos serviços que oferece (`offerExpiresAt`).

O emparelhamento em si não tem prazo: cada sessão (serviços, controle remoto, ecrã externo)
tem o seu. A migração `20261227051000_mesh_validity_per_session` passou os prazos antigos para
as sessões. O campo `expiresAt` continua no protocolo e é respeitado se um Bindnet antigo o
enviar: vale o menor dos dois (`effectiveExpiresAt`) e depois disso conta como `expired`.

Cada lado diz também **por que meios** aceita cada sessão (rede local, USB, Bluetooth,
internet direta, Pangolin): ver «Meios de cada sessão» em [remote-control.md](remote-control.md).
O que aceita para os serviços vai no `status` (`offerMedia`); a internet direta só se anuncia
a quem a conhece (cabeçalho `X-Bindnet-Media: p2p`, ou o app). A rota `GET
/api/mesh/pairing/{id}/agent` apresenta os dois agentes para a internet direta; `/services`, no mesmo endereço, faz o mesmo para
os serviços entre computadores.

A direção resulta das duas escolhas: só saída (o outro usa os meus), só
entrada (eu uso os dele) ou bidirecional. Nas rotas (`/discover/routes`) não há
trânsito: a um par, cada nó só anuncia os seus próprios nomes oferecidos. O que
é de terceiros só passa pela [repartilha](#repartilha-abc), que o dono autoriza.

## Criptografia

- Chave partilhada = `sha256("bindnet-pairing-v1:" + ECDH X25519)`.
- Pedidos entre nós (aceitação, revogação, estado, `/discover/routes`)
  levam `X-Bindnet-Pairing-Id`, `X-Bindnet-Timestamp` e
  `X-Bindnet-Signature` = HMAC-SHA256 de `método\ncaminho\nts\nsha256(corpo)`
  (janela de 5 minutos; o caminho é sempre o canónico, mesmo via gateway).
- **Código de verificação** de 6 dígitos, com compromisso antes da revelação (`signing/agreement.go`). Quem
  pede manda no pedido só o resumo do seu número aleatório; quem aceita manda o seu número; só então o primeiro
  mostra o dele, e quem aceitou confere-o com o compromisso (se não bater, o pedido é anulado). O código sai do
  identificador e, dos dois lados, chave pública, fingerprint, CA e número: um intermediário tem de escolher as
  suas chaves antes de o saber e fica com uma hipótese num milhão. O pedido inicial não é autenticado: as duas
  pessoas comparam o código (por outro meio) e **confirmam, cada uma no seu lado**, em 10 minutos; só então o
  emparelhamento fica ativo. Um nó que não saiba este protocolo é recusado. O celular com QR não compara código
  (o segredo do QR prova os dois lados); sem QR, revela o seu número em `POST .../{id}/reveal`.
- **Janela do código**, igual no painel, nas janelas do Linux e do Windows, na página local e no app: mostra os dois nós e quem já confirmou.
  Fica aberta até ao fim e diz «ligado», «recusado» ou «terminado» (por este lado) ou «não ficou confirmado» (recusa do outro ou prazo). Fechada
  sem responder, não volta a abrir sozinha: o pedido continua na lista. O app não mostra o prazo nem o ecrã final.
  Os botões esperam 0,8 s quando aparecem e 1,5 s depois de confirmar: um duplo clique em «É igual» não termina o emparelhamento. No painel só há
  uma destas janelas de cada vez.
- **Token preso à ligação** (`X-Bindnet-Bound`, entre computadores): `<id>.<HMAC-SHA256(chave,
  "bound-token-v1\n<id>\n<sha256 do certificado de quem liga, em DER>")>`. Quem liga mostra no TLS um
  certificado seu, feito a cada arranque; copiado para outra ligação, o token dá 401.
- **Token fixo** (`X-Bindnet-Pairing: <id>.<mac>`): só para os celulares, até mostrarem uma vez que sabem
  usar o outro, e para computadores antigos na rede local. Um computador novo nunca o aceita de outro
  novo, nem de nenhum computador pelo gateway.

## Transporte entre computadores

Depois de emparelhados, tudo o que vai de um computador a outro (serviços, ficheiros, avisos, pastas, SSH)
segue em **TLS 1.3 de ponta a ponta**, conferido com a CA que o par entregou, em qualquer meio. Em claro só
fica o que vem antes das chaves: o pedido inicial, a identidade e a recusa.

- **Caminho.** O nginx deste computador entrega ao backend (`/_bindnet_direct/<id>`, com `X-Bindnet-Edge`,
  que só vale aqui dentro); o backend escolhe o meio (rede local, internet direta, gateway), reaproveita a
  ligação se já a tiver e fala com o canal direto do par (`mesh-direct.bindnet.internal`). Sem a CA do par
  não há túnel. Código em `internal/pairing/ways` e `internal/pairing/sealed`.
- **Pelo gateway.** `GET /_bindnet/pairing/<id>/sealed` (assinado, `Upgrade: bindnet-sealed`) passa a ser um
  fio de bytes, e o TLS dos dois nós vai por dentro. Quem recebe regista a porta de onde o fio chega ao seu
  nginx: esses pedidos contam sempre como `gateway`, digam o que disserem. Até 64 fios por nó; revogar corta-os.
- **Saber se o par é novo.** `GET /_bindnet/sealed` responde 204, por dentro do TLS já conferido. Provado uma
  vez, nada mais fraco se volta a aceitar até o backend recomeçar.
- **Par antigo.** Na rede local funciona como antes, com o TLS conferido. Pelo gateway os serviços, os
  ficheiros, as pastas e o SSH **não seguem**, e diz-se porquê: o servidor do Pangolin leria tudo. Só os avisos
  assinados do emparelhamento continuam por lá. Um par antigo que peça pelo gateway a um novo é recusado.
- **Sem sessões retomadas nem 0-RTT**: nada do que se gravou se pode repetir. O aperto de mão paga-se ao
  abrir a ligação, não em cada pedido.

### Nós que só se alcançam num sentido

Um nó pode chegar ao outro sem que o outro chegue a ele: está atrás do NAT de um telemóvel, ou noutra rede e
sem gateway. Abre ele todas as ligações (`pairing/behind`); quem as recebe guarda-as (`pairing/reverse`).

- **Anúncio** (`GET /_bindnet/pairing/announce`, só de IP privados). Mostra o nó na busca do que está acima
  dele. Não prova nada: serve só os passos do emparelhamento, há 16 lugares (2 por endereço), outro endereço
  não tira o lugar a quem lá está, e acaba se já houver emparelhamento. Exige a localização ligada. Só o
  Windows procura acima (`/network/upstream-peers`).
- **Resposta a um pedido** (`/<id>/announce`). Quem pediu abre-a pelo canal do pedido, também pelo gateway;
  por ela vêm a aceitação e a confirmação. Só fala desse pedido, e com chave já trocada vai assinada.
- **Em espera** (`/<id>/reverse`, assinado, por dentro do TLS de quem recebe). Três por par ativo, abertas pelo
  melhor caminho; usar uma não custa voltas a mais, e abre-se logo outra. As do gateway renovam-se de 5 em 5
  minutos, para passar à internet direta quando ela servir. Cada pedido leva o token e conta pelo meio por
  onde a ligação se abriu; retirar um serviço ou revogar corta-as.
- **Rede local primeiro.** Enquanto o par usa ligações destas pela rede local, experimenta à parte, de 10 em 10
  segundos, os endereços diretos (com o TLS conferido); respondendo, passam à frente e as em espera fecham-se.
  Um endereço público conta como `gateway`, nunca como rede local.
- **Por onde entram.** Estes fios, e os do gateway, ligam à porta 8534 do nginx, onde só há o canal direto.
- **Quando se abrem.** Se o par vê este nó com um endereço que não é dele (`seen`), ou se este não tem gateway,
  o par tem, e há um minuto que não liga para cá sozinho (acabado de arrancar, e chegando ao par pela rede local, espera
  esse minuto).

### Emparelhar pelo «Endereço P2P» (`pairing/meet`, `pairing/punch`)

Dois Bindnets sem gateway emparelham colando em «Por endereço» o `ip:porta` público que o outro mostra. Um só
socket UDP por nó pergunta ao STUN por onde o veem, bate à porta do outro e leva o QUIC: com sockets diferentes
o NAT dava portas diferentes e o endereço mostrado não servia.

- **Procura.** `POST /api/mesh/pairings` com um destes endereços responde `202 {"meeting": …}`; o painel segue-a em
  `GET /api/mesh/meetings/{id}` e desiste com `DELETE`. Dura 5 minutos. Se o NAT do outro só deixa entrar quem ele
  procura (o normal), os dois têm de colar; pedindo os dois, segue um só pedido.
- **O que passa.** Antes de emparelhar, só os passos do emparelhamento, com o código de confirmação de sempre; o
  certificado do QUIC não prova ninguém. Emparelhados, a ligação só se usa depois de o TLS dos dois nós, por
  dentro, provar quem lá está; cada fio (`/<id>/sealed`) vai assinado, entra pela 8534 e conta como `p2p`.
  Também apresenta os agentes (`/agent`, `/services`), que assim dispensam o gateway, se o dono aceita `p2p` nessa
  sessão; se o controlo ou o ecrã só aceitam o gateway, `/agent` não vai por aqui.
- **Ordem.** Rede local, internet direta, gateway. A ligação do agente e esta são o mesmo meio. Se esta não
  abrir, fica 30 s para o fim, em vez de cada pedido esperar por ela.
- **Voltar a ligar.** `panel_config.pairing_direct_links` guarda a porta local e o endereço de cada par. Depois de
  cair, os dois batem à porta um do outro. O endereço de um par revogado só se esquece depois de ele o saber. Se um
  endereço mudou, procura-se pelo ID, com a opção ligada nos dois ([find-by-id.md](find-by-id.md), «Voltar a encontrar um par»).
- **Quem está exposto.** Com o STUN vazio («Internet direta» desligada) não há socket. Um desconhecido só é
  atendido com o endereço à vista (90 s) ou durante uma procura: 8 ligações por provar, 2 por IP, 20 por minuto,
  6 pedidos ao mesmo tempo, apresentação até 4 KB em 5 s. Antes disso, quem
  não é esperado nem tem o endereço à vista é recusado sem se gastar memória; as ligações por apresentar são no
  máximo 8 (3 por IP) e 10 por segundo, com contas à parte para quem se espera, e todos provam primeiro o endereço. Uma batida e a resposta têm o mesmo tamanho.
- **NAT simétrico** (comum em operadoras) contra um NAT restrito: resulta quando o outro é estável e as portas andam
  por um bloco, pela varredura ([find-by-id.md](find-by-id.md)). **Não resulta** com dois simétricos, nem sem UDP. Um Bindnet em Docker atrás de um router que não deita fora o que não conhece tem de colar primeiro.

Ensaios: `behind/nat` (dois nós, internet em memória) e `punch/nat/run.sh` (NAT do Linux num contentor sem rede).

### O telefone pelo «Endereço P2P» (`meet/phones`, `bindnet-remote/p2p/src/phone`)

O app liga-se ao computador pelo mesmo `bindnet-meet/1`, apresentando-se com `phone: true`; só pede, nunca recebe.
O endereço vai no QR (`p=`) ou cola-se em «Por endereço»; o app nunca o mostra.

- **Antes de emparelhar.** Um desconhecido só é atendido com o QR à mostra ou o endereço à vista. O painel e as
  janelas dão sinal de 30 em 30 s (`POST /api/mesh/mobile-invite/shown`) e fecham (`DELETE /api/mesh/mobile-invite`);
  sem sinal, fecha ao fim de 90 s. O pedido do telefone também a fecha.
- **Já emparelhado.** Só se responde a batidas assinadas com a chave do emparelhamento
  (`HMAC(segredo, "bindnet-phone-knock-v1")`, com a hora, janela de 2 minutos, cada uma uma só vez); ao resto,
  silêncio. Vale para quem pediu com o QR à mostra ou já veio por aqui, com `p2p` aceite, e acaba com o emparelhamento.
- **O que passa.** Passos do emparelhamento e `/<id>/accept` em claro dentro do QUIC; depois, cada ligação sobe por
  `/<id>/sealed` (assinado) até à 8534, com o TLS da CA do computador por dentro, e conta como `p2p`.
- **Voltar de outra rede.** O computador manda, de 5 em 5 s, uma batida sem resposta esperada ao último endereço de
  cada telefone sem ligação, para o NAT o deixar voltar. Com NAT restrito, de um endereço novo o telefone só entra
  pelo QR ou pelo gateway, ou se o dono colar no computador o endereço do telefone em «Por endereço» (os dois batem).
- **Do lado do telefone.** A porta local da ligação pede um segredo ao acaso, para outro app não se servir dela.
- **Não vai por aqui:** controlo remoto e ecrã (continuam pelos meios anteriores).

Ensaios: `meet/phones` e `meet/phones/e2e` (a biblioteca do telefone contra o backend, com `BINDNET_PHONE_PROBE`
a apontar para o exemplo `phone_probe` e uma base descartável).

### Recusa assinada (`X-Bindnet-Final`)

Uma recusa que não vale a pena repetir por outro caminho traz
`v1.<instante unix>.<HMAC-SHA256(chave, partes unidas por "\n")>`, com as partes `final-refusal-v1`, código HTTP,
id do emparelhamento, instante, `X-Bindnet-Challenge` do pedido e `X-Bindnet-Signature` do pedido (vazia se
não houver). O desafio são 16 bytes ao acaso, em hexadecimal, novos em cada pedido.

Quem pede confere a prova e que o instante está a menos de 5 minutos; se falhar, a recusa conta como erro
passageiro. A quem não manda desafio (app Android atual, nó antigo) responde-se como antes, só com o id. O
app passa ao formato novo enviando o desafio e trocando a comparação com o id por esta conta.

## Aplicação

- **dns-provider**: só consulta pares ativos que lhe oferecem serviços,
  com pedidos assinados; `/discover/routes` responde 401 sem assinatura
  válida e devolve só os nomes próprios oferecidos a esse par; só aceita
  rotas de distância 0 cujo dono é o próprio par e cobertas pela oferta
  dele. Canal com fingerprint diferente do emparelhado é rejeitado.
- **Túnel local** (`meshtunnel`): só há túnel para donos com emparelhamento
  ativo que me oferecem serviços, e só para os nomes oferecidos. O nginx
  entrega ao backend, que leva o pedido (ver
  [Transporte entre computadores](#transporte-entre-computadores)).
- **Sites expostos e gateway**: cada site `bindnet-expose-*` e o gateway
  Pangolin passam por `auth_request` em
  `GET /api/mesh/pairing/authorize`, que só deixa passar um token válido e
  vivo cujo emparelhamento me oferece o nome pedido. Vale também na LAN e
  no hotspot deste nó; só os IPs do próprio computador passam sem token
  (e nunca pelo gateway). Decisões ficam em cache 10s; os sites expostos
  antigos são re-renderizados no arranque e a cada 5 minutos.

## Pastas

Cada pasta partilhada é um acordo próprio, preso ao emparelhamento: acaba com ele e segue o modo da malha e os
meios aceites. Rotas `POST /api/mesh/pairing/{id}/folders` e `GET /api/mesh/pairing/{id}/folder/{share}`, as
duas assinadas. Ver [folders.md](folders.md).

## Permissões por item

O que o acordo com um nó o deixa fazer, numa árvore. Fonte única: `services/bindnet-backend/internal/permissions`
(`catalog.go`); painel, programa e app desenham o que o servidor lhes dá, sem conhecer as chaves.

| Grupo | Item | Por omissão |
|---|---|---|
| Ficheiros | Receber ficheiros; receber na área de transferência; ver os partilhados aqui | ligado |
| Pastas e unidades | Oferecer-me pastas (fechado, também não entram unidades) | ligado |
| → Pens e discos externos | Partilhar os daqui ao ligá-los (decidir em cada unidade, nunca, só ver, ver e alterar) | decidir |
| → Pens e discos externos | Montar aqui os dele (só computadores) | ligado |
| Controle e ecrã | Pedir controle; pedir ecrã externo | ligado |
| Este computador (só celulares) | Gerir o hotspot; ligar «Encontrar pelo ID» | desligado |

- Cada nó decide sobre si: não se negoceia nem se envia. Impõe-se em quem recebe o pedido, que responde 403.
- Um **grupo desligado fecha tudo** o que tem dentro. Com a base de dados a falhar, recusa-se.
- Fechar «Pedir controle» ou «Oferecer-me pastas» não acaba com o que já está acordado: isso encerra-se à parte. Fechar
  as unidades retira logo as que cá estão.
- Tabela `mesh_permissions` (`choices`, só o que difere da omissão). Os dois itens do celular continuam nas tabelas
  `mesh_mobile_hotspot` e `mesh_mobile_find_by_id`, que os cartões próprios também mudam.
- `GET/PUT /api/mesh/pairings/{id}/permissions` (sessão, com auditoria; `{"values":{"drives.share":"read"}}`, tudo ou
  nada). `GET /api/mesh/pairing/{id}/permissions`, assinado: o celular lê o que pode fazer, sem o poder mudar.
- Dentro do controle (rato, teclado e som em separado) ainda não há permissões por item: é o agente que as teria de impor.

## Painel

- Página Servidores: caixa de pedidos recebidos (rever e aceitar, recusar)
  e um cartão por emparelhamento com o estado real (pedido enviado/recebido,
  emparelhado, sem contacto, expirado, recusado, cancelado, revogado por mim
  ou pelo outro).
- Um pedido novo (enviado ou recebido) do mesmo Bindnet apaga os registos
  antigos dele que já não valem (pendentes, recusados, cancelados,
  revogados), para não aparecer duas vezes na lista; e ao ficar ativo um
  emparelhamento, apagam-se os restos inativos do mesmo Bindnet. O
  emparelhamento ativo nunca é tocado. Num registo terminado, o detalhe
  oferece «Pedir emparelhamento novamente» (usa todos os canais conhecidos) e
  «Remover registo».
- Aba Serviços de um Bindnet emparelhado (ativo): «A receber» (o que o outro
  oferece, com «Abrir») e «A partilhar» (o que eu ofereço) com «Adicionar
  serviços», que abre a escolha dos meus serviços expostos (com «Marcar
  todos»). `PUT /api/mesh/pairings/{id}/offer` (`{"services": [...]}`) troca a
  oferta do emparelhamento ativo; o outro lado lê-a na próxima sincronização
  (`status` assinado), sem novo pedido.
- Localização (`DISCOVER_VISIBLE`, interruptor na página Bindnets, padrão
  ligada, vale na hora): desligada, a busca na rede de outros Bindnets não
  encontra este servidor e `/discover/info` responde 404 a quem não assinar o
  pedido com um emparelhamento ativo (com ou sem `?scan=1`, pela rede ou pelo
  gateway). Os pedidos de emparelhamento não anunciam os seus endereços de rede,
  por isso só se emparelha com ele se o outro Bindnet indicar o endereço à mão
  (essa via usa a API de emparelhamento, não `/discover/info`). Os vizinhos já
  emparelhados assinam e não são afetados. `GET /api/mesh/pairing/identity`, da
  API de emparelhamento, continua a responder, só com o fingerprint (sem o nome). A resposta ao pedido
  (`POST .../inbox`) também vai sem o nome: até à aceitação, quem pede vê o
  endereço que escreveu; o nome chega na aceitação.
- Botão "+": pedir emparelhamento à mão ou a partir da busca (servidores
  com emparelhamento aberto aparecem marcados).
- Detalhe do servidor: cartão Emparelhamento com direção, serviços de cada
  lado, validades, código de verificação, canais, último contacto e as
  ações (aceitar, recusar, cancelar, revogar, remover registo).

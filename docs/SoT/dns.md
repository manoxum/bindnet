# Serviço `dns-provider` (servidor DNS split-horizon próprio — `services/bindnet-worker/dns/`)

Não usa mais CoreDNS/Corefile — é um binário Go próprio (`miekg/dns`),
pelo mesmo motivo que a gestão de certificados saiu do cert-proxy: o
CoreDNS/`template` plugin não tem como implementar split-horizon **por
IP de bind** nem alocação persistente de IP por hostname sem plugins
customizados fora da imagem oficial.

Regras:

- Os nomes `bindnet.local.com`, `admin.bindnet.local.com` e `nginx.local.com`
  pertencem sempre ao nó local, antes das rotas de peers
  e independentemente dos TLDs do operador. Usam as mesmas views locais.
  O arranque configura as rotas do resolved pelo worker, sem reiniciar DNS
  ou hotspot (ver [edge-and-ca-page.md](edge-and-ca-page.md)).

- `DNS_LOCAL_TLDS` define os TLDs tratados como locais (padrão
  só o domínio base, p.ex. `local.com`: o primeiro deploy já resolve a zona
  local `local.com`, onde ficam `admin.bindnet.local.com` (painel),
  `bindnet.local.com` (portal), `nginx.local.com` (gestão do nginx) e os
  subdomínios das aplicações integradas). Cada entrada pode ser um TLD simples
  (`local`) ou um **sufixo com vários labels tratado como TLD local**
  (`local.com`, `a.b.local`): qualquer nome que termine nesse sufixo,
  em qualquer profundidade (`app.local.com`, `x.y.z.local.com`),
  resolve como zona local. Prefixos `*.`/`**.`/`.` e ponto final são
  descartados na normalização (`**.a.b.local` declara o mesmo sufixo
  que `a.b.local`). Cada label é validado (`[a-z0-9-]`, sem começar ou
  terminar com `-`); entrada inválida é erro fatal. Duplicatas são
  ignoradas silenciosamente. Um sufixo declarado em `DNS_LOCAL_TLDS`
  tem precedência sobre o fallback NXDOMAIN de nomes desconhecidos
  dentro de uma raiz ampla de `DOMAINS`. O painel
  (`PATCH /api/dns/config`) valida `DNS_LOCAL_TLDS` e `DOMAINS` com
  estas mesmas regras e rejeita valores inválidos com `400` antes de
  gravar na tabela `dns_config` — sem isso, um valor inválido salvo pelo
  painel deixava o `dns-provider` em loop de restart e derrubava toda a
  resolução local.
  No painel, cada TLD pode usar o modo **IP local automático** (a
  estratégia split-horizon descrita abaixo) ou **IP estático**: neste
  último, todos os nomes sob o sufixo respondem o mesmo IPv4 em qualquer
  view. Um IP configurado numa zona DNS específica é mais específico e
  tem precedência sobre o IP estático do TLD. Entre TLDs sobrepostos, o
  sufixo mais específico sempre vence, mesmo quando estiver no modo
  automático; somente se ele não corresponder é que um TLD pai pode ser
  considerado.
- `DOMAINS` define as zonas que participam do **discover mode**. Valores
  com um label (ex.: `bnet`, `dev`, `discover`) são raízes amplas da
  malha: nomes dentro delas só resolvem se forem locais via
  `server_name`/rota própria ou aprendidos de outro Bindnet. Valores
  com mais de um label (ex.: `costa.bnet`, `*.costa.bnet`) são zonas
  concretas deste nó: a zona inteira é anunciada como local e
  subdomínios como `app.costa.bnet` resolvem localmente. `DOMAINS`
  vazio desliga o discover mode.
- `server_name` declarados no nginx-ui são tratados como anúncios de
  serviços locais deste nó. O `dns-provider` descobre esses nomes a
  partir do volume `nginx_config` montado somente leitura. Nomes exatos
  (ex.: `app.costa.dev`) anunciam só aquele host; wildcards (ex.:
  `*.costa.dev`) anunciam uma zona inteira. Entradas `_`, regex e
  variáveis do Nginx são ignoradas.
- Quando a consulta é para um nome de `DOMAINS` que este nó possui
  localmente (por zona concreta em `DOMAINS`, por `server_name` ou por
  outra fonte local equivalente),
  a resposta segue a mesma resolução local split-horizon dos TLDs de
  `DNS_LOCAL_TLDS`: host recebe loopback persistente (no Windows, sempre
  `127.0.0.1`: os outros `127.x.y.z` demoravam a ligar), containers
  recebem o gateway Docker em que a consulta chegou e clientes do
  hotspot recebem `HOTSPOT_GATEWAY`.
- Quando a consulta é para um nome de `DOMAINS` pertencente a outro
  servidor descoberto, o Bindnet funciona como um **roteador de
  descoberta**: o nó local responde encaminhando (proxy real da
  consulta, não uma resposta fixa) para o próximo salto conhecido, não
  necessariamente para o servidor final. Exemplo: se a topologia é
  `A <-> B <-> C <-> D`, com `DOMAINS=a.dev`, `DOMAINS=b.dev`,
  `DOMAINS=c.dev` e `DOMAINS=d.dev`, então:
  - no servidor A, uma consulta para `b.dev` é encaminhada para B,
    porque B é o dono direto desse domínio;
  - no servidor A, consultas para `c.dev` ou `d.dev` também são
    encaminhadas para B, porque B é o próximo salto conhecido para
    alcançar C ou D;
  - no servidor B, `c.dev` segue para C e `d.dev` também segue para C,
    que então entrega a D.
- **Como os nós se conhecem**: não existe mais entrada automática por
  multicast/broadcast. O operador precisa clicar em "Fazer busca" no
  painel para varrer a LAN naquele momento, selecionar o peer
  encontrado e pedir emparelhamento. A busca manual grava apenas candidatos
  em `discover_peers`; a malha efetiva são exclusivamente os
  emparelhamentos ativos (`mesh_pairings`, ver [pairing.md](pairing.md)):
  o outro lado tem de aceitar, cada lado escolhe o que oferece e por quanto
  tempo, e qualquer um revoga. `discover_configured_peers` deixou de dar
  acesso à malha.
- **Identidade de um servidor é o fingerprint, não o IP**: o mesmo nó
  pode responder à busca em vários endereços (LAN, hotspot próprio,
  outra placa). `discover_peers` guarda uma linha por endereço, mas
  `GET /api/dns/peers` e `POST /api/dns/peers/search` devolvem um item
  por fingerprint (`address` principal + `addresses` com todos), e
  descartam o próprio nó (fingerprint local). Peers sem fingerprint
  ficam um por endereço. O nome (`DISCOVER_NODE_NAME`) nunca junta
  servidores: dois fingerprints com o mesmo nome são dois servidores, e
  o painel avisa. Um servidor já vinculado (por algum IP ou pelo
  fingerprint) só continua na busca se tiver IPs que ainda não são
  canais; esses podem ser acrescentados como canais extra (ver abaixo). Na
  lista de servidores, peers diretos configurados com o mesmo
  fingerprint aparecem como um só nó, e desvinculá-lo remove todos os
  seus endereços.
- **Vários canais por peer**: um vizinho tem um registro por endereço
  (LAN, hotspot dele, outra placa). Ao adicionar um servidor encontrado
  na busca, **todos** os seus IPs são registados como canais — o operador
  não escolhe um. A cada ciclo o `dns-provider` consulta todos
  (`/discover/info` + `/discover/routes`, em paralelo) e agrupa-os pelo
  fingerprint (um canal que deixa de responder continua no grupo pelo
  fingerprint já conhecido). O canal principal (por onde aprende as rotas)
  é o atual enquanto responder; senão o de menor latência. Cada rota
  guarda **todos** os canais por ordem (`NextHops`: principal, os que
  responderam, os que falharam por último). Ao encaminhar, por exemplo,
  `app1.ahmed.bnet`, o DNS tenta os canais por essa ordem (2s cada) e
  passa ao seguinte quando um não responde; o canal que falhou vai para o
  fim da fila durante 30s, para as consultas seguintes irem logo para um
  canal vivo. `NextHops` só existe em memória (a tabela persistida guarda
  o `next_hop` principal) e é refeito no primeiro ciclo após reiniciar. O
  painel acrescenta os IPs que faltam a um servidor já vinculado
  ("Adicionar canais") e mostra o "Canal em uso" na visão geral do nó.
- **Exposição de serviços na malha** (`mesh_exposures`, pacote
  `services/bindnet-backend/internal/exposure`): na aba Serviços do nó local, o
  operador escolhe um serviço do nginx-ui e um nome; o serviço passa a
  responder como `<nome>.<zona da malha>` (zona = entrada de `DOMAINS`
  com ponto, ex.: `tomatos.xcosta.bnet.com`). Não há mudança de DNS: a
  zona já resolve para este nó e já é anunciada aos vizinhos. O backend
  emite um certificado da CA local para o nome, grava o site
  `bindnet-expose-<nome>` (portas 80 e 443) que devolve o pedido ao
  próprio nginx com o `Host` do serviço original (HTTPS se o site original
  tem TLS, para não cair no redirecionamento 80→443) e recarrega o nginx
  via `/edge/activate` (`nginx -t` antes); se o nginx recusar, o site e o
  registro são desfeitos. Nomes já atendidos por outro site são recusados.
  O `dns-provider` relê `mesh_exposures` a cada ciclo de poll (15s) e
  anuncia cada nome exposto aos vizinhos como rota própria (distância 0),
  além da zona; por isso o serviço aparece na aba Serviços desse nó nos
  Bindnets remotos (e em `/discover/info`). Antes só a zona era anunciada.
  Serviços do tipo zona (`server_name *.flowcore.local.com`) também podem
  ser expostos: a exposição atende `nome.zona` e `*.nome.zona` (certificado
  com os dois nomes) e leva cada subdomínio ao mesmo subdomínio do serviço
  (`app.flowcore.xcosta.bnet.com` → `app.flowcore.local.com`), via
  `server_name` regex com captura. O nginx-ui ativa sites com symlinks
  absolutos (`/etc/nginx/sites-available/...`) que ficam partidos na
  montagem do backend (`/nginx-config`); a leitura dos sites traduz esse
  alvo para a montagem (`internal/nginxconf`) e ignora links partidos.
- **Exposição automática** (`MESH_AUTO_EXPOSE` em `dns_config`): ligada,
  cada serviço sob um TLD local (`DNS_LOCAL_TLDS`, o mais específico) é
  exposto como `<subdomínio>.<primeira zona da malha>`
  (`admin.drcae.local.com` → `admin.drcae.xcosta.bnet.com`). O backend
  reconcilia ao ligar/desligar e a cada minuto quando os sites, `DOMAINS`
  ou os TLDs mudam; desligar remove só as exposições automáticas. Painel,
  nginx-ui nunca são expostos automaticamente.
- **Serviços locais só para alguns acordos** (`offer_local` em `mesh_pairings`): com a exposição automática desligada, basta um
  acordo ativo e dentro do prazo que os receba para o backend criar as mesmas exposições com `source = 'local'`. Quem não tem
  `offer_local` não as vê nem as usa, mesmo com «todos» ou com um nome de cima oferecido; também não saem em `/discover/info`.
  O último acordo que as queira, ao acabar, retira-as (logo na mudança, ou no ciclo de um minuto quando expira). O
  `dns-provider` já não lê os sites `bindnet-expose-*`: esses nomes vêm só do Postgres. O outro computador usa
  `<subdomínio>.<zona da malha>`, não `*.local.com`, que é a zona local de cada um, salvo o seguinte.
- **Nomes locais de outro nó** (`local_names` em `mesh_pairings`, `internal/meshtunnel/tunnels/alias.go`): os serviços
  de quem partilha «todos os meus serviços locais» (`offerLocal` no `status`), e os que quem recebe escolher, abrem também como `<subdomínio>.local.com` (`loja.ana.bnet.com` como `loja.local.com`), **também
  quando o domínio base deste computador é outro** (`domain.Shared`, fixo: se viesse do outro nó, ele podia pedir nomes de um site da
  Internet). `bindnet`, `admin.bindnet` e `nginx.local.com` ficam sempre reservados. No Linux, quem não tem `local.com`
  como seu encaminha para o `dns-provider` só cada um destes nomes (`SHARED_NAMES`, lido dos sites `bindnet-tunnel-*`), nunca o domínio
  inteiro. O registo do backend diz, só com números, quantos nasceram e porque faltam os outros («nomes *.local.com: …»). O
  backend cria um túnel com esse nome (site, certificado da CA deste computador, linha em `mesh_tunnels`), e o pedido segue
  para o dono com o nome da malha. O nome tira-se da **zona do nó** (`zones.Scope.NodeZone`: um rótulo abaixo da raiz da malha), e não do
  domínio do túnel, que pode ser o de um só serviço: `app.loja.ana.bnet.com` dá `app.loja.local.com`. Num nó com uma zona mais funda
  (`casa.ana.bnet.com`) o nome leva esse rótulo a mais. Quem não partilha tudo não acrescenta nenhum sozinho. Os automáticos desligam-se
  no cartão (`local_names_off`), e um escolhido ganha a um automático.
  - Não sai um nome igual, acima ou abaixo de um site, registo manual, zona local ou nome do painel deste computador, nem os
    que os sistemas procuram sozinhos (`wpad`, `admin`…), nem um igual em dois nós, mesmo com um deles desligado.
  - Para o navegador, estes sites são vizinhos dos `*.local.com` daqui. Por isso o painel recusa ordens vindas de outro site
    (`internal/auth/origin.go`), e os sites não deixam service worker, HSTS nem cookies para todo o domínio. Uma página
    pode ainda pôr cookies por JavaScript, e os outros sites locais têm de se proteger a si: por isso só nascem sozinhos os de quem
    partilha tudo, e desligam-se se não houver confiança.
  - Quem usa o hotspot deste computador chega a estes nomes, como aos outros túneis.
  - Um serviço cujo nome original não seja `*.local.com` abre com o equivalente ao da malha, e não com o original.
- **Túnel local para os Bindnets remotos** (`services/bindnet-backend/internal/meshtunnel`):
  os nomes de outro nó (`flowcore.ahmed.bnet.com`) não resolvem para o
  IP do servidor remoto, mas para um IP deste nó — loopback
  `127.x.y.z` na view host, o gateway na view container/hotspot, o IP da
  LAN na view peer — com TTL de 60s. O nginx local atende a zona remota
  e todos os subdomínios (`server_name` regex, ignorado pela descoberta
  de serviços locais) e reparte os pedidos em roda pelos canais desse nó
  (`upstream` com todos os IPs de `discover_routes.next_hops`, portas 80 e
  443); um canal que falha sai da roda por 30s e o pedido passa ao
  seguinte (`proxy_next_upstream`). O TLS termina aqui com a CA deste nó
  (certificado com `nome` + `*.nome` de cada nome anunciado que o site
  cobre — a zona e as exposições dentro dela, como
  `*.flowcore.ahmed.bnet.com`; o certificado chama-se
  `<zona>-<hash dos nomes>`, para sair um novo quando a cobertura muda),
  por isso o browser não precisa de
  confiar na CA do nó remoto; o salto até ao nó remoto é HTTPS com SNI
  = Host, sem verificar o certificado dele. O backend reconcilia a cada
  20s a partir de `discover_routes` (rotas `ok` de outros nós; um nome
  dentro de outra zona remota é coberto pelo site dela). Como a CA deste
  nó é confiada pelo browser, só ganham túnel nomes **estritamente abaixo
  de uma raiz da malha** (o pai de cada zona concreta de `DOMAINS`, ex.
  `bnet.com` para `xcosta.bnet.com`, ou uma raiz larga declarada sem
  ponto, ex. `bnet`) e fora das zonas deste nó, dos TLDs locais e dos
  nomes do nginx local — um vizinho que anuncie `google.com` ou
  `local.com` nunca obtém certificado. O backend grava `bindnet-tunnel-<zona>` no nginx, ativa (`nginx -t` +
  reload) e só depois escreve `mesh_tunnels`. O `dns-provider` relê
  `mesh_tunnels` a cada ciclo de poll e só responde com IP local para
  zonas que lá estejam; as outras continuam a ser encaminhadas pela malha
  como antes. Um nó intermédio com túnel serve de túnel para o salto
  seguinte. `GET /api/mesh/tunnels` lista os túneis ativos.
- **Nomes remotos no Windows nativo** (`services/bindnet-desktop/internal/winserver/names`): o
  Windows não pergunta ao DNS do Bindnet por si. O serviço `BindnetNames`, que corre como SYSTEM
  porque só assim se criam regras, lê `mesh_tunnels` de 10 em 10 s e cria uma regra NRPT por zona
  (`zona` e `.zona`, servidor `127.0.0.1`, comentário `bindnet`; nas outras regras não mexe). Valida
  de novo cada nome: recusa `.`, sufixos públicos, domínios registáveis, os nomes locais, o domínio
  base e tudo o que não esteja abaixo de uma raiz de `DOMAINS`, exceto os `<nome>.local.com` de outros nós: uma regra por nome,
  nunca `local.com` inteiro, que é um domínio público; no máximo 100 zonas. As regras saem
  quando o Bindnet para e na desinstalação. Risco aceite: com a raiz `bnet.com`, um nó emparelhado
  pode anunciar um nome ainda não usado sob esse domínio público e este computador passa a
  resolvê-lo pelo Bindnet. Por experimentar num Windows verdadeiro.
- **Gateway reverso pelo Pangolin** (`meshtunnel/gateway*.go`,
  `pangolin/mesh_gateway.go`): no Overview do nó local o operador escolhe
  um recurso HTTP Pangolin gerido (sem SSO) como entrada pública deste
  Bindnet (`PUT /api/tunnels/accounts/{conta}/resources/{id}/mesh-gateway`,
  tabela `mesh_gateway`, linha única). O backend ativa primeiro o site
  `bindnet-mesh-gateway` (Host/SNI `mesh-gateway.bindnet.internal`,
  certificado da CA local) e só depois aponta o recurso para ele (troca de
  destino já existente: HTTPS no nginx local). Como o Pangolin troca o
  Host pelo domínio local do recurso, o nome pedido segue no cabeçalho
  `X-Bindnet-Host`; o site só encaminha (para `https://127.0.0.1`, com
  Host/SNI = esse nome) nomes concretos: os expostos na malha (com os
  subdomínios, se a exposição for de zona) e os `server_name` do nginx
  dentro das zonas de `DOMAINS`, fora dos TLDs locais — nunca um sufixo
  inteiro (um nome sem site cairia no `default_server`), o painel ou zonas
  de outros nós (421 para o resto). O mesmo site expõe `/_bindnet/discover/info|routes`
  (dns-provider em `10.91.0.1:DISCOVER_PORT`) e `/_bindnet/ca` (CA
  pública do backend). `DELETE /api/mesh/gateway` deixa de anunciar e
  remove o site, sem mexer no recurso.
  - O `dns-provider` relê `mesh_gateway` a cada ciclo e anuncia a URL em cada
    rota própria (`/discover/info` já não a publica; ver «ID do Bindnet» em pairing.md), (`ownerGateway`), que se propaga pela malha com a rota
    (`discover_routes.owner_gateway`): um nó a vários saltos conhece o
    gateway do dono. Gateways recebidos só valem como `https://nome[:porta]`
    de nome DNS público fora da malha e dos TLDs locais.
  - No túnel local (`mesh_tunnels.gateway`), o gateway do dono é o
    caminho de reserva: `error_page 502 504` leva o pedido ao gateway quando
    nenhum canal direto responde, ou é o único caminho quando não há canal
    IP (nó remoto). O salto é HTTPS verificado (certificado público, CAs do
    sistema), Host = gateway e `X-Bindnet-Host: $host`; o nome é resolvido
    em tempo de pedido (`resolver 127.0.0.11`), para um gateway sem DNS não
    partir o `nginx -t`.
  - Um peer pode ser configurado pela URL do gateway (`https://dominio`) em
    vez de `host:porta`: a descoberta passa a `https://dominio/_bindnet/discover/*`
    (timeout 15s) e o pedido leva `?from=<fingerprint>` para o split
    horizon (pelo gateway o IP do requisitante é sempre o do proxy). A URL
    é um canal do servidor como os IPs (mesmo fingerprint → mesmo nó), mas
    nunca recebe DNS (o encaminhamento UDP salta-a).
- Para peers fora da LAN, o operador adiciona manualmente endereços
  `host:porta` do `DISCOVER_PORT` ou a URL do gateway Pangolin do outro nó.
- A troca de rotas acontece só com pares de emparelhamento ativo (pedidos
  assinados; sem trânsito: cada nó anuncia a um par só os seus nomes
  oferecidos a esse par, ver [pairing.md](pairing.md)). Um serviço repartilhado
  por um par não tem rota: o backend cria-lhe só o túnel (`mesh_tunnels.via`), e
  um nome com túnel responde com IP local mesmo sem rota. O texto abaixo
  descreve o vetor de distância original: o `dns-provider` sobe endpoints HTTP
  próprios (`GET /discover/info` e `GET /discover/routes`, porta
  `DISCOVER_PORT`, padrão `8531`) e uma goroutine que consulta cada peer
  a cada 15 segundos, implementando um vetor de distância simples
  (estilo RIP):
  - cada nó anuncia, com distância 0, suas zonas concretas de
    `DOMAINS` e os nomes que ele mesmo possui localmente
    (`server_name` do nginx-ui) que também caem dentro de algum
    `DOMAINS` seu (chamado de "dono": `DISCOVER_NODE_NAME`, padrão o
    hostname do container);
  - ao aprender uma rota de um peer, a distância local é
    `distância_anunciada + 1`; rotas com distância acima de 16 saltos
    são descartadas (limite de segurança contra contagem-ao-infinito);
  - `DISCOVER_REMOTE_ROUTES=auto` permite aprender vizinhos remotos
    anunciados por um peer direto; `DISCOVER_REMOTE_ROUTES=manual`
    aceita apenas rotas próprias do peer direto (`distância anunciada =
    0`), exigindo que vizinhos remotos sejam adicionados explicitamente
    pelo painel;
  - o endpoint de descoberta nunca devolve a um peer uma rota que só
    existe porque foi aprendida dele mesmo (split-horizon, baseado no
    IP de origem da requisição HTTP) e um nó nunca aprende de volta uma
    rota para um domínio que ele mesmo possui;
  - uma rota existente só é substituída se vier do mesmo peer (refresh)
    ou se a nova distância for menor; se um peer parar de responder,
    as rotas aprendidas dele viram `state = "stale"` depois de ~3
    ciclos sem confirmação, mas nunca são apagadas automaticamente —
    ficam visíveis no painel até o peer voltar ou um operador remover
    manualmente.
  - a tabela (domínio anunciado, dono, próximo salto, distância,
    origem, estado, última vez vista) é persistida no Postgres
    (`discover_routes`) só para sobreviver a reinicializações e para o
    painel ler — a resolução de DNS em si nunca consulta o Postgres por
    consulta, só um snapshot em memória atualizado a cada ciclo. O
    painel (`GET /api/dns/routes`) apresenta essa tabela e permite
    remover manualmente uma rota parada (`DELETE
    /api/dns/routes/{domínio}`).
- Nomes dentro de `DOMAINS` que não forem locais nem conhecidos pela
  tabela de descoberta respondem **NXDOMAIN** — nunca são encaminhados
  ao DNS público (evitaria vazar um namespace que é interno da malha)
  nem viram silenciosamente o IP desta máquina.
- **Split-horizon por três "views", uma por IP de bind** — o processo
  abre um socket UDP:53 separado para cada IP abaixo; como cada view é
  um socket próprio, o dns-provider sabe de onde a consulta veio só
  pelo bind que a recebeu, sem precisar inspecionar o IP remoto do
  cliente:
  - `127.0.0.1` (**view host**): consultas do próprio host (o
    `resolved`/resolver do sistema aponta pra cá). Registros `A` para
    os TLDs locais resolvem para um **IP de loopback (127.x.y.z)
    exclusivo daquele hostname**, alocado na primeira consulta e
    persistido no Postgres (tabela `local_dns_records`, coluna
    `loopback_offset` vinda de uma sequence que começa em 2 — o offset
    1/`127.0.0.1` fica reservado) — o mesmo hostname sempre resolve
    para o mesmo IP entre reinícios. Um mapa em memória
    (hostname → offset, no máximo 50 mil nomes) fica na frente do Postgres
  e é **hidratado com todos os registros existentes na
    inicialização do serviço** (não espera cada hostname ser
    consultado de novo para voltar a estar em cache); cache miss vai
    ao Postgres, aloca se necessário, e grava de volta no mapa.
    Cada registro guarda sua origem: **manual**, quando foi cadastrado
    em “Zonas DNS locais”, ou **dinâmica**, quando nasceu de uma
    consulta sob um TLD local (inclusive qual TLD). Ao salvar alterações
    nos TLDs, os dinâmicos são invalidados e o cache é reconstruído;
    os manuais nunca são removidos por essa operação.
  - gateways Docker detectados automaticamente (**view container**):
    consultas vindas de containers Docker (que só alcançam o host por
    esses gateways). Registros `A` para os TLDs locais sempre respondem
    com o próprio gateway Docker em que a consulta chegou.
  - IPs declarados em `HOST_SOURCE_CIDR` (**view peer/LAN**):
    consultas encaminhadas por outros servidores Bindnet chegam pelo IP
    físico/LAN deste nó. Registros `A` para zonas locais respondem com
    esse próprio IP, para que o cliente remoto consiga alcançar o dono
    final do domínio.
  - `HOTSPOT_GATEWAY` (**view hotspot**): consultas vindas de clientes
    conectados ao hotspot Wi-Fi. Registros `A` para os TLDs locais
    sempre respondem com o próprio `HOTSPOT_GATEWAY`.
  - Em qualquer view, registros `AAAA`/`ANY` para os TLDs locais
    sempre respondem `NOERROR` sem dados (NODATA, com o SOA no authority; sem IPv6, sem split-horizon
    multi-tipo) e `SOA` responde um registro sintético mínimo — sem
    isso, resolvers que validam autoridade de zona antes de aceitar a
    resposta (ex.: `systemd-resolved`) tratam a zona inteira como
    quebrada, mesmo a resposta `A` estando correta.
- Para qualquer outro domínio (em qualquer view), a consulta é
  encaminhada para DNS público (`8.8.8.8`, `1.1.1.1`).
- Ao aplicar a configuração pelo painel, o worker mantém uma conexão
  dummy `bindnet-dns` (`bn-dns`) no NetworkManager com `127.0.0.1` como
  servidor e cada entrada de `DNS_LOCAL_TLDS`/`DOMAINS` como domínio
  route-only (`~sufixo`). Isso inclui sufixos com vários labels, como
  `~local.com`, para que o resolver do host envie a consulta ao socket
  da view host em vez do DNS público da ligação default. Para cada zona
  concreta de `DOMAINS` entra também a **raiz da malha** (o pai, se ainda
  tiver um ponto: `xcosta.bnet.com` → `~bnet.com`): sem ela, os nomes de
  outros Bindnets (`flowcore.ahmed.bnet.com`) não tinham rota e o
  `systemd-resolved` perguntava a todos os DNS com rota por omissão —
  inclusive o DNS do Wi-Fi quando este é o hotspot de outro nó, que
  responde com o IP dele (ex.: `192.168.15.1`) — em vez de passar pelo
  `dns-provider` local (túnel/encaminhamento). Um pai de um só rótulo
  (`costa.bnet` → `bnet`, `local.com` → `com`) nunca é acrescentado
  automaticamente.
- O processo **detecta** os gateways das bridges Docker existentes no
  host e lê `HOST_SOURCE_CIDR` (ou auto-detecta os IPs de LAN quando
  vazio), mas isso nunca bloqueia nem derruba o processo: o servidor
  HTTP de descoberta (`GET /discover/info`/`GET /discover/routes`,
  `DISCOVER_PORT`) e o poll de peers sobem incondicionalmente assim que
  Postgres/fingerprint estiverem prontos, sem depender de nenhuma
  interface de rede do host. Cada socket DNS UDP:53 que depende de um IP
  específico (gateway Docker, `HOST_SOURCE_CIDR`, `HOTSPOT_GATEWAY`) sobe
  em loop próprio e não-fatal: se o IP ainda não existir (até
  `COREDNS_WAIT_TIMEOUT`, padrão 90s por tentativa), só loga um aviso e
  tenta de novo a cada poucos segundos — nunca derruba o processo nem os
  demais sockets. Só o socket de `127.0.0.1:53` é síncrono/fatal (loopback
  sempre deveria existir; se falhar, é um problema diferente e
  genuinamente fatal). Isso evita que um `HOST_SOURCE_CIDR` desatualizado
  ou um gateway Docker ausente torne o nó inteiro "invisível" para busca
  de peers — antes, essa mesma espera derrubava o processo inteiro
  (`log.Fatalf`) antes do servidor de descoberta sequer subir.
- `dns-provider` não tem (nem deveria ter) `depends_on: hotspot` no
  `docker-compose.services.yml`: ele já sobe/funciona de forma
  independente do container `hotspot` existir ou estar rodando (ver
  espera assíncrona/não-fatal descrita acima) — a única leitura
  relacionada a hotspot é `HOTSPOT_GATEWAY` no Postgres (config
  estática, com fallback), nunca uma chamada ao container `hotspot`
  em si. `depends_on: hotspot: condition: service_started` (sem
  healthcheck) era só ordenação de criação de container no Compose,
  sem efeito funcional real, e foi removido para não sugerir um
  acoplamento que não existe no código.
- `dns-provider` roda com `network_mode: host` (precisa bindar IPs
  reais do host) e por isso **não enxerga a DNS interna do Docker**
  para resolver `postgres` pelo nome do serviço — fala com
  eles pelos IPs fixos atribuídos na rede `proxy`
  (`POSTGRES_HOST` aponta para esse IP fixo no
  `docker-compose.services.yml`, não para os nomes dos serviços).
- Para que **qualquer container de qualquer projeto** resolva os TLDs
  locais pela view container, o Docker daemon do host deve usar o
  gateway Docker do Bindnet como DNS upstream (sem isso, o `127.0.0.11`
  encaminha ao resolver do host e a consulta chega pela view host,
  `127.x.y.z`, inalcançável de dentro do container). O deploy faz isso
  sozinho: o serviço one-shot `docker-host-config`
  (`services/bindnet-docker-host-config/`, `docker-compose.services.yml`; roda
  `privileged` + `pid: host`):
  1. grava `"dns": ["10.91.0.1", "1.1.1.1"]` em `/etc/docker/daemon.json`
     (gateway fixo da rede `proxy`; `1.1.1.1` é fallback se o
     `dns-provider` estiver fora), com backup `daemon.json.bak.<data>`;
  2. se o daemon **em execução** ainda não usa o gateway (detectado pelo
     `resolv.conf` do próprio job), reinicia o Docker no host. Como isso
     derruba o job e o `docker compose up`, o restart é feito por uma
     unidade transitória do systemd (`bindnet-docker-dns-apply`, via
     `nsenter` no PID 1) que espera o Docker voltar e roda
     `docker compose --env-file <env> up -d` de novo para concluir o
     deploy (`journalctl -u bindnet-docker-dns-apply`). Nessa segunda
     passada `DOCKER_DNS_RESTART=false` evita laço de restarts.
  Em execuções seguintes é no-op. **A primeira execução derruba por
  ~1 min todos os containers do host** (todos voltam pela política de
  restart). Variáveis: `DOCKER_DNS_CONFIGURE=false` desliga tudo,
  `DOCKER_DNS_RESTART=false` só edita o `daemon.json` (avisa e não
  reinicia), `DOCKER_DNS_GATEWAY`, `DOCKER_DNS_FALLBACK`,
  `BINDNET_PROJECT_DIR` (padrão `$PWD` do `docker compose`). O script
  manual `sudo scripts/configure-docker-dns.sh` continua válido.
- **Confiança na CA local dentro dos containers** (mesmo job
  `docker-host-config`): o DNS certo faz `https://app.local.com` chegar ao
  nginx do Bindnet, mas o Node (`fetch`) ignora o repositório de CAs do
  sistema e falha com `unable to verify the first certificate`. Para que
  **todo container novo de qualquer projeto** confie na CA sem alterar
  nenhum compose, o job baixa a CA do backend (`GET /api/mesh/ca`, pública),
  instala em `/usr/local/lib/bindnet` (`ca.crt` + wrapper `bindnet-runc`,
  fonte em `services/bindnet-docker-host-config/bindnet-runc`) e registra o wrapper
  em `daemon.json` como `runtimes.bindnet-runc` + `default-runtime`. No
  `create` de cada container o wrapper ajusta o `config.json` OCI antes de
  chamar o `runc` real: monta a CA em `/etc/bindnet/ca.crt`, monta por cima
  de `/etc/ssl/certs/ca-certificates.crt` (se a imagem tiver) um bundle =
  bundle da própria imagem + CA (cache em `bundles/`), e define
  `NODE_EXTRA_CA_CERTS` (e `REQUESTS_CA_BUNDLE` quando o bundle foi
  montado) sem sobrescrever variáveis já definidas. Limites: (a) o Docker
  grava o runtime na criação do container, então **containers já existentes
  só passam a confiar na CA quando recriados**; (b) `docker exec` não herda
  as variáveis injetadas (o bundle montado vale, `NODE_EXTRA_CA_CERTS` não);
  (c) Java e imagens com CAs em outro caminho não são cobertos. Opt-out por
  container: variável `BINDNET_TRUST_CA=false`; global:
  `DOCKER_TRUST_CA=false`. O wrapper nunca impede um container de subir
  (qualquer erro cai no `runc` original) e o job só o registra depois de
  um autoteste no host (exige `python3`). Se o Docker não voltar do restart
  em 90s, o `daemon.json` anterior (backup) é restaurado.


Publicar um projeto em desenvolvimento cria um registo local dinâmico com o nome; parar apaga-o
([projects.md](projects.md)).

## Registo de consultas DNS (`services/bindnet-worker/dns/internal/querylog`, `services/bindnet-backend/internal/dnslog`)

- Página **DNS e conteúdo → Consultas DNS**. **Desligado por omissão**
  (`dns_query_log_config.enabled`, migração `20261222192000_dns_query_log`),
  porque guarda dados de navegação dos clientes. O `dns-provider` relê a
  configuração a cada 10 s; ligar ou desligar não reinicia nada.
- Ligado, cada handler de view é embrulhado (`Recorder.Wrap`): regista
  hora, IP do cliente, view (`host`, `container`, `lan`, `hotspot`), nome,
  tipo, rcode, duração e a decisão marcada pelo handler (`blocked`,
  `public`, `mesh`; o resto é `local`, ou `nxdomain` pelo rcode). As
  entradas vão para um canal com buffer (4096) e são gravadas em lotes a
  cada 2 s; com o buffer cheio a entrada é descartada e o descarte é
  registado no log. O caminho da resposta DNS nunca espera pelo banco.
- Retenção configurável de 1 a 168 horas (padrão 24 h), e no máximo
  200 000 linhas. A limpeza corre a cada 5 minutos. O painel pode apagar
  o registo inteiro.
- O painel lê `GET /api/dns/query-log?after=<id>` a cada 2 s (só as
  entradas novas, no máximo 500 no browser), com filtro por domínio,
  decisão e cliente, e um resumo da última hora
  (`GET /api/dns/query-log/stats`: total, bloqueadas, domínios, bloqueados
  e clientes mais frequentes).

## Memória das listas de bloqueio

Os domínios das categorias ficam em memória como hashes ordenados
(`blocklist/set.go`), cerca de 4,3 bytes por domínio, com semente sorteada em
cada arranque; a probabilidade de um nome alheio coincidir é inferior a um em
dez milhões por consulta. Só se relê a categoria cuja marca
(`updated_at` e `domain_count`) mudou.

## Cache das respostas do DNS público

Uma pergunta repetida dentro do TTL é respondida pelo `dns-provider` sem sair
para a internet (`internal/answers`): no máximo 4096 respostas de até 4 KB, TTL
descontado e limitado a 1 h, «não existe» no máximo 1 min, falhas e respostas
cortadas nunca. Só entram respostas dos servidores públicos; nomes locais, da
malha e o bloqueio por cliente são decididos antes, em cada consulta. Os
clientes com VPN têm o `:53` desviado pelo `worker` para o resolver do túnel e
não passam por esta cache. O pedido ao servidor público leva um identificador
próprio, para quem escolhe o do cliente não poder envenenar a cache.

### Saída por TLS (`dns/internal/upstream`)

As perguntas públicas vão por DNS sobre TLS (porta 853, TLS 1.3, nome do
certificado verificado) a `1.1.1.1` e `8.8.8.8`: há acessos que reescrevem o TTL
das respostas UDP para 0. A ligação é reaproveitada, leva várias perguntas em voo
e mantém-se aberta enquanto há quem pergunte. Vai primeiro o servidor mais
rápido; o outro entra se ele falhar ou demorar. Só quando o TLS falha em todos se
usa UDP **sem cifra**, com aviso no registo e nova tentativa a cada 30 s — quem
bloqueie a porta 853 consegue forçar este recurso. Perguntas iguais em
simultâneo partilham uma só ida. Uma resposta positiva expirada há menos de 1
minuto é entregue com TTL 10 enquanto se renova (RFC 8767); o bloqueio por
cliente continua a ser decidido antes, em cada pergunta.

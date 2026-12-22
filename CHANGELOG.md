# Changelog

## Unreleased
### Chat 7ac6dc58-c74b-41c7-b531-d00f419faa63 (2026-12-22)

_(reserved — no entries yet)_


### Chat a17cb42b-a681-4d89-b093-944be8b4e860 (2026-12-22)

_(reserved — no entries yet)_


### Chat 6e64ac1a-e3d7-4504-ab4a-cfb6ec8b1b29 (2026-12-22)

- **Caixa de receção com pasta de destino** (Serviços → Ficheiros → «Receber de um telemóvel»): ao criar a caixa escolhe-se, ou cria-se, uma subpasta da pasta do host `BINDNET_HOST_FILES_DIR` (por omissão `$HOME/Bindnet`, montada em `/host-files` no `backend`). Cada ficheiro recebido continua na lista e é também copiado para essa pasta, sem substituir ficheiros existentes («nome (1).ext») e com o dono da pasta. O backend só escreve dentro dessa raiz (recusa `..` e ligações simbólicas para fora). Novas rotas `GET/POST /api/files/host-folders` e coluna `file_drop_boxes.host_folder` (migração `20261222235000_drop_box_host_folder`). `migration`, `backend` e `frontend` têm de ser reconstruídos e o `backend` recriado (volume novo). Testado só com `go test` e `tsc`/`vite build`, não numa caixa real.


### Chat df6896e9-9fbb-412d-97bb-9c3eab9c68f4 (2026-12-22)

- **Teste de servidores VPN**: depois de «Atualizar descoberta», o `vpn-egress` testa em segundo plano os melhores servidores ainda por testar (túnel real e sonda HTTPS, no máximo 2 em simultâneo, sem tirar o slot a clientes do hotspot) e o painel mostra «A testar…», «Funciona» ou «Falhou N×» (com o motivo) e o progresso na operação «Testar servidores VPN». «Repetir» passa a testar o servidor em vez de só retirar a espera. Detalhes em `SoT/vpn.md`. **Não testado em hardware** (só `go test -race`, `go vet`, `tsc`); o `vpn-egress` e o frontend têm de ser reconstruídos. Fica por corrigir o erro «invalid VPN Gate CSV» do VPN Gate.

### Chat 53213044-9b75-41e1-b787-edbf70a880ba (2026-12-22)

- **Ficheiros na malha e páginas de partilha novas** (Serviços → Ficheiros; `SoT/lan-tools.md`): (1) enviar um ficheiro a um Bindnet emparelhado ativo (fica pendente no outro lado até ser aceite) e marcar ficheiros como visíveis para os pares, que os guardam localmente; 128 MB, assinatura HMAC sobre nome/tamanho/SHA-256 (`files/peer_*.go`, `pairing/peer.go`); (2) «Link público» em ficheiros e caixas de receção, servidos pelo gateway da malha (Pangolin) em `/_bindnet/files/...`; (3) páginas públicas do ficheiro e da caixa redesenhadas (vidro, gradientes animados, largar-e-enviar com progresso, claro/escuro). Migração `20261222232000_file_peers`; backend, frontend e o gateway (re-render do nginx) têm de ser reconstruídos. Não testado com dois Bindnets reais.
- **Removido o Inventário** (Rede local → Inventário): página e rota `/inventory`, API `/api/inventory/*`, amostragem ARP, Wake-on-LAN (`/lan/neighbors` e `/lan/wake` do worker) e a tabela `lan_devices` (migração `20261222210000_drop_lan_inventory`; os nomes dados aos dispositivos perdem-se). A tabela deixa também de entrar nas cópias de segurança.
- **nginx de borda sem versão e com `Server: bnetweb`**: a imagem compila o módulo dinâmico `headers-more` (v0.42, fixado por commit) e o `nginx-migrate` (corre antes do nginx em cada `up`) acrescenta `load_module` ao `nginx.conf` do volume e `conf.d/01-bindnet-server.conf` com `server_tokens off` e `more_set_headers "Server: bnetweb"`. Se o `nginx -t` recusar isso, desfaz e o nginx arranca como antes. Validado num contentor descartável com o `nginx.conf` antigo do nginx-ui: o cabeçalho passa a `Server: bnetweb`.
- **VPN**: bandeiras (emoji) em todas as listas de países; o motivo real da saída do OpenVPN passa a constar no erro do servidor (ex.: `AUTH_FAILED`), em vez de «exited before probe».
- **Correções da VPN (testes e descoberta)**: (1) parar um worker (fim de um teste, rotação) cancelava o contexto e o `vpn-egress` gravava «context canceled» como falha do servidor, apagando o veredicto saudável, e daí todos os testes acabavam em «Falhou»; agora um cancelamento deixa de contar como falha. (2) A descoberta do VPN Gate falhava sempre com «invalid VPN Gate CSV» (aspas soltas nos campos livres do feed), por isso a lista só tinha os 20 do VPNBook; o parser agora tolera aspas soltas e linhas más (o feed real passou a dar 98 servidores). (3) A importação de `.ovpn` aceita `remote` com nome DNS (como os do VPN Jantit): fixa o IPv4 público que o nome resolve.
- **Perfis dinâmicos de VPN** (VPN → Perfis): além dos perfis `.ovpn`, um perfil agora é uma lista de fontes por ordem de prioridade (países e perfis `.ovpn` importados) mais os provedores públicos permitidos (VPN Gate/VPNBook). O dispositivo que o usa sai pela primeira fonte com servidor disponível e desce à seguinte se falhar. Nova política `ordered` no `vpn-egress` (a ordem entra na chave do túnel; o filtro de provedores só vale para fontes de país), tabela `vpn_dynamic_profiles` (migração `20261222230000_vpn_dynamic_profiles`, incluída nas cópias), `/api/vpn/dynamic-profiles` (CRUD; apagar um perfil em uso devolve 409) e política `dynamic` por dispositivo ou no padrão do hotspot; um perfil apagado deixa o cliente sem saída, nunca direto. A página de detalhe do dispositivo ganhou o cartão «VPN» para escolher o perfil.
- **Descoberta de servidores VPN em segundo plano**: «Atualizar descoberta» passa a responder logo (202) e corre no `vpn-egress` (`POST /vpn/providers/refresh`, estado em `GET /vpn/discovery`, `/api/vpn/discovery` no backend). Um provedor lento ou em falha já não descarta o resultado do outro (antes o tempo-limite de 30 s derrubava tudo e o painel mostrava «vpn-egress indisponivel»). O progresso aparece no painel «Operações» do canto inferior direito, portado por inteiro do kaxafirme-deploy (`components/tasks/`: `OperationsFeedback`, `useOperations`, arrastável, recolhível, logs, ETA), que continua a atualizar ao mudar de página ou recarregar. Sem o botão de cancelar duplicação (API de stacks do kaxafirme) nem o deslocamento dos toasts (aqui estão no topo).
- **VPN do hotspot** (Rede local → VPN), porte do `vpn-egress` do tomato-apk. Detalhes em `SoT/vpn.md`:
  - novo serviço `services/vpn-egress` (OpenVPN, até 8 túneis isolados por política, perfis `.ovpn`, descoberta VPN Gate/VPNBook, API HTTP de saída), IP fixo `10.91.0.30` na bridge `proxy`, volume `vpn_egress_data`, variáveis opcionais `VPN_EGRESS_TOKEN`/`VPN_EGRESS_IP`/`VPN_MAX_TUNNELS`;
  - política por dispositivo (própria > padrão do hotspot) em `vpn_settings` e `hotspot_device_vpn` (migração `20261222211000_vpn_policies`, incluídas nas cópias); o ciclo de 15 s do hotspot pede os túneis e manda ao worker encaminhar cada IP (`POST /vpn/steer/apply`, chains `BINDNET-VPN`/`BINDNET-VPN-DNS`, `ip rule` sem tocar na tabela principal);
  - kill switch: sem túnel o dispositivo fica sem internet, nunca direto; DNS dos clientes com VPN sai pelo túnel (perdem domínios locais e filtros);
  - painel: página VPN com Hotspot, Túneis, Perfis e Fontes.
  - **Não testado em hardware** (só `go vet`/`go test`, `tsc`, `docker compose config`); a imagem do worker e a do `vpn-egress` têm de ser reconstruídas.


### Chat 607ed170-831b-452d-a1d2-449872f24deb (2026-12-22)

- **Correções**:
  - `bindnet.local.com/portal` mostra o portal cativo também no próprio host: grava um cookie de sessão, e a raiz deixa de redirecionar para o painel.
  - «Sair» no admin deixa de travar a página. Antes, o login e o RequireAuth reenviavam um para o outro sem parar, com a sessão antiga ainda em cache.
  - A imagem do frontend garante permissões de leitura em `/usr/share/nginx/html`. Antes, o logótipo, o manifest e o `sw.js` davam 403 quando os ficheiros eram criados com umask restritiva.
- **API de integração v2: sites geridos pelo Bindnet** (`/api/integrations/v1/sites`, `dns-check`; `/status` passa a `version: 2` com `capabilities`). O KaxaFirme pede o site e o Bindnet faz o resto:
  - valida os campos;
  - gera o nginx (rotas com perfis, limites, websocket) sem aceitar configuração crua;
  - emite o certificado da CA, ou um curinga `*.<stack>` partilhado pela stack;
  - regista o site em `integration_sites` (migração `20261222200000_integration_sites`, incluída nas cópias);
  - remove o site com o certificado.

  Os sites escritos por versões antigas do KaxaFirme por `docker exec` são adotados, e as pastas `ssl/kxf-*`/`ssl/kaxafirme-*` órfãs são apagadas. Os certificados destes sites renovam-se sozinhos a menos de 30 dias do fim.
- **Áreas de trabalho e menu reorganizado**: o setup começa por escolher as áreas (Rede local, DNS e conteúdo, Desenvolvimento, Malha Bindnet, Serviços) e o menu, agrupado por área, mostra só as escolhidas. Nas Configurações podem ativar-se as restantes (`panel_config.PANEL_AREAS`, vazio = todas). O passo do hotspot só aparece com a Rede local.
- **CA por QR e perfil iOS**: o cartão de instalação da CA ganha o separador «Telemóvel (QR)», e `GET /api/mesh/ca.mobileconfig` serve um perfil de configuração para iPhone/iPad.
- **Convidados**: ecrã de convidado com QR do Wi-Fi no hotspot, e cartões de voucher com QR do Wi-Fi no PDF.
- **PWA**: o painel pode ser instalado (manifest, ícones, service worker que nunca guarda `/api`; só em contexto seguro).
- **Inventário e Wake-on-LAN** (Rede local → Inventário): dispositivos vistos na tabela ARP, com nome editável e fabricante, e magic packet pela rota validada do worker `POST /lan/wake`. Migração `20261222190000_lan_inventory`.
- **Filtro global de anúncios/rastreadores** (DNS e conteúdo → Filtros): listas por URL com allowlist, aplicadas pelo `dns-provider` depois das regras do plano. **Horários parentais**: um plano de conteúdo ou «sem internet» por dispositivo ou perfil em janelas semanais. Migrações `20261222191000_dns_global_filter` e `20261222193000_content_schedules`.
- **Consultas DNS em tempo real** (desligado por omissão, retenção configurável): registo por vista (host, container, LAN, hotspot) com bloqueios assinalados. Migração `20261222192000_dns_query_log`.
- **Diagnóstico**: simulação de rede má por dispositivo do hotspot (netem: latência, jitter, perda, limite; com expiração) e captura de pacotes `tcpdump` com download `.pcap` (máx. 120 s/100 000 pacotes, uma de cada vez). Migração `20261222194000_device_impairments`. **A imagem do worker tem de ser reconstruída** (passa a incluir `tcpdump`).
- **Estatísticas**: consumo diário por dispositivo do hotspot (gráfico por dia e top de dispositivos). Migração `20261222195000_device_daily_usage`.
- **Monitor e notificações** (Serviços → Monitor): alvos HTTP(S)/TCP com histórico de mudanças. Avisos por ntfy e/ou Telegram para alvos em baixo, dispositivo novo na rede, consumo diário alto e cópias de segurança falhadas. Migração `20261222196000_monitor_notify`.
- **Partilha de ficheiros** (Serviços → Ficheiros): ficheiros até 128 MB no MinIO, com link/QR público por token, e caixas de receção temporárias para enviar de um telemóvel sem login (`bindnet.local.com/enviar/<token>`). O backend passa a receber `MINIO_ROOT_USER`/`MINIO_ROOT_PASSWORD`. Migração `20261222197000_shared_files`.
- **Cópias de segurança** (Sistema → Cópias de segurança): exportação cifrada (`.bnbk`, AES-256-GCM e PBKDF2) das tabelas de configuração, restauro transacional com cópia automática do estado anterior, e cópias agendadas com retenção para o MinIO local, WebDAV e Google Drive (fluxo OAuth de dispositivo, `drive.file`). Depois de restaurar é preciso reiniciar o backend. Migração `20261222198000_backups`.
- **Links de pré-visualização**: recursos Pangolin geridos podem ter validade (1 h a 30 dias); o backend remove-os do Pangolin ao expirar. Migração `20261222199000_resource_expiry`.
- **Pedidos HTTP** (Desenvolvimento): inspetor dos pedidos que passam pelo nginx de borda, também os das apps do KaxaFirme. Log JSON ligado/desligado por `conf.d/bindnet-request-log.conf`, com filtros por host, caminho e estado.
- **Navegação por cards**: o menu lateral e o menu móvel deram lugar à página **Início** (`/`), com as funcionalidades das áreas ativas em cards por área, pesquisa e acesso recente. O cabeçalho mostra «Início › Grupo › Página» e o Dashboard passa a «Visão geral» (`/overview`).
- **Atenção, MinIO**: a imagem `aistor` do stack, sem licença, recusa todas as operações S3. A partilha de ficheiros e as cópias no MinIO local só funcionam depois de instalar uma licença ou trocar para um fork compatível (por exemplo `pgsty/silo`, validado com o cliente S3).
- O nginx do frontend ganha locations próprias para `/api/files` (128 MB, sem buffer) e `/api/backup` (64 MB).


### Chat c3332af8-a42f-42db-b14f-fd0f2d08caa7 (2026-12-22)

- **Nginx de borda no lugar do nginx-ui**: o serviço `nginx-ui` passa a `nginx` (imagem própria `services/nginx`, nginx oficial Debian, mesmo volume `nginx_config`). Os certificados emitidos são gravados direto em `/etc/nginx/ssl/<nome>/` (fim do sync por API/`database.db` do nginx-ui e das credenciais `NGINX_UI_*` nas Configurações). Nova página **Nginx** no painel, também em `https://nginx.local.com`: listar, editar, ativar/desativar e remover sites, `nginx -t` e recarregar, sempre com reversão se o nginx recusar. O site `nginx.local.com` antigo (destino `127.0.0.1:9000`) é atualizado no arranque se não foi editado. O worker procura `nginx` (e o legado `nginx-ui`).
- **Zero exposição de portas**: só o nginx publica 80/443. Saem `NGINX_UI_PORT` (9080) e `POSTGRES_PORT` (9054); o backend fica publicado só em `10.91.0.1:8090` e o frontend escuta só em `10.91.0.1:9090`. Exceções do `network_mode: host`: DNS 53, DHCP e `DISCOVER_PORT`.
- **Integrações → Aplicações**: lista as aplicações compatíveis (KaxaFirme primeiro), detecta pela rede `wnet` (etiquetas `io.bindnet.app*`, ou o frontend de um KaxaFirme antigo) as que têm deploy sem integração e oferece **Integrar**: domínio `<app>.local.com`, certificado da CA local, site no nginx e, para o KaxaFirme, um token de integração vitalício (revogável) entregue automaticamente no endpoint de emparelhamento da aplicação. Migração `20261222173000_app_integrations`.
- **Setup inicial e `.env` mínimo**: `.env.example` fica só com bootstrap e segredos. O assistente ganha o passo «Sistema» (fuso horário e malha de descoberta: `DOMAINS`, nome do nó) e termina em `POST /api/setup/complete`; o fuso fica em `panel_config.TZ` (o `TZ` do ambiente só é importado uma vez). A zona local padrão passa a `local.com,local,test,example`.
- **Migração do nginx (`nginx-migrate`)**: job one-shot antes do `nginx` em cada deploy. Retira, pela rota fixa do worker `POST /edge/retire-legacy`, o container órfão do `nginx-ui` que mantinha 80/443 ocupadas ("port is already allocated"), passa os `proxy_pass` com nomes fixos a resolução por pedido (um nome que não resolve deixa de impedir o nginx de arrancar) e põe em quarentena qualquer site que ainda falhe o `nginx -t`. O serviço `nginx` passa para `docker-compose.services.yml`.
- **Pendente**: o emparelhamento direto entre Bindnets na LAN e a CA remota ainda contactam `http://<peer>:8090`, que deixou de estar acessível fora do host; até passarem pelo nginx (porta 80), só o canal pelo gateway Pangolin funciona entre máquinas.


### Chat be907204-2db6-4101-8d97-a2be46a7bbca (2026-12-22)

- Emparelhamento mútuo entre Bindnets: juntar um Bindnet à malha passa a ser um pedido que o outro lado tem de aceitar. Ao pedir e ao aceitar cada lado escolhe se o outro pode usar os seus serviços (e quais dos expostos), se quer usar os dele (só entrada, só saída ou bidirecional) e a validade (vale a menor). O emparelhamento aparece nos dois painéis com o estado real (pedido enviado/recebido, ativo, sem contacto, expirado, recusado, cancelado, revogado por mim/pelo outro) e qualquer lado pode revogá-lo. Chave partilhada X25519, pedidos assinados (HMAC) e código de verificação de 6 dígitos. Migração `20261222160000_mesh_pairings`.
- **Mudança incompatível**: peers configurados sem emparelhamento deixam de trocar rotas e serviços; não há trânsito (cada nó só anuncia os seus nomes oferecidos a cada par). Os sites expostos na malha e o gateway Pangolin exigem o token de um emparelhamento que ofereça o nome pedido, também na LAN e no hotspot (só o próprio computador passa sem token); os túneis verificam o certificado do outro nó com a CA recebida no emparelhamento. A opção «Vizinhos remotos» da malha de descoberta deixou de existir.
- Túnel Pangolin como entrada do Bindnet: no Overview do nó local escolhe-se um recurso Pangolin (HTTP, sem SSO) como endereço público; o backend cria o site `bindnet-mesh-gateway` e aponta o recurso para ele. A URL é anunciada aos vizinhos (busca, `/discover/info` e cada rota, propagada pela malha), e o túnel local de cada vizinho usa-a como caminho de reserva quando nenhum canal direto responde, ou como único caminho quando o nó está remoto. Um Bindnet pode ser adicionado (ou ganhar um canal) pela URL do seu gateway (`https://dominio`). Migração `20261222150000_mesh_gateway` (`mesh_gateway`, `discover_routes.owner_gateway`, `mesh_tunnels.gateway`, `discover_peers.gateway`).
- A busca de Bindnets passa a identificar o servidor pelo fingerprint: os vários IPs em que o mesmo servidor responde aparecem num só cartão, com escolha do IP a usar, e o próprio nó deixa de aparecer.
- Servidores já configurados só voltam a aparecer na busca com os IPs que ainda não são canais; servidores diferentes com o mesmo nome são assinalados.
- Peers diretos com o mesmo fingerprint aparecem como um único servidor na malha; desvincular remove todos os seus endereços.
- A malha passa a ter vários canais por peer: ao adicionar um servidor encontrado, todos os seus IPs são registados; o nó local escolhe o canal principal (mantém o atual, senão o mais rápido) e cada rota guarda todos os canais, com o DNS a passar ao seguinte quando um não responde (o que falhou fica no fim durante 30s); o painel permite adicionar canais e mostra o canal em uso.
- A aba Serviços do nó local tem pesquisa pelo nome do serviço ou pelo nome exposto na malha.
- Corrigido o erro `open /nginx-config/sites-enabled/...: no such file or directory` ao expor um serviço (e no provisionamento dos sites locais): os symlinks absolutos do nginx-ui passam a ser seguidos dentro da montagem do backend.
- Nomes de outros Bindnets (`flowcore.ahmed.bnet.com`) deixam de resolver pelo DNS do Wi-Fi/hotspot de outro nó (ex.: `192.168.15.1`): o worker regista no `bn-dns` também a raiz da malha (`~bnet.com` para `xcosta.bnet.com`), e o `systemd-resolved` passa a enviá-los só ao `dns-provider` local.
- Aba Certificado de um Bindnet remoto com as mesmas funções da local (baixar a CA, instalar neste computador, passos e comandos por sistema). A CA remota passa a ser obtida pelo backend (`GET /api/mesh/peers/ca`, restrito a peers conhecidos): o pedido direto do browser a `http://<peer>:8090` era bloqueado como conteúdo misto ("Não foi possível buscar a CA deste servidor").
- Serviços de um Bindnet remoto podem ser abertos numa nova aba (nome clicável e botão «Abrir»).
- Túnel local para os Bindnets remotos: os nomes de outro nó resolvem para um IP deste nó e o nginx local reparte os pedidos pelos canais (IPs) desse nó, com failover, terminando o TLS com a CA local (o browser deixa de precisar da CA do nó remoto). Sites `bindnet-tunnel-<zona>` reconciliados a cada 20s a partir das rotas; tabela `mesh_tunnels` e coluna `discover_routes.next_hops` (os canais deixam de viver só em memória); `GET /api/mesh/tunnels`.
- Instalar a CA de um Bindnet remoto (aba Certificado) já não substitui a CA deste nó: cada CA é instalada com caminho (`bindnet-ca-<impressão>.crt`) e apelido NSS próprios; antes, a CA remota apagava a local e os sites locais deixavam de ser confiáveis.
- Os serviços expostos na malha passam a ser anunciados aos vizinhos (o `dns-provider` relê `mesh_exposures` a cada ciclo) e aparecem nos Serviços do nó nos Bindnets remotos; antes só aparecia a zona da malha.
- Corrigido "falha ao emitir o certificado ...: sql: no rows in result set" na primeira exposição de um nome (e no provisionamento dos sites locais): a emissão do certificado devolvia um erro antigo por sombreamento de variável, apesar de o certificado ter sido gravado.
- Serviços do tipo zona (`*.serviço`) também podem ser expostos, manual ou automaticamente: `nome.zona` e `*.nome.zona`, com cada subdomínio levado ao subdomínio correspondente do serviço.
- Novo: expor um serviço local na malha com um nome à escolha (`<nome>.<zona da malha>`), com certificado da CA local e site nginx gerado e validado; exposição automática opcional de cada serviço sob um TLD local como `<subdomínio>.<zona da malha>`.

### Chat a9fe1fbd-6a20-4add-8c70-bbdade6c91aa (2026-12-19)

- Corrigida a disputa do NetworkManager pela interface virtual `ap0` durante a criação do hotspot, preservando a ligação Wi-Fi cliente e reservando a interface do AP antes do arranque.
- Falhas na preparação das interfaces agora impedem o arranque; adicionados testes de regressão e atualizada a documentação operacional.

### Chat 89829d06-01b4-4986-8742-ea07554d1423 (2026-12-09)

_(reserved — no entries yet)_

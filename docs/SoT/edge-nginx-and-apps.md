# Nginx de borda, zero exposição de portas e aplicações integradas

## Zero exposição de portas

- Só o serviço `nginx` publica portas no host: **80 e 443**. Todo o resto
  é alcançado por roteamento no nginx (`server_name`).
- `backend` é publicado apenas em `10.91.0.1:8090` (gateway da bridge
  `proxy`): é por aí que o `frontend` (`network_mode: host`) e os sites
  com `auth_request` da malha chegam à API. `frontend` escuta só em
  `10.91.0.1:9090` (`FRONTEND_LISTEN_ADDR`).
- Postgres e Redis não publicam portas (antes:
  `POSTGRES_PORT=9054`, `NGINX_UI_PORT=9080`).
- Exceções inerentes a `network_mode: host`: DNS (53/udp+tcp) e DHCP do
  `dns-provider`/`hotspot`, e a porta de descoberta da malha
  (`DISCOVER_PORT`, 8531) — o DNS não passa por um proxy HTTP.
- O emparelhamento direto entre Bindnets (e a troca de ficheiros) entra
  pelo nginx de borda: `http://<host>:80/_bindnet/pairing` com
  `Host: mesh-direct.bindnet.internal` (site `bindnet-mesh-direct`, gerado
  pelo backend em `meshtunnel/direct_site.go`, que só encaminha o
  emparelhamento para `10.91.0.1:<BACKEND_PORT>`). O gateway Pangolin usa o
  mesmo caminho por HTTPS.

## Gestão do nginx (substitui o nginx-ui)

- Página **Nginx** do painel, também aberta diretamente em
  `https://nginx.local.com` (mesma superfície administrativa, login do
  painel). API: `GET /api/nginx/sites`, `GET|PUT|DELETE
  /api/nginx/sites/{nome}`, `POST /api/nginx/sites/{nome}/enable|disable`,
  `GET /api/nginx/check`, `POST /api/nginx/reload`.
- Toda escrita é serializada e passa por `nginx -t` + reload (worker
  `/edge/activate`); se o nginx recusar, o arquivo e o link voltam ao
  estado anterior e o erro do nginx é mostrado. Só sites desativados podem
  ser removidos. Nomes de arquivo: `[A-Za-z0-9@_][A-Za-z0-9@._-]*`, sem `..`.
- A primeira linha identifica quem gerou o site: `# Gerado pelo Bindnet`,
  `# kaxafirme-publication:<id>` (KaxaFirme) ou `# bindnet-app: <id>`
  (aplicação integrada).
- Os sites `bindnet-project-<nome>` são dos projetos em desenvolvimento: refeitos e apagados pelo
  backend, só para redes privadas ([projects.md](projects.md)).
- O KaxaFirme também gere os sites deste nginx (publicações de domínios),
  encontrando o container pelo serviço Compose `nginx` (ou o legado
  `nginx-ui`) na rede `wnet`.

## Aplicações compatíveis (Integrações → Aplicações)

- Catálogo fechado em `services/bindnet-backend/internal/apps/catalog.go`; o
  primeiro é o **KaxaFirme**.
- O `worker` (`GET /edge/apps`) lista os containers da rede `wnet` com a
  etiqueta `io.bindnet.app` — e, por compatibilidade, o frontend de um
  KaxaFirme sem etiquetas (serviço `frontend`, imagem `*kaxafirme-frontend*`).
  Só devolve campos fixos validados: id, container, projeto, serviço,
  `io.bindnet.app.port` (padrão 80), `io.bindnet.app.subdomain` (padrão o
  id) e `io.bindnet.app.pair` (caminho de emparelhamento, opcional).
- Estados: `not_installed` (sem deploy), `available` (deploy sem
  integração), `integrated`, `pair_failed` (site criado, token não entregue).
- **Integrar** (`POST /api/integrations/apps/{id}/integrate`):
  1. domínio `<subdomínio>.<zona>`; a zona é `local.com` quando está em
     `DNS_LOCAL_TLDS` (padrão), senão o primeiro TLD local com ponto;
     se outro site ativo já servir o nome (ex.: uma integração manual
     anterior), responde 409 com `{error, domain, sites:[{name,
     serverNames, managedBy}]}` e o painel pede confirmação. Repetido com
     `{"replace": true}`, desativa esses sites (o ficheiro fica em
     `sites-available`) e grava-os em `app_integrations.replaced_sites`;
     se o site novo falhar, voltam a ser ativados. Os outros nomes desses
     sites (ex.: `*.kaxafirme.local.com`) deixam de responder enquanto
     estiverem desativados;
  2. certificado da CA local e site `# bindnet-app: <id>` com proxy para
     `http://<container>:<porta>` (resolver do Docker por pedido; HTTP→HTTPS
     308; sem limite de corpo, para uploads de backups);
  3. se a aplicação declara `pair`, emite um token de integração com
     validade 9999-12-31 (**vitalício, revogável**) e faz
     `POST https://<domínio><pair>` com `{url, token, caPem, domain}`
     (`url` = `https://admin.bindnet.local.com`), validando o certificado
     pela CA local — o pedido passa pelo próprio site novo. Sucesso revoga
     o token da integração anterior; falha revoga o token novo e grava
     `pair_failed` com a causa.
- Repetir **Integrar** é idempotente (refaz site e token).
  `DELETE /api/integrations/apps/{id}` desativa e apaga o site (só se ainda
  for o gerado), reativa os sites que ele substituiu (os já apagados são
  ignorados; se o site gerado foi editado à mão, ficam desativados para não
  haver dois sites com o mesmo nome) e revoga o token. Tabela
  `app_integrations`.

## Setup inicial e `.env`

- `.env.main` guarda só bootstrap: `PROJECT/STAGE/VERSION/DOCKERHUB`,
  `BINDNET_ENV_FILE`, credenciais do admin e de Postgres e Redis.
- O assistente de setup pede hotspot, TLDs locais (padrão
  `local.com,local,test,example`), **fuso horário** (`panel_config.TZ`) e
  **malha de descoberta** (`DOMAINS`, `DISCOVER_NODE_NAME` em `dns_config`),
  e termina em `POST /api/setup/complete`, que grava `SETUP_COMPLETED`.
  O painel só é liberado com o setup concluído (instalações com hotspot já
  configurado contam como concluídas). O fuso aplica-se ao processo do
  backend (`time.Local`); `TZ` no ambiente continua opcional e só é
  importado uma vez.

## Migração do nginx (`nginx-migrate`)

Job one-shot com a imagem do nginx (`services/bindnet-nginx/bindnet-nginx-migrate.sh`),
que corre em cada `up` antes do `nginx` (`depends_on:
service_completed_successfully`). Resolve o que impede o deploy desta versão
em qualquer Bindnet que venha do `nginx-ui`:

1. **Container órfão do `nginx-ui`**: depois do deploy, ele fica fora do
   compose mas continua a ocupar 80/443 ("port is already allocated"). O job
   chama a rota fixa do worker `POST /edge/retire-legacy`, que para e remove
   só o container do serviço `nginx-ui` do projeto `bindnet`, sem `-v`
   (os volumes ficam). Sem worker, regista um aviso e segue.
2. **`proxy_pass` com nome fixo** (`https://chatgpt.com`, `http://servico:80`,
   upstream de bloco): o nginx resolve-os no arranque e um nome que falhe
   impede o nginx inteiro de subir. São reescritos para
   `set $bindnet_upstream …; proxy_pass $bindnet_upstream;` (só os sem caminho
   na URL, para não mudar a semântica), com um resolver global
   (`conf.d/00-bindnet-resolver.conf`, `127.0.0.11`). Um nome que falhe passa a
   dar 502 só nesse site. Cópia de cada arquivo alterado em
   `.bindnet-migrate-backup/<data>/`.
3. **`nginx -t` final**: se ainda falhar por um site em `sites-enabled`, esse
   link é removido (quarentena registada em `sites-quarantine.log`) e o teste
   repete-se; um erro fora dos sites faz o job falhar e o nginx não arranca.

É idempotente: linhas já migradas têm `$` e ficam como estão.

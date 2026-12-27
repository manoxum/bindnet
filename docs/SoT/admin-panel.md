# Painel de gestão (`services/bindnet-frontend` + `services/bindnet-backend` + `services/bindnet-worker/controller`)

Regras:

- **`worker`** é o único serviço com acesso privilegiado ao host
  (`/var/run/docker.sock`, `/run/dbus`, `/etc/NetworkManager/conf.d`,
  `/usr/local/share/ca-certificates`, `/etc/ssl/certs`,
  `network_mode: host`). Sua API interna (servida só via socket Unix
  em `worker_ipc`, sem porta TCP) opera com uma lista fechada de
  serviços permitidos (`hotspot`, `dns-provider`, `nginx`,
  `postgres`) e ações específicas via
  `docker compose --project-name bindnet` — nunca executa comando
  arbitrário vindo do backend. O `worker` não depende de `hotspot` nem
  `dns-provider` no Compose, para que o painel suba sem acionar a rede
  física; esses serviços só sobem quando o usuário aplica/inicia o
  hotspot pelo painel. `migration` (job one-shot) propositalmente não
  está nessa lista.
- No bootstrap, o `worker` grava de forma idempotente um drop-in que
  marca `docker0`, bridges `br-*` e interfaces `veth*` como não
  gerenciadas pelo NetworkManager. Isso preserva todas as redes Docker
  e evita que ciclos de containers pareçam alterações de rede do host;
  a regra temporária do hotspot continua separada.
- O painel **não edita mais o `.env`**. Toda configuração operacional
  vive no Postgres, em tabelas chave/valor: `hotspot_config`
  (`WIFI_*`, `HOTSPOT_GATEWAY`, `HOTSPOT_CIDR`, …), `dns_config`
  (`DNS_LOCAL_TLDS`, `DOMAINS`, `DISCOVER_NODE_NAME`,
  `DISCOVER_REMOTE_ROUTES`) e `panel_config` (`CA_COMMON_NAME`,
  `NGINX_UI_USERNAME`, `NGINX_UI_PASSWORD`). Cada serviço lê a sua
  tabela direto do banco quando inicia — ninguém reescreve arquivo de
  ambiente. `DISCOVER_PORT` continua vindo do `.env`/compose por ser
  porta de infraestrutura, não configuração de negócio.
- Na primeira subida após essa migração, `backend` e `dns-provider`
  fazem uma **importação única** do que ainda estiver no ambiente para
  as tabelas (`ON CONFLICT DO NOTHING`), para uma instalação existente
  não cair nos defaults. Depois disso o painel é a fonte de verdade e as
  variáveis podem sair do `.env`.
- "Salvar" configuração (grava no banco) e "aplicar" (recria o
  container via `docker compose up -d --no-build`) são ações
  separadas — o painel nunca reinicia o hotspot/DNS sozinho ao salvar,
  só quando o usuário confirma explicitamente "aplicar". Peers diretos
  da malha Bindnet seguem a mesma ideia, no Postgres
  (`discover_configured_peers`).
- **`backend`** nunca monta `docker.sock` nem roda em
  `network_mode: host`; toda operação privilegiada (controlar
  containers, NetworkManager, listar interfaces/clientes, testar DNS)
  é delegada ao `worker`. Exceção: `backend` pode montar volumes de
  dados somente leitura (ex.: `cert_proxy_data:/certproxy-data:ro`)
  para ler arquivos diretamente, já que isso não é controle de
  host/Docker.
- Login é obrigatório: `backend` guarda um único usuário administrador
  em `/data/admin.json` (senha derivada por HMAC-SHA256 iterado +
  segredo de sessão). No primeiro boot, `ADMIN_USERNAME` e
  `ADMIN_PASSWORD` criam esse arquivo; em boots seguintes, se ambas
  estiverem definidas, o backend sincroniza o usuário persistido com o
  `.env` e troca o segredo de sessão quando as credenciais mudarem.
  Se ambas ficarem vazias e o arquivo já existir, o administrador
  persistido continua valendo.
- O login aceita no máximo 10 tentativas por minuto (`login_limit.go`);
  depois responde 429 com `Retry-After` até a janela acabar. O limite é
  global, não por IP, porque o `X-Forwarded-For` pode ser forjado. Um login
  correto zera a contagem e as sessões já abertas não são afetadas.
- Cada login abre uma sessão com identificador próprio e prazo de 400 dias,
  renovado em cada `GET /api/auth/me` (incluindo cada visita ao painel). O
  cookie é persistente, `HttpOnly`, `SameSite=Strict` e restrito ao hostname
  em que o login foi feito, sem `Domain` compartilhado com o portal. Por HTTPS
  chama-se `__Host-bindnet_session` e é `Secure`: o navegador nunca o envia em
  claro. Por HTTP, e para o programa de computador, mantém-se
  `bindnet_session` (`internal/auth/cookie.go`).
- **Sair termina a sessão no servidor**, não só no navegador: uma cópia do
  cookie deixa de servir (`internal/auth/ended.go`, guardado em
  `/data/admin.json`). As outras sessões continuam. Mudar as credenciais
  termina todas. Reiniciar o backend não termina nenhuma.
- Os tokens anteriores, iguais em todas as sessões e sem prazo, são trocados
  na primeira visita ao painel e deixam de valer em 2027-03-31. O programa de
  computador não os troca: nessa data pede a senha outra vez.
- O painel ainda abre por HTTP, onde quem escuta a rede pode ver a sessão.
  Use sempre `https://admin.bindnet.local.com`.
- `PORTAL_HOST_REDIRECT_ENABLED` é uma opção de implantação, vinda do
  ambiente do backend/Compose (padrão `true`). Controla o encaminhamento
  da raiz pública ao painel quando o acesso vem do próprio host, conforme
  [edge-and-ca-page.md](edge-and-ca-page.md). Não concede uma sessão nem
  altera as regras de autenticação.
- Go em `services/bindnet-worker/controller` segue a convenção original: sem
  dependências externas no `go.mod` (inclusive autenticação usa
  HMAC-SHA256 da biblioteca padrão em vez de bcrypt/JWT de terceiros).
  `services/bindnet-backend` é a exceção deliberada: tem `github.com/jackc/pgx/v5`
  (Postgres) e `github.com/ostafen/clover` (CloverDB embutida) como
  dependências, porque não há alternativa razoável de biblioteca
  padrão para os protocolos de rede desses bancos — diferente do caso
  HMAC-SHA256, que a stdlib já resolve bem.

## Áreas de trabalho e navegação

- O menu está agrupado por área: **Geral** (Dashboard), **Rede local**,
  **DNS e conteúdo**, **Desenvolvimento**, **Malha Bindnet**,
  **Serviços** e **Sistema** (Configurações, cópias de segurança). Os
  grupos Geral e Sistema estão sempre visíveis.
- O primeiro passo do setup inicial pergunta em que áreas o operador vai
  trabalhar; o passo do hotspot só aparece se «Rede local» for escolhida.
  Em Configurações → Áreas de trabalho pode ativar ou desativar áreas a
  qualquer momento.
- A escolha fica em `panel_config.PANEL_AREAS` (IDs `network`, `content`,
  `dev`, `mesh`, `services`, separados por vírgula; o backend recusa IDs
  desconhecidos). Vazio significa todas as áreas, para que instalações
  anteriores a esta chave continuem a ver o painel inteiro.
- Desativar uma área só a esconde do menu: nada é parado nem apagado, e
  as rotas continuam acessíveis por URL direta.

## Aplicação instalável (PWA)

- A superfície administrativa pode ser instalada como app (Android,
  desktop; no iOS via «Adicionar ao ecrã principal»): `manifest.webmanifest`,
  ícones em `public/icons/` e `public/sw.js`.
- O manifest e o service worker são ligados só pelo bundle administrativo
  (`src/lib/pwa.ts`); o portal cativo nunca oferece «instalar app».
- O service worker nunca guarda `/api/*` (o estado tem de ser sempre ao
  vivo). Navegação é rede primeiro, com o último `index.html` como
  reserva sem rede; `/assets/*` (com hash) é cache primeiro.
- Exige contexto seguro: HTTPS em `admin.bindnet.local.com` com a CA
  local confiada (ou `localhost`). Sem isso o painel funciona igual,
  mas não é instalável. `sw.js` e o manifest são servidos com
  `Cache-Control: no-cache`.
- O sino do cabeçalho mostra os eventos (malha, emparelhamento, ficheiros, alertas)
  e usa a API `Notification` do browser com o painel aberto em segundo plano.
- Com o painel fechado, os avisos chegam por Web Push, ligado dispositivo a
  dispositivo em **Monitor → Avisos com o painel fechado** (regras em
  [operations.md](operations.md#avisos-com-o-painel-fechado-web-push)). O service
  worker mostra o aviso e, ao toque, muda de página no painel já aberto sem o
  recarregar, ou abre-o; só aceita endereços do próprio painel. Continua a não
  guardar `/api/*`.

## Túneis Pangolin

A área administrativa `/tunnels` integra Pangolin Cloud pela Integration API
oficial: configuração em PostgreSQL, criação de sites/recursos/destinos e
controle específico dos conectores Newt pelo worker. As rotas
`/api/tunnels/*` exigem sessão administrativa. O contrato, os limites de
provisionamento e a recuperação de falhas estão em [pangolin.md](pangolin.md).

A integração Pangolin suporta contas/organizações independentes, publicação
num único modal (site + recurso + alvo DNS local nginx + container Newt) e
configuração de recursos em abas. O limite entre capacidades da API e do painel
Pangolin, inclusive o fallback de namespaces após HTTP 404, está documentado
em [pangolin.md](pangolin.md).

## Navegação: Início em cards e menu lateral

- A rota `/` é a página **Início** (`pages/Home.tsx`): um lançador com as
  funcionalidades das áreas ativas e pesquisa sem acentos. Aqui não há menu
  lateral.
- Nas outras páginas há o menu lateral por grupos (`PageSidebar.tsx`), que se
  encolhe para só ícones; a escolha fica no `localStorage` e, sem escolha
  feita, começa encolhido abaixo de 1024 px. No celular é uma gaveta
  (`PageNavDrawer.tsx`), aberta pelo botão do cabeçalho.
- O Dashboard passou a **Visão geral**, em `/overview`.
- O cabeçalho mostra a marca (volta ao Início) e o caminho «Grupo › Página»
  (`nav-match.ts`). Numa página de detalhe (um dispositivo, um lote, um
  Bindnet) o caminho inclui a ligação de volta à lista. A descrição da página
  fica por cima do conteúdo.
- `nginx.local.com` continua a abrir direto em `/nginx`.
- A lista de sites em `/nginx` tem pesquisa (nome, domínio, origem) e filtros por
  estado e origem, guardados no endereço (`?q=`, `?state=`, `?origin=`).

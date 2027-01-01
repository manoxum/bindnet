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
  segredo de sessão). Cria-o o [assistente do primeiro arranque](#primeiro-arranque-assistente) ou,
  se definidas, `ADMIN_USERNAME` e `ADMIN_PASSWORD`; em boots seguintes, se ambas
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
  `services/bindnet-backend` é a exceção deliberada: tem `github.com/go-webauthn/webauthn`
  (chaves de acesso), `github.com/jackc/pgx/v5` (Postgres) e `github.com/ostafen/clover` (CloverDB embutida) como
  dependências, porque não há alternativa razoável de biblioteca
  padrão para os protocolos de rede desses bancos — diferente do caso
  HMAC-SHA256, que a stdlib já resolve bem.

## Primeiro arranque (assistente)

Nestes documentos, `local.com` é o domínio base das instalações anteriores à escolha; numa
instalação nova lê-se no lugar dele o domínio escolhido.

Uma instalação é **nova** quando não há administrador gravado (`/data/admin.json`) nem
`ADMIN_USERNAME`/`ADMIN_PASSWORD` no ambiente. Nesse estado o `backend` pára logo depois de criar a
CA (`internal/firstrun`): não provisiona domínios, certificados de sites, zonas DNS nem ciclos de
fundo, e o `dns-provider` só encaminha para o DNS público.

- Abra **http://localhost** no próprio computador. Pede-se utilizador, senha (10 a 200 caracteres) e
  **domínio base**, sem valor predefinido. Fuso horário, hotspot e malha continuam no painel.
- Ao concluir, o backend segue o arranque sem reiniciar, o `dns-provider` reinicia-se sozinho e
  `http://localhost` passa a reencaminhar para `https://admin.bindnet.<domínio>`. O assistente não
  volta a existir.
- O domínio fica em `dns_config.BASE_DOMAIN` e **não se muda**: certificados e chaves de acesso ficam
  presos a ele. A migração `base_domain` grava `local.com` nas instalações que já tinham CA.
- Sem assistente: `ADMIN_USERNAME`, `ADMIN_PASSWORD` e, se quiser, `BASE_DOMAIN` (padrão `local.com`).
- Servidor sem ecrã: `ssh -L 8532:127.0.0.1:8532 utilizador@servidor` e abra `http://localhost:8532`.
- Sem administrador mas com um hotspot já configurado (perdeu-se o volume `admin_data`), o assistente
  recusa: use as variáveis de ambiente.

Quem pode chamar o quê está em [security.md](security.md#assistente-do-primeiro-arranque).

## Segundo passo na entrada

Desligado por omissão. Liga-se em Configurações → Segundo passo na entrada, com um
dos dois meios ou ambos (`internal/auth/secondstep`):

- **Código temporário** (TOTP, RFC 6238: 6 dígitos, 30 s, um passo de tolerância). Só
  fica ligado depois de um código certo. Cada código serve uma vez, também com dois
  pedidos ao mesmo tempo.
- **Chave de acesso** (WebAuthn, biblioteca `go-webauthn`). O RP ID é
  `admin.bindnet.local.com` e a única origem aceite `https://admin.bindnet.local.com`:
  nem o portal nem outro site da rede a podem pedir. Por HTTP, por IP, em
  `nginx.local.com` ou por um domínio público de túnel o painel diz porquê e pede o
  código temporário. O browser também a recusa se não confiar na CA local.
- **Códigos de recuperação**: dez, de uso único, dados ao ligar o primeiro meio. Só
  aparecem nessa altura. Servem no mesmo campo do código temporário.

Regras:

- A senha vem sempre primeiro. Só quem a acerta sabe que há segundo passo e que meios há.
- Ligar, trocar, desligar e criar códigos exigem outra vez a senha e, se já houver, o
  segundo passo. Uma sessão aberta não chega.
- As sessões já abertas continuam quando se liga o segundo passo, incluindo a do
  programa de computador.
- Limites próprios: ao 5.º código errado seguido espera-se 1 min, e depois o dobro por
  cada erro, até 1 h. As chaves de acesso e os códigos de recuperação não param, para o
  dono não ficar de fora. O limite de 10 senhas por minuto continua global e igual:
  quem chegue ao painel pode ocupá-lo.
- `login` leva o meio usado na auditoria; há também `second_step_added`,
  `second_step_removed`, `second_step_refused`, `recovery_code_used` e
  `recovery_codes_replaced`. As mudanças, os códigos de recuperação gastos e cinco códigos
  errados seguidos aparecem também no sino e nos canais de aviso.
- Mudar `ADMIN_USERNAME` ou `ADMIN_PASSWORD` no `.env` não desliga o segundo passo.
- As tabelas `admin_second_step_*` ficam fora das cópias de segurança: restaurar noutro
  computador não pode deixar ninguém de fora. Uma instalação restaurada entra só com a
  senha até se voltar a ligar.

Sem o cabeçalho e o corpo novos nada muda para outros clientes: a recusa é um `403` com
texto para a pessoa e o cabeçalho `Bindnet-Second-Step` com os meios (`code`, `passkey`,
`recovery`). Nunca é `401`, que os programas antigos mostram como senha errada.

**O que fica fora do segundo passo**, por não usar a senha do painel:

| Entrada | Porquê |
|---|---|
| Tokens de integração (`bnet_`) | São de máquinas, só emitem certificados e sites, e criá-los exige sessão. Revogam-se um a um. |
| Malha: emparelhamento, gateway (`/_bindnet/*`), ficheiros, controle remoto | Cada pedido vai assinado com a chave do emparelhamento, que o dono aprovou. |
| App Android | Não entra no painel: usa a chave do seu emparelhamento. |
| SSH entre nós | Autenticação própria, por nó ([pairing.md](pairing.md)). |
| Portal do hotspot e ligações de partilha | Públicos por desenho, sem administração. |

### Saída de emergência

Quem perdeu o telefone, as chaves e os códigos desliga o segundo passo no próprio
servidor. Exige acesso ao Docker ou a root, que já dão controlo total. A senha e as
sessões não mudam, e fica um aviso no sino do painel (não na auditoria, que o backend em
execução tem aberta).

```sh
# Docker, na pasta do projeto
docker compose --env-file .env.main exec backend backend second-step reset

# Sem Docker
sudo sh -c 'set -a; . /etc/bindnet/services/backend.env; POSTGRES_HOST=10.91.0.10 \
  /var/lib/bindnet/rootfs/backend/usr/local/bin/backend second-step reset'
```

`status` em vez de `reset` só mostra o que está ligado. Não é preciso reiniciar nada.

## Cópias temporárias recuperáveis

Desligadas por omissão. Em **Histórico** (`/transfers`), ligar, alterar, apagar ou recuperar pede outra vez a senha do
painel (e o segundo passo, se estiver ligado) e fica no rasto; desligar não pede e deixa as cópias até expirarem.
Valores iniciais: 24 h (máximo 7 dias), 50 MB por ficheiro (máximo 128), 1 GB no total (sai a mais antiga) e todas as
extensões, com lista só das permitidas ou das excluídas.

Guarda-se o que o backend recebe de outros nós e do telefone, o que se carrega no painel ou numa caixa de receção, o
que se envia e o que se descarrega. **Nunca o texto copiado.** Não entram o envio direto entre agentes, as
transferências em fluxo de uma aba do painel nem as partilhas da pasta do servidor. Apagar um ficheiro não cria cópia;
uma cópia já feita fica até expirar.

A cópia é um segundo nome do mesmo ficheiro em `blob_data` (`bindnet-trace/`): o envio não lê nem grava o conteúdo
outra vez, e só ocupa disco depois de o original ser apagado. Não tem cifra própria e fica fora das cópias de segurança
(tabelas `trace_copies` e `trace_copy_config`). A linha do rasto guarda a referência em `BackupRef`, gerada antes de a
linha ser gravada; a cópia expira, a linha fica.

## Alterações de desenho

Decidido pelo utilizador em 2027-01-01. Vale para o painel, o portal, os programas nativos e a app.

1. Antes de mudar o desenho ou a estrutura de um ecrã, criam-se **1 a 3 propostas** em `docs/propose/designer/<ecrã>/<data>-<hora>-<letra>-<nome>/`.
2. Cada proposta é uma página HTML animada que abre sozinha, sem servidor nem internet, com funções e efeitos o mais perto
   possível do real: interruptores, separadores, janelas, procura, tema claro e escuro, telemóvel, tablet e computador.
3. Têm de ser limpas, fáceis de usar, agradáveis, modernas, elegantes, fáceis de entender e de ler, e seguir o padrão do
   produto: as cores, letras, raios e ícones de `services/bindnet-frontend/src/styles`.
4. Nenhuma função do ecrã atual se perde; se uma muda de lugar, a proposta diz para onde.
5. **Painel lateral só para muitos dados.** Uma opção só fica na própria linha; poucas abrem por baixo dela; o painel lateral
   guarda-se para listas ou textos longos que não cabem na página (pedido do utilizador em 2027-01-01).
6. Só dados inventados: nada de nomes, endereços, códigos ou impressões verdadeiros.
7. **O utilizador escolhe.** Até lá, o ecrã verdadeiro não muda. A escolha, com a data, fica na ficha da proposta. Um reajuste é uma proposta nova, feita a partir da anterior com `new.py`.

Não precisa de proposta: corrigir um texto, um erro de alinhamento ou uma falha sem mudar o desenho.

## Áreas de trabalho e navegação

- O menu está agrupado por área: **Geral** (Dashboard), **Rede local**,
  **DNS e conteúdo**, **Desenvolvimento**, **Malha Bindnet**,
  **Serviços** e **Sistema** (Configurações, cópias de segurança). Os
  grupos Geral e Sistema estão sempre visíveis.
- O primeiro passo do setup inicial pergunta em que áreas o operador vai
  trabalhar; o passo do hotspot só aparece se «Rede local» for escolhida.
  Em Configurações → Áreas de trabalho pode ativar ou desativar áreas a
  qualquer momento.
- **Desenvolvimento → Projetos** (`/projects`) publica o que está a correr no computador
  ([projects.md](projects.md)). A lista vem do programa de computador, que tem de estar aberto.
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

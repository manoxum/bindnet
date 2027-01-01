# Instruções para agentes — Bindnet

Diretrizes para qualquer agente trabalhando neste repositório. Leia também
[README.md](README.md) (visão geral e como rodar) e a fonte de verdade em
[docs/SoT/](docs/SoT/README.md) antes de propor mudanças de comportamento. Para continuar o trabalho de latência, segurança e
consumo, comece por [WORKSTATE.md](WORKSTATE.md).

Para fazer algo noutro computador do utilizador, siga [docs/remote-work.md](docs/remote-work.md).

## O que é este repositório

`bindnet` é um stack Docker Compose que roda **em uma máquina física
real**, controlando hardware de verdade: cria um hotspot Wi-Fi
(`hotspot`), assume a placa Wi-Fi do host tirando-a do NetworkManager,
serve DNS split-horizon (`dns-provider`), termina HTTPS no nginx de borda
(`nginx`, única porta publicada: 80/443 — substituiu o `nginx-ui`), e tem um painel de gestão web próprio (`services/bindnet-frontend`
+ `services/bindnet-backend` + `services/bindnet-worker`) para operar tudo isso sem
shell — incluindo emitir/gerenciar certificados TLS assinados por uma
CA local própria, armazenada no PostgreSQL. O stack também inclui
uma CloverDB embutida no `backend` (trilha de auditoria do painel),
um volume de ficheiros (`blob_data`), com o schema do
Postgres aplicado por um job Node.js/Prisma (`services/bindnet-migration`).
Não é um projeto de aplicação isolado — ações aqui podem tirar a
máquina do usuário da rede Wi-Fi ou da internet.

## Os dois maiores desafios do projeto — valem para toda alteração

Decisão do dono do projeto (2026-12-27): estes dois pontos vêm antes de qualquer função nova,
comodidade ou prazo, e **nunca se dão por concluídos**.

1. **Latência e qualidade.** Imagem, som, rato e teclado têm de chegar com o menor atraso
   possível, nítidos e sem falhas, **em qualquer sentido** (quem controla e quem é
   controlado, computador ou celular) e em qualquer canal.
   - Nenhuma alteração pode piorar a latência nem a qualidade. No caminho da imagem, do som
     ou do controle, meça **antes e depois** (mediana e p95, na mesma máquina e com carga
     parecida) e registe os números na entrega. Se piorar, não se instala.
   - Ganhar latência à custa da nitidez ou do som não é um ganho.
   - Trocar de biblioteca, de tecnologia ou escrever a nossa é aceite quando a medição o
     justificar.
   - Diga com franqueza o que é limite físico (ecrã a 60 Hz, rádio, descodificador do
     aparelho) e o que é nosso.
2. **Segurança.** O Bindnet dá acesso ao ecrã, ao teclado, aos ficheiros e à rede de uma
   pessoa: cada função nova é também uma porta nova.
   - Antes de entregar, responda: quem pode chamar isto, a partir de onde, o que consegue
     se não for quem diz ser, e o que acontece depois de revogado.
   - Sem acordo válido não há ligação, e cada sessão dá só o que o acordo diz.
   - Uma falha conhecida corrige-se antes de se acrescentar funções no mesmo sítio.
   - Detalhes em [docs/SoT/security.md](docs/SoT/security.md).

**Nenhum dos dois se compra à custa do outro.** Procura-se o ponto em que ambos ficam no seu
melhor:

- a segurança não se retira nem se enfraquece para ganhar tempo, e uma proteção não se aceita
  se atrasar a imagem, o som ou o controle quando há outra igualmente segura e mais leve;
- a verificação cara faz-se uma só vez, ao abrir o canal; o que corre a cada imagem ou
  movimento fica leve, sem alocar nem bloquear;
- reescrever bibliotecas é permitido dos dois lados, menos a criptografia: essa vem sempre de
  uma biblioteca auditada. Código nosso que leia dados da rede leva testes com entradas
  partidas e malformadas;
- quem propõe uma mudança num dos pontos diz o efeito dela no outro.

## Regras de segurança e cautela — leia antes de agir

- **Nunca chame `POST /api/hotspot/start` ou `/stop` do painel (nem os
  endpoints equivalentes do `worker`, `/network/wifi-unmanage` e
  `/hotspot/apply`) por conta própria.** Não existem mais scripts de
  shell separados para isso (removidos) — ligar/desligar o hotspot é
  feito só pelo painel/API, e reconfigura o NetworkManager e
  desconecta/reconecta a placa Wi-Fi física do usuário exatamente como
  os scripts antigos faziam. Proponha a ação e peça para o usuário
  confirmar/clicar, ou peça confirmação explícita antes de chamar a
  API diretamente.
- **Nunca rode `docker compose up/down/restart` neste repo sem
  confirmar antes**, especialmente para `hotspot` e `dns-provider`
  (e para os endpoints do painel que fazem a mesma coisa via
  `services/bindnet-worker` — iniciar/parar/aplicar hotspot/DNS pelo painel tem
  o mesmo risco que rodar os comandos direto): isso pode derrubar a
  conexão de rede que outras pessoas/dispositivos estão usando agora.
  `nginx`, `worker`, `backend`, `frontend`, `postgres`
  e `migration` têm menor risco, mas ainda assim confirme.
- **Nunca edite ou apague os volumes Docker persistentes do stack**
  (`nginx_config`, `nginx_ui_data`, `www_data`, `vpn_egress_data`, `vpn_snx_data`,
  `cert_proxy_data`, `admin_data`,
  `postgres_data`, `clover_data`, `blob_data`; os legados `mongo_data` e
  `minio_data` também não se apagam). Esses são os nomes
  lógicos no `docker-compose.yml`; como não há `name:` fixo, o Docker
  Compose cria os volumes reais escopados ao projeto.
  **`postgres_data` é o mais crítico**: guarda a chave privada
  da CA local de gestão de certificados (tabela `ca`, coluna
  `chave_pem`, em `services/bindnet-backend/certificates.go`) — apagar/recriar
  esse volume invalida a CA e todos os certificados já emitidos e
  confiados nos dispositivos do usuário, exatamente como apagar
  `cert_proxy_data` fazia com o antigo `cert-proxy` (removido).
  `cert_proxy_data` ainda existe só como fonte de import único
  da CA legada (`loadOrImportCA`, montado somente leitura em
  `backend`) — não apague, mesmo que pareça obsoleto.
- **Nunca commite `.env`** (contém `WIFI_PASSWORD`, `ADMIN_PASSWORD` e
  outros dados específicos da máquina). Se precisar documentar uma
  variável nova, edite `.env.example`, nunca `.env`.
- Se uma tarefa pedir para "testar" mudanças em
  `services/bindnet-worker/hotspot/entrypoint.sh` ou nos scripts de rede,
  prefira validação estática (`bash -n`, leitura cuidadosa da lógica) a
  rodar de verdade — rodar de verdade exige acesso à placa Wi-Fi real e
  derruba a rede do usuário durante o teste.
- **`services/bindnet-worker` é o único serviço com acesso root-equivalente ao
  host** (`/var/run/docker.sock`, `network_mode: host`,
  NetworkManager). Nunca proponha montar `docker.sock` em `backend` ou
  `frontend`, nem adicionar um endpoint de "exec arbitrário" na API
  interna do worker — toda ação nova ali deve ser uma rota específica
  e validada, igual às existentes.

## Convenções do projeto

- **Desenho: primeiro a proposta, depois o código.** Qualquer alteração ao desenho ou à estrutura de um ecrã (painel,
  portal, programas nativos, app) começa por **1 a 3 propostas** em HTML animado em
  [`docs/propose/designer/`](docs/propose/designer/README.md), e **só se mexe no ecrã verdadeiro depois de o utilizador
  escolher uma**. As propostas são limpas, fáceis de usar, agradáveis, modernas, elegantes, fáceis de entender e de ler;
  seguem o padrão do produto; funcionam o mais perto possível do real; e mantêm todas as funções que o ecrã já tem.
  Regra completa: [admin-panel.md](docs/SoT/admin-panel.md#alterações-de-desenho).
- Scripts shell começam com `set -euo pipefail` (bash) ou `set -eu`
  (`sh`/`services/bindnet-worker/dns/docker-entrypoint.sh`), falham alto com
  mensagem clara e `exit 1` em vez de continuar em estado
  inconsistente.
- Logs e comentários são em **português**, no padrão
  `[nome-do-servico] mensagem` (veja `log()` em cada entrypoint).
  Siga esse padrão em código novo/alterado neste repo, inclusive nos
  logs Go de `services/bindnet-backend` e `services/bindnet-worker/controller`.
- **Configuração operacional (o que o operador ajusta) vai para o
  Postgres, não para o `.env`**: tabelas chave/valor `hotspot_config`,
  `dns_config` e `panel_config`, editadas pelo painel e lidas direto do
  banco por cada serviço no boot. O `.env` fica só para o que é
  infraestrutura/segredo de bootstrap (portas, credenciais de banco,
  `DISCOVER_PORT`, `ADMIN_*`). Antes de criar uma variável de ambiente
  nova, pergunte se ela não deveria ser uma chave numa dessas tabelas.
- Variáveis de ambiente novas (as que realmente forem de
  infraestrutura): sempre com valor padrão sensato via
  `${VAR:-padrao}` quando fizer sentido, documentadas em
  `.env.example` (com comentário explicando obrigatoriedade e efeito)
  e, se alterarem comportamento de negócio, descritas no documento temático
  correspondente em `docs/SoT/`.
- Go em `services/bindnet-worker/controller` não tem dependências externas
  (`go.mod` sem `require`) — mantenha assim a menos que haja motivo forte
  para introduzir uma dependência (por isso a autenticação do backend usa
  HMAC-SHA256 da biblioteca padrão em vez de bcrypt/JWT de terceiros).
  `services/bindnet-backend`
  e `services/bindnet-worker/dns` são a exceção deliberada: `backend` tem
  `github.com/jackc/pgx/v5` (Postgres), `github.com/ostafen/clover`
  (CloverDB, embutida), `github.com/go-webauthn/webauthn` (chaves de acesso do painel),
  `golang.org/x/crypto` (`ssh` e `scrypt`: gateway SSH do
  emparelhamento, sem alternativa na stdlib) e `github.com/coder/websocket` (terminal no
  painel: a stdlib não tem WebSocket e o de `x/net` está abandonado; sem dependências
  próprias); `services/bindnet-worker/dns` (dns-provider) tem `github.com/jackc/pgx/v5`
  (Postgres) e `github.com/miekg/dns`
  (protocolo DNS — a mesma biblioteca em que o CoreDNS é construído).
  Justificativa em todos os casos: não há alternativa razoável de
  stdlib para esses protocolos de rede — não trate isso como
  precedente para adicionar outras dependências sem motivo forte
  equivalente.
- **Nomes de arquivos, funções, variáveis, atributos/campos JSON e
  colunas SQL são sempre em inglês** (ex.: `certificates.go`,
  `loadOrImportCA`, `requireSession`, campo JSON `domain`, coluna SQL
  `common_name`). **Logs e comentários continuam em português**, no
  padrão `[nome-do-servico] mensagem` (ver item acima) — essa é a
  única exceção: identificadores em código são a única coisa em
  inglês, texto voltado a humanos (logs, comentários, mensagens de
  erro, UI do frontend) continua em português. Ao criar/editar
  qualquer arquivo, siga esse padrão em vez de misturar os dois
  idiomas nos nomes.
- `services/bindnet-frontend` segue o mesmo boilerplate `vite_react_shadcn_ts`
  usado nos outros projetos do usuário: Vite + React + TypeScript +
  Tailwind + shadcn/ui (estilo `default`, cor base `slate`) +
  TanStack Query + react-hook-form + zod. Mantenha esse padrão em
  telas novas em vez de introduzir outra biblioteca de UI/data
  fetching.
- **Toda alteração de UI em `services/bindnet-frontend` deve considerar
  responsividade (mobile/tablet/desktop), não só desktop.** O painel é
  operado tanto do computador quanto do celular (ex.: operador
  ajustando o hotspot pelo Wi-Fi do próprio celular). Breakpoints são
  os padrões do Tailwind (`sm`=640px, `md`=768px, `lg`=1024px,
  `xl`=1280px, ver `tailwind.config.js`), e o app já segue estes
  padrões — reuse-os em vez de inventar outros:
  - Grids de cartões/formulário: `grid gap-4 sm:grid-cols-2` (e
    variações `md:`/`lg:` para mais colunas), nunca `grid-cols-N` fixo
    sem variante responsiva.
  - Listas de abas (`TabsList`): `grid h-auto w-full grid-cols-N
    sm:inline-grid sm:w-auto` (ver `HotspotTabsList.tsx`, `Dns.tsx`),
    para não estourar/cortar em telas pequenas.
  - Linhas de cabeçalho/ações lado a lado: `flex flex-col gap-4
    sm:flex-row sm:items-center sm:justify-between` (empilha no
    celular, vira linha no desktop).
  - Tabelas densas (`<Table>` de `components/ui/table.tsx`, que já
    rola horizontalmente via `overflow-auto`): oculte colunas
    secundárias no celular com `hidden sm:table-cell` /
    `hidden md:table-cell` no `TableHead`+`TableCell` correspondentes
    (mesmo índice de coluna nos dois), e reduza texto de botão de ação
    a só ícone abaixo de `sm` envolvendo o rótulo em `<span
    className="hidden sm:inline">` (mantendo `aria-label` no
    `Button` para acessibilidade).
  - Diálogos (`components/ui/dialog.tsx`): `DialogContent` já é
    `w-full max-w-lg` por padrão — ao sobrescrever a largura, use
    sempre `sm:max-w-*` (nunca `max-w-*` sem o prefixo `sm:`), senão o
    diálogo passa da largura da tela no celular.
  - Sidebar/nav (`Sidebar.tsx`/`MobileNav.tsx`) já resolvem
    desktop-vs-mobile (sidebar fixa `sm:flex` + drawer `MobileNav`
    abaixo de `sm`) — não duplique essa lógica em telas novas, reuse o
    `AppLayout` existente.
- Não introduza abstrações, flags ou configuração especulativa para
  cenários que este stack não tem hoje (é uma instalação única, não um
  produto multi-tenant).
- Migrations SQL (`services/bindnet-migration/prisma/migrations/*/migration.sql`)
  são sempre **idempotentes**: `CREATE TABLE IF NOT EXISTS nome_tabela ()`
  sem declarar nenhuma coluna ali (nem `id`), seguido de
  `ALTER TABLE nome_tabela ADD COLUMN IF NOT EXISTS nome_coluna ...`
  para cada coluna, incluindo `id`; índices sempre com
  `CREATE INDEX IF NOT EXISTS`. Constraints que não suportam
  `IF NOT EXISTS` nativamente no Postgres (ex.: `PRIMARY KEY`,
  `UNIQUE`) vão inline na própria cláusula `ADD COLUMN` (que já é
  protegida por `IF NOT EXISTS`), nunca como `ALTER TABLE ADD CONSTRAINT`
  solto. Veja `services/bindnet-migration/prisma/migrations/20260702000000_init_certificates/migration.sql`
  como referência.
- **Nenhum arquivo de implementação pode passar de 150 linhas** (código,
  testes e scripts). É obrigatório, não uma orientação: ao criar ou editar um
  arquivo que passe do limite, divida-o por responsabilidade antes de dar a
  tarefa por concluída. Não vale comprimir linhas nem cortar comentários
  úteis para caber.
- **O código é organizado por domínios, e cada pasta tem no máximo 10
  arquivos** (testes incluídos, subpastas não contam). Quando uma pasta
  chega a 10, crie subdomínios (subpastas com nome de negócio, ex.:
  `hotspot/vouchers/`, `files/relay/`) e distribua os arquivos por eles. Os
  subdomínios podem ter subdomínios, em quantos níveis forem precisos, sempre
  com a mesma regra. Nada de pastas genéricas (`utils`, `misc`, `part2`) só
  para baixar a contagem.
  - Em Go cada subdomínio é um pacote: dependências num só sentido, sem
    ciclos. O pacote pai pode ficar como fachada (rotas e ligação).
  - Exceções: código de terceiros ou gerado (ex.: `snx_install_linux30.sh`,
    `gradlew`), migrations do Prisma e arquivos que a ferramenta obriga a
    ficar na raiz de um serviço (`package.json`, `Dockerfile`, etc.).
  - `make check-structure` lista o que está fora destas duas regras; rode-o
    antes de concluir. Nenhuma alteração pode acrescentar itens à lista.
- **Na raiz do repositório ficam só estes `.md`**: `README.md`, `AGENTS.md`,
  `CLAUDE.md` e `CHANGELOG.md`. Os restantes documentos vão para `docs/`.
- **Separação de responsabilidade é prioridade**: cada arquivo/função/
  componente deve ter um propósito único e claro. Os três serviços Go
  seguem o layout `cmd/<serviço>/main.go` (só o wiring) + pacotes
  `internal/` por domínio — `services/bindnet-backend/internal/{auth,audit,
  workerapi,dns,cert,hotspot,setup,platform/{config,db}}`,
  `services/bindnet-worker/controller/internal/{compose,network,shaping,peer,
  hotspot,trust}`, `services/bindnet-worker/dns/internal/{core,config,store,cache,
  zones,discover,dnsserver,nginx,netdetect}` — e no frontend um
  componente/página por tela. Esse é o modelo a seguir para código novo.
  **Em Go um diretório é um pacote**: símbolos usados por outro pacote
  precisam ser exportados (maiúscula) e as dependências entre pacotes
  `internal/` têm que formar um DAG (sem ciclos de import).
- **Priorize criar funções/componentes reutilizáveis** em vez de
  duplicar a mesma lógica em arquivos diferentes: antes de escrever
  algo novo, procure se já existe uma função/componente/hook
  equivalente no repo (ex.: `requireSession` para proteger rotas,
  `api.get/post/patch/del` no frontend, os componentes em
  `services/bindnet-frontend/src/components/ui/`) e reuse-o em vez de
  reimplementar.

## Compatibilidade entre versões de Bindnets — obrigatório em toda alteração

Todo o código deste projeto é alterado por agentes de IA a pedido do
operador, e o `MIN_COMPATIBLE` (`x-bindnet-compat` em
`docker-compose.services.yml`) é manual: **só os agentes o mantêm correto**.
Por isso, **antes de dar qualquer tarefa por concluída** (mesmo a que parece
não tocar em rede, e mesmo quando outro agente já mexeu nele), o agente tem de
**recalcular** o valor, sem exceções:

1. Veja o que a alteração muda entre dois Bindnets: `/discover/*`,
   `/api/mesh/pairing/*`, troca de ficheiros entre pares, CA remota,
   caminhos `/_bindnet/*` e sites do nginx que os servem, mensagens e campos
   trocados, valores de `version`/`minCompatible`.
2. Decida até que versão para trás o Bindnet alterado continua a funcionar
   com um que não tem a alteração, e vice-versa. Se houver quebra, suba
   `MIN_COMPATIBLE` para a primeira versão que já tem a mudança; senão,
   deixe-o. Prefira mudanças aditivas (campos opcionais, rotas antigas
   mantidas) para não ter de subir.
3. Registe **sempre** a decisão em `docs/SoT/compatibility.md` (Histórico) e numa
   linha `Compatibilidade:` na entrada do `CHANGELOG.md` — «sem impacto no
   protocolo entre nós» também se regista, para ficar claro que foi avaliado.
4. Diga na resposta final ao operador o resultado: `MIN_COMPATIBLE` mantido
   em `vX` ou alterado de `vX` para `vY`, e porquê.

Versões têm **4 segmentos** (`vMAJOR.MINOR.PATCH.BUILD`, ex.: `v1.0.1.0`) no
ficheiro `VERSION`, em `MIN_COMPATIBLE` e nos registos; ao tocar neles,
mantenha esse formato. `MIN_COMPATIBLE` nunca fica acima da versão em uso.

Uma tarefa sem este passo está incompleta. Detalhes, o que conta como
protocolo entre nós e a regra da busca na rede: `docs/SoT/compatibility.md`.

## Como validar mudanças

- Estrutura (150 linhas, 10 arquivos por pasta): `make check-structure`.
- Shell scripts: `bash -n <arquivo>` (sintaxe) no mínimo; para
  mudanças de lógica, releia manualmente o fluxo de
  `services/bindnet-worker/hotspot/entrypoint.sh` — não há suíte de testes
  automatizada neste repo. `services/bindnet-worker/dns` não é mais shell
  script (ver abaixo).
- Go: `go build ./... && go vet ./...` dentro de cada módulo
  (`services/bindnet-worker/controller`, `services/bindnet-backend`,
  `services/bindnet-worker/dns`). Para `services/bindnet-backend` e
  `services/bindnet-worker/dns`, rode `go mod tidy && go mod download` antes —
  ambos têm dependências reais (pgx e outras, ver "Convenções do
  projeto" acima).
- Frontend: `cd services/bindnet-frontend && npm run build` (roda `tsc -b` +
  `vite build`).
- Android: `cd services/bindnet-android && ./gradlew :core:test :app:lintDebug
  :app:assembleDebug` (JDK 17, SDK em `ANDROID_HOME`; ver `docs/SoT/mobile.md`).
- Agente de controle remoto: `cd services/bindnet-remote && cargo fmt --check && cargo
  clippy --all-targets && cargo test`; sem Rust instalado, `kaxf bin build remote-agent`
  compila em Docker. Os testes não tocam no rato nem na área de transferência.
  Não corra o agente com acordos `send` ligados ou `receive` na sessão da pessoa
  sem avisar: o sistema abre pedidos de permissão (ver `docs/SoT/remote-control.md`).
- Migration: `cd services/bindnet-migration && npm install && npx prisma validate`
  valida `prisma/schema.prisma` sem precisar de um Postgres vivo.
- Compose: `docker compose config` para validar sintaxe/interpolação de
  variáveis sem subir nada.
- Antes de considerar uma tarefa em
  `services/bindnet-worker/hotspot/entrypoint.sh` concluída, confirme que as
  regras de `docs/SoT/hotspot-radio.md` (seleção de canal, banda, variáveis obrigatórias)
  continuam válidas — é fácil quebrar a lógica de fallback
  silenciosamente.

## Estrutura rápida

```
docker-compose.yml    # orquestra todos os serviços
.env.example           # template documentado de variáveis (versionado)
.env                    # valores reais da máquina (git-ignored)
services/
  bindnet-frontend/       # React (Vite/shadcn) - UI do painel de gestão
  bindnet-backend/        # Go - API do painel; cmd/backend + internal/{auth,audit,workerapi,dns,cert,hotspot,setup,platform}
  bindnet-desktop/        # Go - programa de PC (cmd/bindnet-desktop) e Bindnet sem Docker (cmd/bindnet-native, internal/native)
  bindnet-remote/         # Rust - agente de controle remoto (rato, teclado, ecrã, som), embutido no desktop
  bindnet-migration/      # Node/TS + Prisma - aplica o schema do Postgres e encerra
  worker/
    controller/             # Go - único com docker.sock/NetworkManager/host; cmd/controller + internal/{compose,network,shaping,peer,hotspot,trust}
    hotspot/                # cria o AP Wi-Fi (create_ap) - shell, não Go
    dns/                    # Go - DNS split-horizon próprio (3 views); cmd/dns-provider + internal/{core,config,store,cache,zones,discover,dnsserver,nginx,netdetect}
```
Cada serviço Go compila o binário a partir de `cmd/<serviço>` (ver
`Dockerfile`: `go build ... ./cmd/<serviço>`). Referências a arquivos Go
neste documento e nos documentos de `docs/SoT/` citam o nome do arquivo (ex.:
`certificates.go`, `hotspot_config_store.go`); o caminho completo agora
inclui o pacote `internal/` correspondente (ex.:
`services/bindnet-backend/internal/cert/certificates.go`).
`postgres` é uma imagem oficial
configurada só no `docker-compose.yml`/`.env`, sem pasta própria em
`services/`.

## Submódulos

Cada `services/bindnet-<serviço>` é um submódulo com o repositório público
`manoxum/bindnet-<serviço>`, o seu `AGENTS.md` e o seu `README.md`.

- Clonar com `git clone --recurse-submodules`; num clone existente,
  `git submodule update --init`.
- Uma alteração num serviço tem duas partes: commit e push dentro do submódulo e
  depois commit do ponteiro no repositório principal. O ponteiro nunca aponta
  para um commit que não foi enviado.
- O nome da pasta é sempre igual ao nome do repositório.

## Painel de testes

Ao implementar, corrigir ou pedir algo, atualize o catálogo do painel de testes
(`services/bindnet-backend/internal/testboard/catalog/`, ver o README do backend) no mesmo commit.

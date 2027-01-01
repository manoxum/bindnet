# Workstate: latência, segurança e consumo

Ponto de partida para a próxima sessão. Ler primeiro [AGENTS.md](AGENTS.md) e depois este ficheiro; não é
preciso o histórico da conversa. Atualizar as secções «Estado» e «Próximos passos» no fim de cada sessão.

## Emparelhamento entre Homex e Finanças (2027-01-01, em curso)

**Causa encontrada num lado:** o segundo destino do teste de NAT era a porta UDP 53, que a rede deste computador deita fora:
«não sabido», logo nunca varria portas. **Corrigido** no `bindnet-backend` (`pairing/punch`), instalado num dos lados, onde o
diário passou a «sabido: true». **Por provar:** que isto resolve o encontro. Nos dois diários, no período visto, ninguém
procurava o outro (só respondiam). **Falta:** instalar no outro lado; com «Encontrar pelo ID» nos dois, pedir o
emparelhamento a partir do lado estável e ler os dois diários.

## Rato preso no UAC e no ecrã bloqueado (2027-01-01)

**Causa**, reproduzida num Windows real com um UAC de ensaio: o agente mandava o rato para casa ao aparecer o ecrã seguro, mas
aceitava logo a entrada seguinte (mais de 20 em 41 s) num ecrã onde o Windows lhe recusa tudo (erro 5). **Corrigido** no
`bindnet-remote` (`hub/blocked`). O serviço `BindnetUac` não estava ativado nesse Windows: sem autorização o rato não entra,
e com ela responde ao UAC.

**Ensaiado em Windows real com a versão instalada:** sem autorização, entradas recusadas durante o UAC e a primeira aceite 1 s
depois de ele sair; com `enable-full`, um UAC controlado à distância (184 gestos aceites, 0 recusados). **Falta:** ensaiar o
ecrã bloqueado (Win+L), a latência antes e depois, e atualizar o computador que controla.

## Encontro entre Bindnets sem gateway e Windows bloqueado (2027-01-01)

**Porque nunca ligava.** Diário do backend deste computador, 06:16–08:13: a DHT funcionou (o outro anunciou-se e foi
lido), mas 80 furos expiraram com «nada chegou de lá» (41 para a porta 31779, 39 para a 31780). O conntrack mostrava este
lado a sair pela porta certa. As portas caem todas no mesmo bloco de 512 (31744–32255): **forte indício, não prova**, de
CGNAT simétrico do lado de Finanças. Os ensaios davam esse caso por impossível.

**O que se fez.** Varredura de portas, procura pela malha e reencontro pelo ID: ver `docs/SoT/find-by-id.md`. Provado em
memória, com o NAT do Linux (bloco de 512, portas ao acaso: 7,7 s) e com quatro nós inteiros. **Falta a prova real**
entre Homex e Finanças. Se falhar, ler nos dois Windows `C:\ProgramData\Bindnet\logs\backend.log` (como administrador) a
linha «NAT deste computador: outra porta a cada destino». Se der `true` nos dois, só a malha ou um gateway resolvem.

**UAC e ecrã bloqueado.** O serviço `BindnetUac` nunca tinha sido ativado no Homex (só se ligava por linha de comandos) e o
ecrã bloqueado estava fora do desenho. Agora autoriza-se na janela do programa: ver `docs/SoT/uac-control.md`.

**Revisto** (latência e segurança) e corrigido. Volta da ligação direta igual antes e depois (0,09–0,14 ms contra 0,08–0,14 ms).

**Instalado** neste computador em 2027-01-01 09:12 (só o contentor do backend; imagem anterior em
`bindnet-previous-backend:2027-01-01-0911`). NAT deste computador: estável, por isso é daqui que a varredura parte.

**Por fazer, por esta ordem:** (1) procurar daqui o ID de Finanças, que pode continuar com a versão antiga; (2) instalador do Windows, compilado pela sessão
«Controle assimétrico com Homex» — é lá que o Rust e o C# se compilam a sério pela primeira vez; (3) com o utilizador à
frente, ensaiar UAC e bloqueio no Homex: o primeiro a ver é se o `agent.log` diz «canal do bindnet-uac recusado»;
(4) procurar pelo ID entre Homex e Finanças. Alterações de outra sessão por gravar: `contentstore/categories.go` e as
entradas «Consumo do PostgreSQL» no CHANGELOG e em `compatibility.md`.

## Migração da base de dados: PostgreSQL → SQLite (2026-12-31, decidido avançar por fases)

Avaliação completa em `/home/zootakuxy/Downloads/analize-db-migration.md` (116 linhas de ensaios e matriz ponderada)
e segunda opinião em `gpt-response.md`: **SQLite** (`modernc.org/sqlite`, sem cgo) vence com 84/100, à frente de
bbolt (78), LMDB (75), PostgreSQL (64). Não é o mais rápido — ganha por reaproveitar o SQL existente (chaves
estrangeiras, índices parciais, transações) sem reescrever tudo para chave/valor. Ganho esperado: ~35 MB de memória,
só na última fase (quando o contentor `postgres` sai).

**Plano faseado (secção 12 do relatório), por esta ordem — nunca a fase seguinte sem a anterior medida:**
0. Amostragem do hotspot numa transação por ciclo (hoje é uma confirmação por dispositivo por segundo); rotas de
   descoberta só gravadas quando mudam (hoje apaga+reinsere a cada 5 s); `.env` mínimo para o `dns-provider` (hoje
   recebe tudo, incluindo o que não precisa). Ganha já, independente da troca de motor.
1. Camada `embedded` (interface `Store` por domínio: `View`/`Update`/`Backup`), migrações embebidas no binário.
2. Domínios de bloqueio em ficheiro próprio, fora da base.
3. `dns-provider` e `hotspot` com base própria (`dns.db`) e instantâneos só de leitura do `backend`.
4. Restantes áreas por grupos; CA, certificados e emparelhamentos por último.
5. Auditoria e rasto de crédito saem da CloverDB (parada, sem manutenção).
6. Só aqui sai o `postgres`/`migration`/`pgx` — é onde se ganha o grosso da memória. Volume `postgres_data` guarda-se.

**Antes de implementar fases 1+:** a segunda opinião (`gpt-response.md`) pede uma revisão crítica da arquitetura
proposta (3 bases SQLite separadas) — perguntar se não é fragmentação a mais antes de avançar para lá.

**Riscos a não esquecer:** um só escritor no SQLite (transação longa de sincronizar listas pararia a amostragem);
segredos em claro na base (CA, senhas, vouchers) continuam problema **com qualquer motor**, corrigir à parte
(secção 8.2); nunca testado corte de corrente real, Windows/macOS reais, nem carga real do Bindnet — fases 3+ só
depois de confirmado em máquinas reais. `MIN_COMPATIBLE` não muda: é persistência local, nunca atravessa o protocolo
entre nós.

### Fase 0 — implementada (2026-12-31)

As três mudanças, desenhadas e aprovadas antes de mexer em código (ver histórico desta secção):

1. **Amostragem do hotspot numa transação por ciclo**
   (`bindnet-backend/internal/hotspot/usage/sampling/loop.go`, `device.go`): `sampleHotspotUsageOnce` abre uma
   só `*sql.Tx` por tick (1s) e só a confirma no fim, em vez de cada escrita (velocidade, sessão, limites
   efetivos) confirmar sozinha. Usei a interface `dbtx.Querier` que já existia em
   `internal/hotspot/store/dbtx` (cumprida por `*sql.DB` e `*sql.Tx`) — **não criei uma nova**, já havia este
   padrão em `credit/ledger` e `profilestore`, só faltava chegar à amostragem. Larguei a assinatura de
   `trafficstore.RecordDeviceUsage/RecordGlobalUsage`, `sessionstore.IncrementConsumption`,
   `profilestore.EffectiveDeviceLimits/DeviceProfileID/GetProfileLimits` e `limitstore.GetDeviceLimits` de
   `*sql.DB` para `dbtx.Querier` (mudança que nunca quebra quem já as chama com `*sql.DB`, por ser mais
   permissiva).
   **Reduzi o alcance do desenho original**: `quota.ReconcileDevice/ClearStaleBlock`,
   `timelimit.ReconcileDevice/ClearStaleBlock` e `credit.ReconcileDevice` ficaram de fora da transação
   partilhada — só escrevem quando um limite é cruzado (bem mais raro que a cada segundo) e misturam chamada ao
   `worker` (HTTP) com escrita (`credit/ledger.Debit` grava também no Mongo via `credittrace`) — juntar isso
   a uma única transação Postgres era um risco bem maior que o ganho, fora do que foi pedido. Continuam a
   escrever direto em `db *sql.DB`, como antes.
   Medição ao vivo (2026-12-31, autorizada): contentor Postgres descartável à parte (nunca o real), migrações
   aplicadas pelo `bindnet-migration`, derrubado logo a seguir. Teste novo
   `internal/hotspot/usage/sampling/loop_db_test.go` (gated por `BINDNET_TEST_DATABASE_URL`, como os outros
   `_db_test.go` do repositório) mede `pg_stat_database.xact_commit` para um ciclo com 5 dispositivos: **45
   confirmações no estilo anterior, 5 no atual** (repetido 4 vezes, sempre estável). A diferença residual de
   `~4-5` no estilo novo é o custo fixo de abrir a ligação (cada fase do teste abre a sua própria, para o
   Postgres não ficar com a estatística da sessão por enviar à memória partilhada) — descontando isso, o
   trabalho real cai de `~41` confirmações para `1`, como esperado (sobe com mais dispositivos no estilo
   anterior, fica sempre em `1` no atual). Nota técnica (só para quem for mexer nisto outra vez):
   `pg_stat_database.xact_commit` só fica visível de fora depois da ligação ficar parada ou desligar — lendo
   pela mesma ligação que escreveu, logo a seguir, o valor parece não mudar nada (confundiu a primeira
   tentativa de medir).
2. **Rotas de descoberta só gravadas quando mudam**
   (`bindnet-worker/dns/internal/discover/poll.go`, novo `persist.go`): `persistSnapshot` compara uma
   impressão digital do conjunto de rotas (`fingerprintRoutes`, ordenada por domínio, **ignorando `LastSeen`**
   de propósito — confirmei que quem decide "stale" usa sempre o snapshot em memória, nunca relê a base depois
   do arranque, por isso ficar com `last_seen_at` um pouco atrasado na base é inofensivo no pior caso) com a
   última gravada; só grava de novo se mudou, ou se já passaram 60s (`persistHeartbeat`, rede de segurança)
   desde a última gravação. Testes novos sem base (`internal/discover/persist_test.go`): impressão digital
   ignora `LastSeen` e a ordem de entrada, deteta mudança real, `shouldPersist` nos três casos.
   Medição: antes, `DELETE`+reinserção da tabela inteira a cada 5s, sempre; depois, só quando muda — num Bindnet
   parado (sem mudanças de rota), cai de 12 escritas/minuto para 1 (o heartbeat).
3. **`.env` mínimo para o `dns-provider`** (`docker-compose.services.yml`): tirei o `env_file:` que injetava o
   `.env.main` inteiro; `environment:` passa a listar só o que `bindnet-worker/dns` lê de verdade (levantado no
   código: `POSTGRES_*`, `BASE_DOMAIN`, `DNS_LOCAL_TLDS`, `DOMAINS`, `DISCOVER_NODE_NAME`,
   `DISCOVER_REMOTE_ROUTES` — importação única legada para `dns_config`, mantida por segurança —,
   `HOST_SOURCE_CIDR`, `COREDNS_WAIT_TIMEOUT`, `GOGC`, mais o que já estava explícito). Confirmado com
   `docker compose -f docker-compose.services.yml config` (só renderiza, não liga nada): no `.env.main` desta
   instalação, isto tira do contentor `dns-provider` seis segredos de outros serviços que ele nunca lê —
   `ADMIN_PASSWORD` (painel), `MONGO_PASSWORD`, `MINIO_ROOT_PASSWORD`, `REDIS_PASSWORD`, `VPN_EGRESS_TOKEN` e
   `KXF_LOCAL_SIGN_TOKEN_BINDNET` (assinatura KaxaFirme) — sem mudar nenhum valor que ele de facto usa.

`go build`/`go vet`/`go test ./...` sem falhas em `bindnet-backend` e em `bindnet-worker/dns`; `gofmt -l`
limpo nos ficheiros tocados; limites do `AGENTS.md` conferidos nos dois repositórios (nenhuma violação nova).
`MIN_COMPATIBLE` mantido em `v1.0.1.0`: nada disto muda uma mensagem entre nós — é só como e quando se escreve
localmente.

### Fase 1 — desenho (2026-12-31, por implementar; só desenho, sem código)

Antes de desenhar a camada, a revisão crítica que faltava (pedida no `gpt-response.md` do utilizador: "será que
precisamos realmente de três bases SQLite... ou podemos ter uma arquitetura ainda mais simples?").

**Revisão crítica da proposta de 3 bases (`core.db`, `history.db`, `dns.db`)**

- **`history.db` separada de `core.db`: não convence.** O argumento original era só "perda tolerável" — mas isso
  não pede um ficheiro à parte, pede `synchronous=NORMAL` nas tabelas de histórico (ou até na ligação toda, já
  que o `backend` é o único a escrever lá) e `VACUUM`/retenção próprios. Duas ligações SQLite no mesmo processo
  para o mesmo domínio (CA, emparelhamentos, hotspot, auditoria — tudo dono do `backend`) só multiplica
  `busy_timeout`, `PRAGMA` e código de abertura, sem separar nada que precise de dono diferente. Juntar num
  `core.db` só, com `synchronous=FULL` para as tabelas insubstituíveis e `NORMAL` nas restantes (o SQLite aplica o
  `synchronous` à ligação, não por tabela — ou se separar, por ser mesmo preciso um modo diferente, mas sem
  pretender isso como "isolamento de domínio", já que o dono é o mesmo processo).
- **`dns.db` separada: convence, mas não por isolamento — por processo diferente.** Aqui sim há um dono distinto
  (`dns-provider`, processo à parte, container à parte) com o requisito de segurança já identificado na secção 8
  do `analize-db-migration.md`: nunca lhe dar a base com a CA. Isso só se resolve com ficheiros diferentes (ou um
  SQLite de only-read via instantâneo, que é o desenho já proposto). Fica confirmado: **2 bases, não 3** —
  `core.db` do `backend` (tudo o que hoje está no Postgres principal, incluindo o que seria `history.db`) e
  `dns.db` do `dns-provider`. O ficheiro próprio de domínios de bloqueio (secção 10 do relatório) fica fora de
  SQL de qualquer forma — isso mantém-se um ficheiro à parte, já decidido no relatório original.
- **`hotspot` (shell) não devia escrever em SQL nenhum.** Hoje grava `hotspot_channel_history` via `psql`
  diretamente — single ponto que já é estranho mesmo no Postgres atual (um script shell com acesso de escrita à
  base principal). A proposta do relatório ("ficheiro próprio do histórico de canais") resolve isto sem precisar
  de outra base SQL: um ficheiro de texto/JSON append-only que o `backend` lê por rota, não SQL. Mantém-se.
- **Conclusão da revisão:** arquitetura final simplificada para **2 bases SQLite** (`core.db` no `backend`,
  `dns.db` no `dns-provider`) + ficheiros próprios (domínios de bloqueio, histórico de canais do hotspot) — não 3.
  Isto reduz exatamente o risco apontado pelo GPT ("fragmentação excessiva"): só há duas fronteiras de
  consistência entre bases, e ambas já correspondem a processos diferentes (nunca a uma operação que precise de
  atravessar as duas numa só transação — confirmado: nenhuma rota hoje escreve em simultâneo dados do `backend` e
  do `dns-provider`, eles comunicam por rota HTTP/instantâneo, nunca por transação SQL partilhada).

**Camada `embedded` — interface por domínio**

```go
// internal/platform/embedded (novo pacote, backend; o dns-provider ganha o seu próprio, menor)
type Store interface {
    View(ctx context.Context, fn func(Reader) error) error
    Update(ctx context.Context, fn func(Writer) error) error
    Backup(ctx context.Context, dst io.Writer) error
}
```

- Reader/Writer por domínio (não um genérico): ex. `hotspot.Store` com `RedeemVoucher`, `RecordUsage(lote)`,
  `EffectiveDeviceLimits`; `mesh.Store` com `ReplaceRoutes`, `SaveTunnel`; cada um só com os métodos que o
  domínio já usa hoje (olhar para o que `database/sql` já faz, não inventar operações novas — como manda o
  `AGENTS.md`, "procure o que já existe e reutilize-o").
- **`dbtx.Querier` (já existente, usado na Fase 0) é a ponte**: tanto `*sql.DB`/`*sql.Tx` do Postgres como a
  futura ligação SQLite (`*sql.DB` do `modernc.org/sqlite`, que também é `database/sql`) satisfazem a mesma
  interface — é por isto que a Fase 0 (agrupar em transação) já vale com qualquer motor por baixo, e por isto que
  os testes `*_db_test.go` existentes (cerca de 40, por `[estimado]` do relatório) podem correr contra os dois
  motores sem reescrever a lógica de domínio, só a ligação.
- Migrações embebidas no binário (`embed.FS` com os `.sql` existentes, adaptados): substituem o `migration`
  (Prisma) e o executor próprio do nativo (`winserver/migrate.go`) por um só caminho, com número de versão na
  própria base e uma transação por ficheiro — nunca aplicar duas vezes, nunca recuar sem o modo `return` descrito
  na secção 11.2 do relatório.
- **Ordem de implementação sugerida** (ainda sem tocar em código): (1) pacote `embedded` com a interface e as
  migrações embebidas, correndo já contra Postgres (prova que a interface não depende do motor); (2) escolher o
  controlador SQLite (`modernc.org/sqlite`, sem cgo, já está no `go.mod` do backend — ver questão em aberto nº 2
  abaixo sobre memória vs. `mattn`/cgo) e abrir uma ligação de ensaio; (3) um domínio pequeno primeiro (ex.
  `hotspot/store/dbtx` já isolado) a correr nos dois motores, testes iguais; só depois os restantes, por grupos,
  como a Fase 4 do plano já prevê — CA, certificados e emparelhamentos sempre por último.
- **Não entra ainda nesta fase**: trocar o motor de verdade, tirar o Postgres, cifrar segredos em repouso (é um
  ganho de segurança à parte, que vale com qualquer motor — ver secção 8.2 do relatório, ainda por fazer), nem o
  `dns-provider`/`hotspot` com base própria (isso é a Fase 3, depois de medir o DNS, Fase 2).

**Questões em aberto que a Fase 1 ainda não resolve** (herdadas do relatório, continuam válidas): tamanho real da
base numa instalação em uso; `modernc` vs. `mattn` (memória sob carga vs. cgo); se o débito de crédito aceita
contadores em memória gravados a cada 10-15 s; onde guardar a chave que cifra segredos em cada sistema.
`MIN_COMPATIBLE`: sem impacto — persistência é local a cada nó, nunca protocolo entre Bindnets (confirmado outra
vez, como na Fase 0).

## PRIORIDADE MÁXIMA (2026-12-31): "Parar" não para o Bindnet

Relatado pelo utilizador com captura de ecrã: parou o Bindnet pela janela nativa ("Parado", botão "Iniciar" a
aparecer) e **todas as ligações continuaram estáveis** - hotspot, controlo remoto, visibilidade na malha para
outros nós, tudo continuou como se nada tivesse parado. Isto é um problema de segurança: parar tem de desligar
tudo, e o nó deve desaparecer completamente para os outros nós.

Pista inicial (ver `bindnet-desktop/internal/watch/watch.go:116` `Control()` → `Stack.Control(ctx, action)`): o
botão só controla a pilha (Docker ou nativa: backend/postgres/hotspot/etc.), nunca o agente Rust
(`bindnet-remote`), cujo ciclo de vida é separado ("só acaba com o programa", por `AGENTS.md`). Esse agente mantém
as ligações P2P e a presença na malha mesmo com a pilha parada - suspeita principal, por confirmar.

**Pedido do utilizador, em todas as plataformas (Windows, Linux, Android, Docker, web):**
1. "Parar" tem de desligar tudo: hotspot, ligações, controlo remoto, e tirar a visibilidade do nó na malha para os
   outros (desaparecer por completo, não só ficar "offline" num estado que os outros ainda veem).
2. Paragens parciais, à escolha: só hotspot, só controlo remoto, encerrar todas as ligações, entre outras.

Entregue ao próximo co-dev livre como máxima prioridade: primeiro confirmar a causa exata (o agente Rust continua
vivo e a responder? os outros nós têm um estado em cache que não expira? o hotspot Docker realmente para?), depois
desenhar o "parar completo" e as paragens parciais, confirmar o desenho antes de implementar em todas as
plataformas.

### 2026-12-31: causa confirmada e corrigido (Linux, Windows, Docker, web local)

**Causa exata:** `go a.remote.Run(ctx)` (`cmd/bindnet-desktop/app.go`) arranca uma vez com o `ctx` do programa
inteiro, nunca com o da pilha; "Parar" só chamava `Stack.Control`/`native.Control` (Docker/systemd), que nunca
tocam no agente Rust. Além disso `internal/remote/agent.go::Run()`, num erro de ligação genérico (exatamente o
que acontece quando o backend para), nunca limpava `a.nodes`/`a.tunnels`/`a.sound` - por isso `supervise()` nunca
via `any=false` e o processo nunca era fechado nem deixava de se relançar sozinho.

**Correção:** quatro ações novas em `app.Service()` (`bindnet-desktop/cmd/bindnet-desktop/app.go`), chamadas pela
mesma ação "service" que a UI já usava:
- `halt` ("Parar", o botão existente): fecha a pilha **e** o agente Rust (`Agent.Halt()`,
  `internal/remote/halt.go`), que larga o processo, esquece os acordos em cache e **persiste em disco**
  (`remote-halted` na pasta do agente) para não voltar a arrancar sozinho nem depois de o `bindnet-desktop`
  reiniciar - confirmado por teste (`TestHaltSurvivesARestart`, `internal/remote/remote_test.go`).
- `remote-stop`: só `Agent.Halt()`, sem tocar na pilha.
- `hotspot-stop`/`hotspot-start`: só o serviço `hotspot` (`Stack.ControlService`/`native.ControlService`), sem
  tocar no resto.
- `end-all-sessions`: nova mensagem IPC `Ask::EndAll` (Rust, `hub/end_all.rs`) que avisa cada par
  (`VIEW_INFO{close:true}`, enquanto o canal ainda está aberto) antes de largar a ligação (`self.lose(id)`); não
  muda nenhum acordo, uma sessão larga reconecta-se sozinha a seguir.

Implementado em `bindnet-desktop` (Go) + `bindnet-remote` (Rust, revisto pelo Guardião antes de tocar em
`hub/mod.rs`/`ipc/mod.rs`) + três UIs: Linux (`pages/settings/page.py`, `pages/start/stack.py`), Windows
(`Settings.cs`, `Stack.cs`, compilado via Docker: sem avisos nem erros) e o painel local do programa
(`internal/panel/static/service.js`, a "janela" que o Linux/Windows/macOS sem GTK mostra num browser).

**Testado:** `go build/vet/test ./...` e `cargo fmt/clippy/test` limpos (425 testes Rust, 0 falhas); teste novo
de persistência do `halted` através de um "reinício" simulado do `bindnet-desktop`; o binário Rust real,
corrido à mão com uma configuração de ensaio e um `endAll`, aceita a mensagem sem cair e fecha de forma limpa ao
fechar a entrada. **Não testado contra um Bindnet completo (Docker) de ensaio**: a única pilha Docker acessível
agora é a do utilizador, a correr a sério (`bindnet-hotspot-1` etc. já no ar) - parar/ligar o hotspot mexe na
placa Wi-Fi real e pede confirmação por regra (`AGENTS.md`), por isso `hotspot-stop`/`hotspot-start` ficam por
confirmar numa pilha descartável antes de se dar o trabalho por fechado nessa parte.

**Android fica de fora desta funcionalidade, de propósito:** o telemóvel nunca é o que corre "o Bindnet" desta
máquina (Docker/systemd) - ele só liga-se como nó. Não há "Parar o Bindnet" para pedir no telefone; o que lá
existe é sair da sessão ou desativar o emparelhamento, já coberto por outras funções.

**Painel web (`bindnet-frontend`):** investigado e confirmado que não tem nem pode ter este botão - fala só com
`/api` do backend central (multi-nó), e o backend nunca teve acesso ao `docker.sock` desta máquina nem corre
nela com os privilégios para tal (`AGENTS.md`: "o backend nunca monta docker.sock"). Quem teria de parar a pilha
desta máquina é sempre o `bindnet-desktop` local, por isso a peça "web" desta entrega é o painel local do
programa (acima), não o `bindnet-frontend`.

**Compatibilidade entre Bindnets:** `Ask::EndAll` é uma mensagem IPC local (programa ↔ seu próprio agente
Rust, no mesmo computador) - nunca atravessa a rede nem o protocolo entre dois Bindnets. As quatro ações novas em
`app.Service()` também são só locais (painel do programa ↔ o seu próprio backend, que já falava com ele).
**MIN_COMPATIBLE mantido**, sem impacto no protocolo entre nós.

**Interface revista e implementada (2026-12-31):** a primeira versão pôs 4 ladrilhos lado a lado ("Parar", "Só o
remoto", "Só o hotspot", "Encerrar ligações") no cartão "Bindnet" das Definições/Settings - o utilizador achou
que ficava feio/sobrecarregado, em todas as plataformas. Revertido para um só botão "Parar", que agora abre um
diálogo único com as 4 opções empilhadas lá dentro, na ordem aprovada: "Parar tudo" (predefinida/primeira), "Só
o remoto", "Só o hotspot", "Encerrar ligações", "Cancelar" (sempre por último):
- Linux: `core/dialogs.py` ganhou `choose()` (`Adw.AlertDialog` com uma resposta por opção); `pages/start/stack.py`'s
  `halt()` usa-o.
- Windows: `forms/Dialog.cs` ganhou `FormDialog.Choose()` (ao lado do `Confirm()` existente, mesma classe - um
  botão empilhado por opção); `pages/start/Stack.cs`'s `Halt()` usa-o. Compilado via Docker: sem avisos nem erros.
- Painel local (`internal/panel/static/`): `dom.js` ganhou `choose()` (modal com uma pilha de botões, `.column`
  nova em `app.css`); `service.js`'s `halt()` usa-o.

As funções Go/Rust por trás (`halt`, `remote-stop`, `hotspot-stop`/`hotspot-start`, `end-all-sessions`) não
mudaram - só a ligação da interface. Sem impacto de compatibilidade (interface local pura).

**Aviso importante sobre `docker system prune` (2026-12-31, por pedido do utilizador):** "Parar"/"halt" só faz
`docker compose stop` (`AGENTS.md`: "nunca recria contentores nem toca em volumes") - os contentores do Bindnet
ficam parados, não removidos, e um `docker compose start`/"Iniciar" a seguir funciona normalmente. **Mas isto não
protege de um `docker system prune` ou `docker container prune` à parte**, feito por outro motivo: o Docker
remove **todos** os contentores parados por omissão, sem exceção para o Bindnet, e não há forma de "marcar" um
contentor como protegido - só filtrar o que o prune *apanha*. Quem quiser correr prune sem afetar o Bindnet
parado, filtra pela etiqueta que o Compose já põe sozinho:
`docker container prune --filter "label!=com.docker.compose.project=bindnet"` (ou o nome do projeto, se for
outro - `docker compose ls` diz qual). Decisão do utilizador: só avisar/documentar (este parágrafo), sem mudar
"Iniciar" para recriar contentores em falta - isso quebraria a regra "nunca recria contentores" do `AGENTS.md`
do `bindnet-desktop`.

### 2026-12-31: "Parar" derrubava o contentor do hotspot (perdia-o ao primeiro `docker prune`), corrigido

Relatado pelo utilizador: perdia o contentor do hotspot com frequência porque `hotspot-stop` e "Parar tudo"
faziam `docker compose stop hotspot` por baixo (`Stack.ControlService`) - o contentor ficava `Exited`, e um
`docker prune` a seguir (para libertar espaço) apanhava-o como qualquer outro parado, sem exceção possível (ver
aviso acima). Pedido: "Parar" nunca deve parar o contentor do hotspot, só o serviço interno (o ponto de acesso),
que o `bindnet-backend` já sabe ligar/desligar pela sua própria API sem tocar no Docker
(`internal/hotspot/handler.go`'s `/hotspot/start`/`/hotspot/stop`, que fala com o worker).

**Correção, em três partes:**
1. `hotspot-stop`/`hotspot-start` (`bindnet-desktop/internal/watch/hotspot.go`, `ControlHotspot`) passaram a
   chamar essa API (`POST /hotspot/start|stop`) em vez de `Stack.ControlService`/`native.ControlService` - o
   contentor ou a unidade systemd nunca mais param por aqui, só o software do ponto de acesso lá dentro.
2. "Parar tudo" (`app.Service()`'s `"halt"`): desliga primeiro o hotspot pela mesma API
   (`Watcher.ControlHotspot(ctx, "stop")` - tem de ser antes, porque essa chamada precisa do `backend`, que é um
   dos serviços a seguir parado) e só depois para o resto, com um `Stack.ControlExcept(ctx, "hotspot")`/
   `Watcher.ControlExcept` novos (`internal/stack/stack.go`, `internal/watch/watch.go`) que nunca incluem
   "hotspot" na lista a parar - em Docker, `docker compose stop <resto, sem hotspot>` (nunca sem argumentos: é
   exatamente o bug de origem); sem Docker (systemd), `native.States`/`UnitName` dão a lista de unidades e
   `controlNativeExcept` (`internal/stack/native.go`) para cada uma pelo nome, **nunca nomeando
   `bindnet.target`** - cada unidade gerada leva `PartOf=bindnet.target` (`internal/native/units.go:54`), por
   isso parar o alvo arrastaria o hotspot consigo mesmo fora da lista explícita; o alvo fica "ativo" mas
   incompleto, o único resultado correto dado essa relação. Em `serverInstalled()` (Windows/macOS sem Docker)
   não há hotspot separável, por isso "Parar tudo" aí continua a parar tudo, sem mudança.
3. Recuperação do contentor (`recoverHotspotContainer`, `internal/watch/hotspot.go`): antes de ligar o hotspot
   pela API, se o serviço Docker "hotspot" existir na lista mas não estiver a correr (por exemplo, um
   `docker prune` de antes desta correção já o tinha parado), chama primeiro `Stack.ControlService(ctx,
   "hotspot", "start")` para o repor - só então a API tem a quem falar. Não tenta nada se o serviço "hotspot"
   não aparecer de todo na lista (instalação sem Docker, ou contentor mesmo removido, não só parado): recriar
   contentores continua fora de questão (`AGENTS.md`).

`Stack.ControlService`/`native.ControlService` (as funções antigas, que faziam `docker compose stop/start
hotspot` diretamente) ficaram no código, sem mais chamadores do `hotspot-stop`/`hotspot-start`, porque são
exatamente a base da recuperação do ponto 3.

**Testado:** `go build/vet/test ./...` limpos em todo o `bindnet-desktop`. **Por confirmar num `bindnet-native`
de ensaio real**: esta máquina não tem instalação nativa (systemd) do Bindnet para testar o comportamento do
`PartOf=bindnet.target` ao vivo (`systemctl list-units bindnet-*` não devolve nada aqui) - falta esse teste antes
de dar o caminho nativo por fechado, como já tinha acontecido com o resto do "Parar".

**Compatibilidade entre Bindnets:** tudo local (painel ↔ o seu próprio `backend`/Docker/systemd desta máquina) -
nenhum protocolo entre nós tocado. **MIN_COMPATIBLE mantido.**

### 2026-12-31: captura de ecrã no Windows parava com DXGI_ERROR_DEVICE_REMOVED

Relatado ao vivo, a meio de uma sessão real: a placa gráfica foi removida/reiniciada pelo controlador
(DXGI_ERROR_DEVICE_REMOVED 0x887A0005 ou DEVICE_RESET 0x887A0007 - troca de GPU híbrida, suspensão, reinício do
controlador) e a captura (`bindnet-remote/src/screen/win/run.rs`) propagava o erro e morria, sem recuperar:
quem via o ecrã ficava com a sessão parada sem forma de a retomar sem reabrir tudo.

**Correção:** `device.rs` ganhou `is_device_lost()` (confere o HRESULT contra DEVICE_REMOVED/DEVICE_RESET e
também DEVICE_HUNG, da mesma família); `run.rs`'s `video()` passou a ser um laço externo que, ao apanhar esse
erro específico de `play()` (a função nova com o corpo antigo: cria device+capture+encoder+converter), espera
700 ms fixos e tenta de novo, sem limite de tentativas (o caso é raro e não cresce sozinho); outros erros continuam
a propagar e a fechar a sessão como antes. `rooms`/`sent`/`start` sobrevivem às tentativas - a linha do tempo das
imagens não recua. `cargo fmt/clippy/test` limpos (425 testes, 0 falhas); compilação cruzada dos 5 alvos via
`docker build .` confirmada (Linux amd64/arm64, Windows amd64, Darwin amd64/arm64, todos com saída). **Por
testar numa máquina Windows real** (forçar o HRESULT numa build de ensaio, já que não dá para pedir ao
controlador que reinicie a placa a propósito) e medir latência/qualidade antes/depois, como manda o
`AGENTS.md` do `bindnet-remote` - nunca na máquina em uso real.

**Compatibilidade:** recuperação interna ao fio de captura deste processo, sem tocar em `src/wire`/`src/ipc`/
`src/tunnel`. **MIN_COMPATIBLE mantido**, sem impacto no protocolo entre nós.

**Porque é que fechar e reabrir "Ver ecrã" não ajudava antes desta correção:** confirmado em
`src/screen/cast/mod.rs` (`Casts::join()`) que um pedido novo com os mesmos parâmetros (`width`/`fps`/`rate`/
`pointer` → a mesma `Key`) só se junta a uma captura já viva com essa chave, sem chamar `share()`/`video()` outra
vez. Combinado com um bug estrutural à parte em `src/screen/stream/mod.rs` (`share_source()`: quando a captura
morre, a tarefa fica presa de propósito num `std::future::pending().await` em vez de fechar o canal, por isso
`runner::run()` nunca vê o fim e nunca limpa os `seats`) isto cria uma "Cast" viva-mas-morta que um reabrir
não resolve. A correção do DEVICE_REMOVED evita esta armadilha **só para este caso** porque nunca sai de
`video()`/`play()` nem deixa a thread morrer - a mesma ligação recupera-se sozinha, sem precisar que ninguém
reabra nada.

**Tarefa nova, prioridade normal, para o co-dev tratar depois (não mexido agora, fora do pedido desta entrega):**
para qualquer OUTRO erro fatal de captura (não DEVICE_REMOVED/RESET/HUNG), a "Cast" fica zombie para sempre -
`runner::run()` guarda um `Arc<Cast>` forte enquanto espera por `media.recv()`, que nunca devolve `None` porque
`share_source()` nunca larga o `output`; por isso a contagem forte nunca chega a 0 e `live.retain(...)` nunca a
limpa. Sintoma: depois de um erro fatal diferente, fechar e reabrir "Ver ecrã" com os mesmos parâmetros fica
preso sem imagem nenhuma até o processo `bindnet-remote` reiniciar por completo. Precisa de desenho próprio
(fazer `share_source` largar `output`/terminar de facto ao falhar, em vez de ficar pendurado) antes de
implementar - não é extensão direta da correção do DEVICE_REMOVED.

**Resolvido em 2026-12-31 (co-dev):** `share_source()` (`src/screen/win/run.rs`) passou a `return` em vez de
`std::future::pending().await` quando o fio da captura já saiu por erro fatal (não DEVICE_REMOVED/RESET/HUNG,
que continua a recuperar-se sozinho dentro de `video()`/`play()`, sem nunca cair neste caminho) - larga
mesmo `output`, fecha o canal, `runner::run()` vê `media.recv()` devolver `None` e limpa a `Cast`. Teste novo
a nível de `Casts`/`runner::run()` (`src/screen/cast/tests/fatal.rs`, mock, sem tocar no sistema real):
simula uma captura a morrer de vez e confirma que um pedido novo com a mesma `Key` abre uma captura nova em
vez de se juntar à morta. `cargo fmt --all --check && cargo clippy --workspace --all-targets` limpos (só
avisos pré-existentes, nenhum novo); `cargo test -p bindnet-remote`: 432 passam, 0 falham, 24 ignorados
(bancadas manuais). `cargo test --workspace` tem uma falha em `bindnet-p2p`
(`quic::rhythm::tests::a_full_network_keeps_a_short_queue`, medição de fila sob carga) - confirmada
pré-existente e alheia a esta mudança (falha igual em `HEAD` sem as alterações, provável ruído de carga desta
máquina, não de `bindnet-remote`). **Não medido antes/depois**: o caminho tocado só corre quando a captura já
morreu de vez (erro fatal fora da recuperação de DEVICE_REMOVED/RESET/HUNG) - não há imagem a fluir nesse
momento para medir atraso; o laço normal de captura/codificação (`play()`) não foi tocado. `MIN_COMPATIBLE`
mantido em `v1.0.1.0` (ciclo de vida interno da captura, sem tocar em `src/wire`/`src/tunnel`/`src/bulk`) -
ver `docs/SoT/compatibility.md`. **Por confirmar numa máquina Windows real** (forçar um erro fatal fora de
DEVICE_REMOVED/RESET/HUNG e reabrir "Ver ecrã" com os mesmos parâmetros): aqui só foi possível validar o
contrato `Casts`/`runner::run()` com uma captura simulada (mock), não o `share_source()` real do Windows.

## Objetivo

Acesso entre computadores e telefone por ligação direta (P2P), sem depender do Pangolin, com pastas remotas
nativas, e estas metas em simultâneo. Uma meta só se dá por cumprida **com medição**.

| Meta | Limite |
|---|---|
| Ida e volta do controle por USB (p95) | < 0,5 ms |
| Hotspot (p95) | < 1 ms |
| Rede local e Bluetooth (p95) | < 15 ms |
| Internet direta (p95) | < 25 ms |
| Segurança | máxima em **todos** os canais, sem níveis mais leves |
| Memória de todos os serviços somados | ≤ 50 MB |
| Memória do app no telefone | ≤ 10 MB |
| Processador no pico | < 5 % |

## Regras do utilizador

- **Nunca** desligar nem alterar a Ethernet do computador, a rota por omissão, o DNS ou o NetworkManager.
- **Nunca** mudar animações nem design do app Android: aprovados pelo cliente. Poupar só no que não se vê.
- Commits só na autoria do git configurado, sem coautores nem menção a ferramentas de IA.
- Cada melhoria provada vai logo para o `main`, com instalação; o que piora volta atrás. O push só quando o utilizador pedir.
- Pode mudar-se de linguagem, biblioteca ou imagem se o ganho for medido. Criptografia só de bibliotecas auditadas.
- Trocar o PostgreSQL está autorizado (SQLite aceite se os números o justificarem), com cópia e volta atrás.
- **Paridade Windows e Linux:** evoluem em pé de igualdade; nada se dá por entregue só num deles.
- **Windows só pelo instalador:** lá só se instala, mede e envia registos; ajustes e ferramentas auxiliares vão dentro do instalador; o desinstalador remove tudo sozinho.
- Compilar e testar uma coisa de cada vez e com prioridade baixa: o computador está a ser usado.
- No telefone por adb: medir, ligar e desligar Wi-Fi e USB por momentos, sempre com reposição do estado.

## Estado

### 2026-12-30, quase meia-noite: projeção travada resolvida; "Projetar" em curso

Causa: a reposição automática (depois de reiniciar o Bindnet) só sabia repor Estender e Ver ecrã,
nunca soube nada sobre projetar um monitor — corrigido e gravado (bindnet-remote `923b662`,
bindnet-desktop `ebafa14`). O que ficou preso no monitor do utilizador era só uma aba de "Ver
ecrã" aberta à mão, sem visor nativo a correr: basta reabrir e pôr em ecrã inteiro, nada para
instalar. "Projetar neste monitor" (1ª entrega do BindScreen) já tem Rust, Go e as grelhas Linux
e Windows feitos e testados; falta o botão no painel web, a seguir no co-dev 2, depois a estética
da barra do visor, e só depois o arrastar+confirmação (BindScreen completo).

### 2026-12-30, 23h30: Windows instalado (30z)

Instalador compilado pelo Claude do Windows, UAC aprovado pelo utilizador no ecrã às 23:07. bindnet-desktop e
bindnet-remote arrancaram (23:07:22 e 23:07:26), localhost 200, sem avisos de consentimento pendentes. No agent.log,
«canal gateway fechou por fim de ficheiro inesperado» quatro vezes entre 23:07 e 23:20 (por confirmar se é a mesma
causa dos cortes, já corrigida, ou algo à parte); sem linhas de janela escondida ou cortina nesse intervalo (normal,
se não houve projeção nesse tempo).

### 2026-12-30, noite (ler primeiro)

Commits no `main`, **por enviar** (push só a pedido). O Windows recebe-os por `git bundle` na pasta partilhada
(`bindnet-2026-12-30w`); a instalação de lá foi pedida ao Claude remoto, por confirmar.

- **Sessão única entre computadores:** com senha ou PIN abrem-se o controlo e o ecrã externo, e encerrar um encerra
  o outro. Testado em automático; **por experimentar**. Para o ensaio: encerrar a sessão e entrar uma vez com a senha.
- O visor diz quando não chega imagem ou chega toda preta (a janela nativa do Linux só diz a primeira).
- Os dois testes instáveis do ponto 9 estão corrigidos (oito corridas completas seguidas).
- **Decidido:** em «Pedir e esperar» continuam dois pedidos, um para o controlo e outro para o ecrã externo.

### Fecho de 2026-12-30, tarde

Instalado no fim do dia em Docker, Linux e telefone; Windows com a mesma versão enviada para instalar. Tudo com commit
e push. **Quase nada foi experimentado à mão**: o que abaixo diz «feito» está compilado e testado em automático.
No Linux, a extensão do GNOME nova só carrega depois de **terminar a sessão e voltar a entrar**.

**Feito hoje, por experimentar nas máquinas**
- Porta de transferência (meia-lua) para ficheiros e janelas; fora dela a borda é do sistema.
- Espelho: arrastar o visor para a origem termina-o; para um terceiro nó, a origem autoriza (aviso vermelho) e envia direto.
- Janela escondida na origem (Linux: fica fora do ecrã mas na captura; Windows: alfa 1, com volta à cortina).
- Passar o rato no visor já não mexe o ponteiro da origem; a roda chega à janela; ícone da app com distintivo.
- Arrasto de ficheiros começado no nó controlado volta «carregado» a casa e recomeça lá.
- Rato preso no Windows depois de transferências; tecla mantida premida; miniaturas novas; mapa «Ver tudo».
- Instalador com `adb` e WinFsp dentro; desinstalador remove o que o Bindnet criou.

**Falta, por ordem**
1. Ensaiar em máquinas reais a lista acima; no Windows procurar no `agent.log` `janela: escondida`, `escureceu`,
   `sem imagens depois de esconder` e as recusas na borda.
2. Janela escondida: cliques locais caem nela (propor encolher ou pôr a um canto); opção «rato completo» no visor;
   redimensionar no Windows pode voltar à
   cortina; porque a origem Windows não mostrava a cortina.
3. Ponteiro «carregado»: falta quando o arrasto começa no computador de quem controla, e para janelas (fase 2, pede
   ensaios na máquina).
4. Android: arrasto de ficheiros telefone ↔ computador (aprovado, **depois** do computador, sem mudar o design).
5. Latência e fluidez: medir no visor (imagens/s, intervalos, idade, descodificar/desenhar) e no envio; a 25 Mbit/s a
   qualidade cai por `Pace::overrun` baixar com uma só janela (experimentar exigir duas seguidas, na `udp::bench`).
   O caminho por Wi-Fi 2,4 GHz tem picos; canal 1 e 11 sem diferença; 5 GHz sem AP nesta placa.
6. Instalador: sem `adb` no macOS e na app `desktop` sozinha; controlador USB e regras `udev` não incluídos;
   controlador de ecrã virtual por instalar. Licenças do `adb` e do WinFsp por decidir antes de distribuir.
7. Router: fase 2 Huawei feita (conector + rotas do painel + interface), por confirmar num router real; OpenWrt,
   MikroTik e fase 3 (Windows) só desenhadas; fase 1 por ensaiar num router real.
8. Rasto auditável (`mesh_trace`) por completar - quase nada regista lá ainda (a cópia temporária recuperável já
   está feita, ver secção própria mais abaixo).
9. ~~Testes instáveis~~ (corrigidos a 2026-12-30 à noite).

**Decidido:** câmara, microfone ou PIN de um computador que não está em uso: o telefone avisa e só muda com
«Aceitar e mudar». Sessão com PIN fica «só perto». Windows e Linux evoluem em pé de igualdade.

### Onde parámos (2026-12-29, noite): arrasto ensaiado em máquinas reais

Tudo com commit no `main`. Enviado (push) até ao arrasto na borda da tarde; **os commits seguintes estão por enviar**.
Instalado: programa e agente em Linux (GNOME) e Windows, APK nos telefones e no tablet, backend reconstruído e as
migrações `mesh_session_policy` e `mesh_trace` aplicadas. O painel web já não mostra «serviços parados» no Linux.

**Resultado do ensaio do utilizador (arrasto por referência)**

| Sentido | Resultado |
|---|---|
| Ficheiro, Linux → Windows | **Funciona em parte**: a referência chega à pasta onde foi largada |
| Ficheiro, do Windows controlado para o Linux | **Não funciona** |
| Ficheiro, com o Windows como origem, em qualquer posição | **Não funciona** |
| Janela, em qualquer sentido | **Não funciona** |

**A melhorar no sentido que funciona (Linux → Windows)**
- Tem de ser mais intuitivo.
- Ícone do tipo de ficheiro na referência: **feito no código para o Windows, por instalar e ver** (testes em Linux
  passam; os ficheiros só de Windows foram verificados à parte, não o agente inteiro). Falta no GNOME, e falta
  decidir se as imagens mostram a própria imagem (obriga a enviar pixéis antes do largar).
- Poder largar em **janelas que não estão visíveis** (trazê-las à frente durante o arrasto).
- Poder largar **noutras aplicações**, não só em pastas.

**Provas dos registos (para começar por aqui)**
- Linux: três «largar na borda: 1 ficheiros e pastas enviados» depois de reiniciar a sessão do GNOME.
- Janela: a extensão reporta «janela largada longe das bordas do ecrã» (cursor a meio do ecrã). Ver se a posição
  reportada no largar está certa ou se o gesto não chega a ser visto na borda.
- Windows como origem: nunca foi provado em máquina real. Começar por recolher o `agent.log` **do Windows** logo a
  seguir a uma tentativa; sem ele não há causa.
- No arranque apareceu uma vez «a via direta do GNOME falhou em a captura; usam-se os portais».

**`agent.log` do Windows (lido em 29/12 pelo Claude de lá)**
- Com o Windows como origem, a faixa na borda funcionou: 11 «enviados» entre as 17:37 e as 18:01.
- Depois disso não há nenhum «enviados», só «guardados» (o Windows a receber). Desde a instalação das 19:30 vigora a
  travessia por referência: é a suspeita principal, ainda por provar (essa via quase nada regista quando desiste).
- 9202 de 9499 linhas são o aviso do GStreamer repetido (`sound/player.rs`): afoga as provas e roda o registo.

**Pedidos do utilizador ainda por fazer (desenho fechado)**
1. **Arrasto de janela falso**, como o dos ficheiros: o rato atravessa solto e no destino um esqueleto, do tamanho
   proporcional ao ecrã, segue o ponteiro; onde largar é onde a janela fica.
2. **Faixa lateral** para espelhar janelas: miniatura por janela, reabrir o painel para desvincular ou fechar;
   enquanto espelha, a janela não se vê na origem e reaparece se algo falhar. Primeiro provar **uma** janela em
   máquinas reais; depois ensaiar como a esconder (no GNOME, minimizada deixa de desenhar).
3. **Histórico de transferências** dos dois lados, com seta de envio ou receção (janelas nativas só os recentes;
   no web uma página com o histórico completo).
4. **Rasto auditável**: nada entra nem sai sem registo. Feita a base (`mesh_trace`, `GET /api/trace`, 180 dias por
   omissão, ajustável); **quase nada ainda regista lá**. Guardar nomes, IP, MAC e o que se puder colher; nunca
   conteúdo, senhas, teclas nem texto copiado.
5. ~~Cópia temporária recuperável~~ dos ficheiros que entram e saem: feita (ver secção própria mais abaixo).
6. **Router do cliente**: fase 1 (hotspot por cabo no Linux) feita e por ensaiar num router real, com confirmação do
   utilizador; fase 2 Huawei feita (conector + rotas + interface), por confirmar num router real; OpenWrt, MikroTik
   e fase 3 (Windows) em [docs/SoT/router.md](docs/SoT/router.md).

**Por confirmar ou sem causa**
- Rato a voltar ao início na borda (um caminho corrigido, causa não provada).
- «Estender» para o telefone não avisa que espera o ecrã de monitor extra aberto no telefone.
- Tecla presa e Print Screen (lista abaixo).

### Antes (2026-12-29, madrugada): por fechar

Tudo em commits locais no `main`; **nada foi enviado** (push só quando o utilizador pedir).

**1. Bindnet no computador Windows das Finanças (prioridade)**
- O agente remoto caía em ciclo (`0xc0000005`, a cada 3 a 4 s). **Causa desconhecida.**
- O agente passou a registar no `agent.log` as linhas `arranque:` e `falha: código … deslocamento …`.
- Um instalador de diagnóstico rebentou o programa ao arrancar (rotas `/api/pairing/` em conflito); corrigido e
  testado. O Linux tinha a mesma falha e está reinstalado e a correr.
- O instalador corrigido (SHA-256 `4e1b612e…738b511b`) falhou à primeira por o pedido de administrador ter expirado.
  A segunda tentativa foi aceite pelo AnyDesk por volta das 04 h. **O resultado não foi confirmado** (a sessão Claude
  de lá ficou desligada).
- A seguir: confirmar que o programa abre, ler as linhas `arranque:`/`falha:`, corrigir a queda. Um instalador
  novo já leva o emparelhamento pela internet.

**2. Telefone emparelhar pela internet (implementado, não instalado)**
- Causa da falha com as Finanças: o telefone estava noutra rede e não havia gateway.
- Falta instalar o APK novo no telefone de ensaio e ter os computadores atualizados; ensaiar em redes reais.
- Falta a revisão de segurança deste caminho. Com NAT restritivo, a partir de um endereço novo pode ser preciso
  colar o endereço do telefone no computador. Ver o ecrã e controlar por este caminho não está feito.

**3. Retomar sessão com senha/PIN (regra desligada: `panel_config.session_resume`)**
- Feitas as fases 1 (backend e migration) e 2 (agente).
- Faltam: 3 programa de computador (passar `session` ao agente, encaminhar o desbloqueio, fechar o agente quando
  muda a época ou o backend não responde), 4 Android, 5 painéis, 6 documentação e testes. A partilha só de pastas
  ainda não mede as pausas.

**4. Feito e ainda por experimentar em máquinas reais**
- Menu «⋮» e ecrã de emparelhamento nas janelas nativas Linux e Windows.

**5. Medições e testes**
- Latência e consumo das entregas de 2026-12-28/29: **não medidos**, portanto nada aprovado.
- ~~Teste Rust `quic::rhythm` a falhar~~: corrigido em 2026-12-31 (`075a1d4`); passa com 7,2 ms a 6 Mbit/s.

**6. Pedidos em fila, não começados**
- Arrastar janela entre Linux e Windows (provar a causa primeiro) e arrastar ficheiro pela borda.
- Analisar os ramos não juntados (tabela abaixo), um a um.
- Partilha: #4 aspeto das janelas nativas, #5 menos texto e ícones, #9 «juntar» em todas as plataformas.
- Juntar ao `main` o commit de documentação `b768e20` feito pela outra sessão.
- Chat mensageiro no Bindnet (web, Linux, Android, Windows), se houver margem.
- Nome único por utilizador (nickname): **adiado** pelo utilizador; não pode depender de nada gerado nem pago.

**Regras acrescentadas:** subagentes como em «Fluxo de trabalho com subagentes»; perguntas ao utilizador
em questionário; vídeo sempre nativo, sem GStreamer; no Windows só pelo instalador.

### Antes (2026-12-28, 21 h): ficheiros, janelas entre computadores e privacidade

Instalado em Linux (GNOME) e Windows a partir do `main`. Não se abriram tarefas novas; retomar pelas falhas abaixo.

**Provado em máquinas reais**
- Copiar e colar ficheiros nos dois sentidos, entre Linux e Windows (permissão própria, ligada à mão nos dois).
- A instalação no Windows volta a abrir o programa sozinha; serviços `Bindnet` e `BindnetNames` a correr.

**Falhou (documentado, por corrigir)**
1. **Arrastar uma janela pela borda não passa.**
   - Linux como origem: a extensão `bindnet-window@bindnet` foi instalada, mas o GNOME ainda não tinha reiniciado a
     sessão, por isso **não estava carregada**. Ensaiar de novo depois de terminar e voltar a iniciar sessão, com a
     autorização direta dada.
   - Windows como origem: falhou sem causa provada. Primeira prova: a borda do rato está certa (Linux à esquerda) e o
     `agent.log` não tem **nenhuma** linha de janela ou arrasto, nem de erro. Ver se a janela ganha contorno vermelho, se
     o `windows::start`/`targets` chega a correr (juntar registo) e se os acordos cumprem «o destino controla o Windows
     e vê o ecrã». Código em `bindnet-remote/src/appwindow/` e `src/hub/appwindow/`.
2. **Arrastar ficheiros pela borda não existe.** Só está feito largar um ficheiro *dentro* da janela «Ver ecrã», monitor
   extra ou janela solta. O utilizador espera levar o ficheiro (e a janela) através da barreira: é o que falta desenhar.
3. A janela nativa do Windows não tem os interruptores de copiar e colar; só o painel.

**Escrito e com testes, nunca experimentado**
- Largar ficheiros na janela do outro; redimensionar no destino a redimensionar na origem; visor nativo leve em Linux.
- Maximizar e ecrã inteiro do monitor extra (só com Windows a mostrar); aviso de janela de administrador no Windows.
- Com a localização desligada, o nó deixa de revelar o nome e só responde a pedidos assinados.
- Regra «quem mexe no próprio rato fica com ele» e seta verde no Windows (a seta foi vista; a regra não foi confirmada).

**Ligado para os ensaios:** todas as permissões nos dois lados. **Falta testar as permissões** (recusar, desligar a meio).

**Por fazer (não começado nesta sessão)**
- Android só a **receber** janelas; duas frases no app quando o nome do computador vem vazio
  (`PairingRequests.kt`, `NodeSync.kt`).
- Visor nativo no Windows; consumo do visor (14 % de CPU e 108 MB a 60 imagens/s, acima dos limites).
  O `vapostproc` com DMABuf rebentou uma vez: não voltar a ele sem investigar.
- Monitor extra virtual no Windows: compilar o controlador com a correção, assinatura, ligação ao agente e instalador.
- Animação do cursor a indicar quem controla e cursor distinto no Linux.
- Medir o atraso ao copiar e ao largar ficheiros, com o computador parado.
- Missão de emparelhamento: serviços de um lado a abrir no outro, telefone com os dois, procura na rede, persistência
  depois de reiniciar, «Endereço P2P» (sem revisão aprovada: não ensaiar em máquinas reais).
- Testes intermitentes: `tunnel::many_connections_share_every_link` e `devices::reserve::it_never_waits_for_who_records`.

**Decisões do utilizador por tomar**
- Trocar o PostgreSQL por SQLite (avaliação feita; já autorizado se os números justificarem: partir de `wip/base-embutida`).
- Domínios pai aceites pela malha; firewall do Windows (porto 8533, redes públicas); BitLocker nos guiões do controlador.

### Tarefa: decidir o destino de cada ramo não juntado

Analisar **minuciosamente, um a um**, e decidir com o utilizador: **corrigir, completar e juntar**, ou **destruir**.
Nada se junta nem se apaga sem essa análise; apagar um ramo (local ou remoto) pede confirmação.

Estado em 2026-12-30:

- **Juntos no `main`, mantendo o conteúdo do `main` (já refeitos):** raiz `origin/daniel-dck/windows-local` e
  `resources-fase1`; backend `resources-fase1`; desktop `origin/daniel-dck/windows-firewall` e `cursores-final`;
  migration `cursores-final`; frontend `cursores-final` e `ui-channels`; android `latency`, `canais-final` e
  `cursores-final`; remote `latency` e `canais-final`.
- **Juntos com código novo:**
  - desktop `resources` (janela do GNOME sem Vulkan): falta confirmar o desenho com a janela à vista.
  - remote `join`, o mesmo que `origin/wip/rede` (commit `32a5f84`): três ensaios corrigidos;
    `many_connections_share_every_link` falhou uma vez em quatro corridas; `a_full_network_keeps_a_short_queue`
    já falhava antes.
- **Por decidir e juntar:** android `security` (= `origin/wip/tunel-gateway`); base embutida (`database` e
  `origin/wip/base-embutida`, na raiz e no backend). Ver «Guardado em ramos» abaixo.
- Há pastas de trabalho (`git worktree list`) em pastas temporárias; uma (`final`, na raiz) tem quatro ficheiros
  alterados por gravar: ver antes de retirar qualquer uma.

**Onde estão as análises** (só neste computador; `docs/research/` está no `.gitignore` porque descrevem pontos fracos):
arquitetura atual, referências de integração entre computadores e alternativas ao PostgreSQL. Guiões dos ensaios da
janela solta: `~/bindnet-ensaios/janela-solta/`.
Chave-valor embebidas contra o PostgreSQL (2026-12-31): `docs/reports/embedded-stores.md` (fica o PostgreSQL).

### Antes: latência (2026-12-28, 03 h)

**Prioridade 1: ecrã e controle sem travar.** Só commits locais no `main`; os envios (push) estão suspensos pelo utilizador.

- **Instalado:** app, backend e programa com agente `996423f` (Linux amd64). Os agentes de Windows, macOS e Linux arm64
  em `bindnet-desktop/internal/remote/bin` são anteriores: refazer com `kaxf bin build remote-agent`.
- **Ecrã do telefone por cabo:** atraso acima da imagem mais rápida p50 11, p95 23 a 42 ms (antes 121 e 285). O utilizador confirmou.
- **Por Wi-Fi (hotspot):** corrigido o travão das imagens (`p2p/src/near/drip.rs`). Num minuto: 228 para 2012 imagens,
  p95 de 3222 para 214 ms. Ainda pior do que o cabo.
- **Segunda correção do Wi-Fi, por instalar e medir:** o ritmo do UDP encolhia com as pausas do rádio. Em simulação, no pior
  caso, p50 de 677 para 48 ms. Está em `~/.local/share/bindnet-ensaios/radio.patch` (aplicar em `bindnet-remote`).
  Mexe na biblioteca do app: `kaxf bin build phone-direct` antes do `release.sh`, além do agente. Só gravar se a medida melhorar.
- **Medir:** `python3 ~/.local/share/bindnet-ensaios/linha.py`, sem cabo, e abrir o ecrã do telefone um minuto com movimento.
- **A seguir:** nitidez e imagens por segundo (imagens de mais de 40 KB atrasam as seguintes); computador visto no telefone e
  entre dois computadores, nunca medidos em aparelhos reais; app em segundo plano (46 MB).
- **Desbloqueio do telefone:** o PIN do Bindnet acende o ecrã e o bloqueio do aparelho resolve-se no ecrã dele, com o rato.
  Falta o utilizador confirmar isto e o ponteiro em «Interagir» por cabo. Ensaiar também com o telefone bloqueado: arrastar para
  baixo a partir do meio do ecrã não deve deixar mudar Wi-Fi nem Bluetooth, em retrato e em paisagem; se deixar, corrigir.
- **Depois do telefone:** acender e desbloquear em nós Linux, Windows e Mac.
- **Ao reinstalar:** a partilha só volta quando se abre o Bindnet com o telefone desbloqueado; e `kaxf ... --reinstall` pode fechar o
  programa sem o reabrir (`gtk-launch kxf-bindnet-desktop`).
- **Quedas do app por memória gráfica** (6 até às 00:45): nenhuma desde a correção do tracejado, à 01:31; continuar a vigiar.

### Instalado e no `main`

| Melhoria | Antes | Depois |
|---|---|---|
| Contentores, soma | 343 MB | ~157 MB (antes da última poupança do backend e do DNS) |
| dns-provider | 140 MB | 17 MB |
| backend | 89 MB | 15 a 24 MB |
| worker | 36 MB | 8 MB |
| PostgreSQL | `shared_buffers` de 128 MB | 32 MB, sem JIT |
| Redis | 2 MB | retirado (volume guardado) |
| Processos lançados para ler o estado | ~100/s | ~7/s |
| Nome da internet repetido no DNS | 168 ms | 0,15 ms, com DNS sobre TLS |
| Página inicial do painel, p95 | 5,2 ms | 4,3 ms |
| Pico do processador (uso leve) | 13,7 % | 3,2 % da máquina |

### No `main` para ensaio, por medir em aparelhos

- Serviços, ficheiros e pastas entre computadores por rede local, internet direta e gateway, por esta ordem,
  cifrados de ponta a ponta. O Pangolin deixa de os poder ler.
- Pastas remotas nativas: FUSE no Linux, WinFsp no Windows, NFSv3 no macOS, e a app Ficheiros no Android.
- Emparelhamento confirmado por código nos dois lados; QR de uso único.
- Canais do controle com gestos confirmados e repetidos, 802.11w opcional e VPN só ligada em uso.
- O revisor **não aprovou** nenhuma versão final; nenhum limite de latência está provado.

- Ecrãs do app redesenhados a pedido do utilizador, que aprovou o desenho. **Falta** ver no telefone o envio, Partilhar, Controlar e
  Avisos, e medir com a câmara no ar se a pré-visualização das Placas atrasa ou interrompe o vídeo.
- O APK do `main` do backend já os tem, com a `libbindnet_p2p.so` do `main`, e está instalado no telefone de ensaio. Falta
  reconstruir e recriar só o backend para o painel o oferecer por QR.

- Tipo de conteúdo em cada canal, e várias pessoas com o seu cursor no mesmo computador (ver `docs/SoT/remote-control.md`). A
  `migration` tem de correr antes do `backend` (coluna `view_only`), e o programa tem de ser reinstalado com o agente. **Falta**
  ensaiar os cursores com duas pessoas e aparelhos reais; no macOS o código da pessoa sentada nunca foi compilado.

**Limites conhecidos**

- O app novo não abre serviços pelo gateway: falta o túnel cifrado (`wip/tunel-gateway`). O backend recusa em
  `internal/pairing/access/credential.go`; quando o túnel existir, retirar essa exceção para celulares.
- O teste `a_full_network_keeps_a_short_queue` (agente) falha: 8,8 ms de fila numa rede de 6 Mbit/s, limite 8 ms.
- Um ficheiro vazio que já existia não recupera se o programa do dono recomeçar a meio da escrita.
- Não se cortam transferências já a decorrer na rede local quando se retira o acesso; as ligações abertas, sim.
- Android 8 e 9 sem TLS 1.3: a rede local falha.

### Guardado em ramos, fora do `main` (2026-12-30)

Ainda sem juntar (nada apagado, nada enviado):

| Ramo | Repositórios | O que é | O que falta |
|---|---|---|---|
| `wip/tunel-gateway` (= `security`) | android | túnel cifrado do app pelo gateway (`/sealed`) | `GatewaySealTest`: `internal_error` no TLS interior, causa por apurar |
| `wip/base-embutida` (= `database`) | raiz, backend | SQLite no lugar do PostgreSQL, desligado por omissão | repetir tempos de escrita com carga baixa, passar os domínios para ficheiro, migrar área a área. Relatório em `docs/reports/2026-12-27-base-embutida.md` do ramo |

Estes ramos partiram de versões anteriores: juntar primeiro o `main` a cada um.

### Medições de latência (antes das correções; nenhuma depois)

| Meio | p50 | p95 | Mínimo |
|---|---|---|---|
| Hotspot com Bluetooth ligado | 1,3 ms | 34 ms | 0,6 ms |
| Hotspot sem Bluetooth | 1,3 ms | 11 a 14 ms | 0,6 ms |
| USB por adb | 1,2 a 3,2 ms | 3,7 a 6,7 ms | 0,55 ms |
| USB como rede (RNDIS) | 1,2 ms | 2,4 a 2,8 ms | 0,22 ms |
| Rede local por cabo | 0,5 a 2 ms | 0,65 ms até ao router | |
| Internet, até fora do país | 47 ms | | |

App Android aberto: 450 MB e 80 a 90 % de um núcleo; em segundo plano: 162 MB (96 MB nativos).

### O que se aprendeu

- **Hotspot:** o Bluetooth partilha o rádio e causa silêncios de ~35 ms. Sem ele restam silêncios de ~8 ms.
  Está em 2,4 GHz, canal 1, sem 802.11n nem WMM; 5 GHz está vedado pela regulação nesta placa (não contornar).
- **USB:** o adb não chega ao limite. O cabo consegue (0,22 ms); o que sobra é agendamento ou agregação no
  telefone. Candidato: acessório USB (AOA), sem rede nem rotas. Ligar a rede USB cria uma segunda rota por
  omissão: o Bindnet tem de o impedir.
- **DNS:** o acesso à internet reescreve as respostas UDP com validade zero; só por TLS se podem guardar.
- **Contentores não partilham ficheiros por omissão.** O worker lia um `runner.pid` que só existe no contentor do
  hotspot, dava-o como parado e o backend religava-o em ciclo. Confirmar sempre volumes e sockets no compose.
- **25 ms pela internet** é impossível com o par fora do país: só a distância custa ~47 ms.

## Lista de correções pedidas (2026-12-29)

- **Print Screen:** a captura de ecrã não fica copiada na área de transferência. Por confirmar em que computador e se é com o controlo remoto ativo.
- **Tecla presa:** um «c» ficou a repetir neste computador e só parou ao fechar o Bindnet. Causa por encontrar.

## Próximos passos

**Agora:** (a) arrasto de ficheiros a partir do Windows, com o `agent.log` de lá; (b) miniatura e usabilidade no
sentido Linux → Windows; (c) uma janela a passar de verdade; só depois o resto da lista de «Onde parámos».

0. **Bindnet nas Finanças** (confirmar a instalação e corrigir a queda do agente), depois o APK no telefone e o
   emparelhamento pela internet. Só então as **falhas do arrasto** (janela pela borda; ficheiro pela borda).
1. **Ensaio com vários computadores**, na rede local e por internet, com o guião
   `docs/reports/2026-12-27-p2p-testes.md`. Corrigir primeiro o que falhar aí.
2. **Latência:** medir o p95 por meio com dois aparelhos, em repouso e com carga; terminar `wip/rede`; recriar o
   hotspot com 802.11n, WMM e só WPA2 (desliga quem estiver ligado: pedir antes); protótipo pequeno do AOA.
3. **Segurança:** terminar `wip/tunel-gateway`; nova passagem do revisor sobre tudo o que foi junto.
4. **Consumo:** terminar `wip/base-embutida` (poupa ~35 MB, estimado); três `newt` num só; um processo à parte no
   app para o segundo plano (estimado 20 a 35 MB; 10 MB não parece alcançável).
5. **Cópias pelo KaxaFirme:** no `main` dos dois projetos, por instalar. Depois de instalar os dois, ligar «Guardar aqui
   as cópias do Bindnet» em Integrações e guardar a frase-passe. O que falta ver está em `docs/reports/kxf-backup.md`.

**Decisões do utilizador por tomar**

- Apagar as chaves privadas antigas dos emparelhamentos ativos (irreversível).
- Recriar o hotspot com 802.11n.
- Licença do Bindnet face ao WinFsp.
- Ordem proposta acima: espera pelo «sim» do utilizador antes de começar.

## Trabalhar noutro computador

**Canais ativos com máquinas remotas (2026-12-30, à noite):**

| Sessão | Máquina | Como se fala | Âmbito |
|---|---|---|---|
| "Bindnet agent logs analysis" | Windows do Daniel Financas | Remote Control (`bridge:session_01PvQji8GZd1xJDxiuCx8XBS`) | já com a 30z instalada; compila e instala pelo instalador, nunca aprova UAC sozinha |
| "Agente auxiliar Window Casa" | Windows de casa | Remote Control (`bridge:session_01PvQji5TFiX5MMWhW3KdaYW`) | a clonar o repositório (`C:\Users\costa\workspace\bindnet`); só segue o que o utilizador lhe confirmar diretamente, nunca por mensagem de outra sessão; sem pasta partilhada própria ainda — combinado usar a mesma de Daniel Financas (`Bindnet-pastas/Daniel Financas/Bind2/`) |

As duas recusam aprovar UAC ou lançar o instalador em nome do utilizador, mesmo autorizadas — está certo, é a regra
abaixo. `git bundle` novo em curso (2026-12-30, quase meia-noite) em
`bindnet-2026-12-30-casa/` (raiz + 6 submódulos), para a máquina de casa apanhar o estado atual do `main` (sem push).

**Utilizador ausente e Windows à espera (2026-12-30, corrigida):** o Claude do Windows recusou aprovar o UAC pelo
AnyDesk, mesmo autorizado pelo utilizador, por entender que é aprovar um pedido de permissão em nome dele. Fica assim:
o instalador compila-se e fica pronto, sem lançar; só se lança e aprova o UAC quando o utilizador estiver à frente
daquele ecrã para o confirmar. Regra anterior (coordenador aprova pelo AnyDesk) revogada.


Estratégia completa em [docs/remote-work.md](docs/remote-work.md): dois Claude ligados pelo Remote Control, o remoto
executa, o AnyDesk só para o primeiro contacto e cliques de confirmação. Ler antes de tocar no outro computador.

## Fluxo de trabalho com subagentes

Regra do utilizador (2026-12-30), a seguir em cada sessão; substitui os limites anteriores.

| Papel | Máximo | Modelo e esforço | O que faz |
|---|---|---|---|
| **Coordenador** (a sessão neste Linux) | 1 | o da sessão | planeia, reparte, confere, grava no `main`, fala com o utilizador |
| **Co-dev 1 a 3** | 3 | Sonnet, médio | as tarefas mais complexas |

**Nota técnica (2026-12-30):** "Guardião" é só o nome do papel; a ferramenta de agentes só os endereça pelo
identificador (`agentId`), que muda sempre que um agente é parado e recriado. Ver o identificador atual no estado da sessão.
| **Auxiliar** | 1 | Haiku, médio | **todas as compilações e reinstalações** (ver «Ciclo de entrega») e as tarefas simples (procurar, ler registos, verificações) |

- **Coordenador e co-dev** ficam com correções, implementação, desenho e arquitetura; compilar para instalar e reinstalar
  é do auxiliar, um destino de cada vez. Os co-dev só compilam para testar o que escrevem.
- **Só se criam quando forem precisos**, um de cada vez; nunca para uma tarefa que o coordenador resolve em poucos passos.
- **São sempre os mesmos:** depois de criado, cada um recebe o trabalho seguinte por `SendMessage`. Não se cria e mata
  um agente por tarefa. Noutra sessão os identificadores mudam, mas os papéis e os limites são os mesmos.
- **Nunca ocioso à espera:** se um agente fica sem tarefa (mesmo à espera de outro terminar para gravar junto), o coordenador passa-lhe logo a próxima tarefa crítica deste ficheiro, nunca o deixa parado.
- **Redução da equipa (2026-12-31, pedido do utilizador):** à medida que cada subagente entrega a sua tarefa atual, é desativado (`TaskStop`), não recebe tarefa nova. Ordem: co-dev 3, Auxiliar e Guardião saem assim que terminarem o que têm em mãos; só ficam ativos o coordenador e um único co-dev (co-dev 2). Daí em diante, todo o trabalho que seria de outro papel passa para esse único co-dev, em sequência.
- Trabalho novo vai **primeiro para quem estiver ocioso**, respeitando a complexidade.
- Cada um fica com um território de ficheiros próprio; não editar nem compilar por cima de uma compilação em curso
  (vale «compilar uma coisa de cada vez»).
- **Instalar no Windows** pede-se ao Claude de lá pelo Remote Control (ligado nos dois lados), com o que instalar, o
  que não alterar e o que reportar. O coordenador não corre comandos lá. Ver [docs/remote-work.md](docs/remote-work.md).

## Ritmo de envio: medido e não mudado (2026-12-30)

Exigir duas janelas curtas em `Pace::overrun`: numa rede simulada de 25 Mbit/s com paragens, o débito passa de 10
para 18 Mbit/s, mas o atraso da imagem p50 passa de 10 para 21 ms. Não se gravou: não se ganha nitidez à custa de
latência.

## Guardião (papel do próximo co-dev livre)

Pedido do utilizador (2026-12-30): assim que um co-dev acabar o que tem, passa a ser o **Guardião**: analisa e melhora o mais fundamental,
por esta ordem de cuidado:

1. **Latência:** a menor possível sem comprometer a segurança.
2. **Segurança:** a maior possível sem comprometer a latência.
3. **Consumo** (processador, memória, disco e rede): o menor possível sem comprometer as duas anteriores.

Começa por medir (limites em «Regras do utilizador»), propõe por ordem de ganho e só muda o que puder medir antes e
depois. O que mexer no modelo de segurança ou numa máquina real é proposta, não alteração.

## Cópia temporária recuperável (já implementada - conferida a 2026-12-30)

A secção abaixo ficou desatualizada: ao reler o código antes de a desenhar de novo, confirmei que esta
funcionalidade já está feita, ponta a ponta, tal como a decisão do utilizador pedia. Nada por fazer aqui; registo
só para tirar a entrada de "por implementar" e o ponto 8/5 das listas acima.

- Backend: pacote `internal/tracecopies` (`settings.go`, `keep.go`, `prune.go`, `store.go`, `routes.go`). Desligada
  por omissão; valores iniciais 24 h/50 MB/1 GB, ajustáveis até 168 h (7 dias)/128 MB/100 GB; filtro de extensões
  `all`/`only`/`except`. Liga-se em `cmd/backend/features.go` (`tracecopies.New` + `fileService.SetKeeper`).
- Só o que passa pelo backend: `internal/files/peers/receive.go` (receção doutros nós e do telefone),
  `internal/files/peers/deliver.go` e `panel_routes.go` (envios/descargas do painel) chamam `Store.Keep`. O envio
  direto entre agentes (`bindnet-remote`) não passa por aqui - fica de fora, como decidido.
- Ligar, mudar limites, apagar tudo e recuperar pedem o segundo passo (`secondstep.Proof`, rotas
  `PUT/POST /api/trace/copies/...`); só desligar não pede. Tudo fica no rasto auditável (`audit.Record`).
- Tabela `trace_copies` + `trace_copy_config` (migração `20261230210000_trace_copies`), fora da lista de cópias de
  segurança (`internal/backup/archive/tables.go` diz explicitamente porquê: "não sobrevive a um restauro"). Sem
  cifra própria, como decidido.
- Frontend: `src/components/files/copies/{TraceCopies,CopySettingsFields,CopyList,ProofGate}.tsx`, página
  `src/pages/files/Transfers.tsx`.

## Gestão do hotspot no painel nativo (2026-12-30, em curso)

O painel nativo do Bindnet (Linux e Windows, em paridade) passa a fazer a gestão básica do hotspot: estado, ligar e
desligar (com confirmação, porque corta a rede a quem está ligado), nome e senha da rede e dispositivos ligados. Usa
as rotas do backend que o painel web já usa. Nos ensaios nunca se liga nem desliga o hotspot real.

**Também no telefone** (app Android): o mesmo, sobre o hotspot do computador emparelhado, no desenho já aprovado
(sem mudar ecrãs nem animações existentes). O computador só obedece a um telefone com permissão própria, desligada por
omissão e dada no painel; pelo caminho autenticado do emparelhamento. Quem pede por cima do próprio hotspot é avisado
de que o desligar o deixa sem ligação.

## Monitor físico daqui como ecrã de outro computador (2026-12-30, em desenho)

O monitor HDMI ligado **ao portátil** passa a mostrar o ecrã do outro computador (ex.: o das Finanças) e, na grelha,
esse lugar é o desse computador e não um monitor local, com tudo o que ele permite: rato e teclado, arrastar ficheiros
e janelas pela passagem nos dois sentidos, área de transferência, som. Liga-se e desliga-se, devolvendo o monitor ao
portátil. Linux e Windows em paridade.

**Confirmado pelo utilizador.** Passagem pelo visor em ecrã inteiro no HDMI (a captura de entrada do GNOME só faz
bordas exteriores). Por esta ordem: (1) «Projetar neste monitor», ligar e desligar, com a célula do HDMI na grelha a
passar a ser do outro computador (visor nativo; mexe em `bindnet-remote/src/screen/`); (2) ficheiro largado onde se
aponta; (3) ficheiros de lá para o portátil; (4) janelas nos dois sentidos. Sem código já se pode experimentar «Ver
ecrã» em ecrã inteiro no HDMI, sem «Interagir»; não foi provado.

## BindScreen: arrastar um ecrã remoto para um monitor físico (2026-12-30, pedido)

Generaliza a entrega acima: em vez de só um botão, **arrastar o ladrilho de um nó (ou de um dos seus ecrãs) para
cima do ladrilho de um monitor físico deste nó**, na grelha. Em todos os painéis e plataformas que têm grelha (painel
web, janela nativa Linux, janela nativa Windows).

Condições:
- Só se este nó tiver **mais do que um** ecrã físico ligado (nunca ficar sem nenhum).
- **Confirmação de segurança:** ao soltar, aparece uma modal de confirmação **nos ecrãs físicos deste nó que não
  são o alvo do bind** (os que continuam seus), pedindo para confirmar que ainda se consegue usar o nó por ali. Só
  depois de confirmar em pelo menos um desses outros ecrãs é que o bind se aplica. (Por confirmar com o utilizador:
  é esta a leitura certa da modal "em cada ecrã de nó".)
- Soltar fora de um monitor físico, ou um nó sem ecrã físico a mais, não faz nada (sem erro ruidoso).

Reaproveita a mesma mecânica de «Projetar neste monitor» (a entrega do co-dev 2 em curso): o arrastar é só outra
forma de chegar ao mesmo `Ask::Project`. Nome da funcionalidade: **BindScreen**.


## Router de casa do utilizador (avaliado 2026-12-30, só leitura)

Gateway doméstico Huawei: da rede local só respondem o DNS e o Telnet (com pedido de senha); sem página web nem API
alcançáveis. Não é comandável pela fase 2 de [docs/SoT/router.md](docs/SoT/router.md), e é a entrada da internet, por
isso não pode ficar atrás do Bindnet. Não se entrou nele.

**Objetivo do utilizador:** controlá-lo como o hotspot (quem acede, limites, perfis e o resto). Primeiro passo: ele
próprio entra por Telnet e vê-se que comandos o firmware dá (clientes, filtro por MAC, limite de velocidade, DHCP e
DNS); só depois se decide o desenho. A senha nunca passa por quem desenvolve nem fica em registos.

**Consulta por Telnet (2026-12-30, só leitura; o utilizador entrou e a sessão foi partilhada por `screen`):** GPON.
Há: aparelhos ligados (`display dhcp server user all`, `display wifi associate`), filtro por MAC (`lan mac filter …`,
`add wifi filter`), regras de firewall (`firewall rule add|delete`), DHCP (`dhcp server pool …`) e DNS estático. Não se
viu limite de velocidade por aparelho nem redirecionamento para portal. Nada disto foi ainda experimentado a alterar.
O filtro por MAC está desligado mas em modo «só permitidos» com entradas antigas: ligá-lo cortaria os outros
aparelhos. Só uma sessão Telnet de cada vez.

## Clientes do router geridos pelo computador (2026-12-30, recusado)

Desenho original: o computador apresentar-se por **anúncio ARP** como gateway aos aparelhos escolhidos do router, com
NAT pela mesma porta. **Recusado**: isso é, por definição, ARP spoofing/man-in-the-middle sobre aparelhos que não são
só meus (há um router real a meio e aparelhos de terceiros a passarem a responder a mim em vez de a ele), mesmo só na
rede do utilizador e com todos os cuidados de reposição desenhados. Não foi implementado nada. Caminho seguido em
vez disso: o conector Telnet ao próprio router (fase 2, abaixo) e o hotspot por cabo já existente (`HOTSPOT_LINK=wired`),
nenhum dos dois finge ser quem não é.

## Conector Telnet do router (Huawei) — fase 2 de [docs/SoT/router.md](docs/SoT/router.md) (2026-12-30, implementado)

`bindnet-backend/internal/routerconn` (genérico) e `internal/routerconn/huawei` (família Huawei): liga por Telnet,
uma sessão de cada vez, só com comandos fechados (sem shell livre) — listar clientes (`display dhcp server user all`
+ `display wifi associate`), ler/alterar o filtro por MAC (`lan mac filter`, `add|del wifi filter mac`), cortar/repor
por IP (`firewall rule add|delete`). `EnableAllowListMode` só liga o modo "só permitidos" se as entradas atuais
baterem exatamente com as que o chamador leu antes (protege do caso já visto: entradas antigas no filtro). A senha
cifra-se com uma chave própria gerada em `DATA_DIR/router.key` (nunca na base, nunca em variável de ambiente nem no
repositório — mesmo padrão de `internal/auth/secondstep/vault`, chave dedicada a este uso, sem reaproveitar a da CA
da malha). Nunca aparece em log nem em erro (`redact`). Tabela `router_credentials` (migração
`20261230230600_router_credentials`), incluída na cópia de segurança (a senha cifrada só volta a abrir nesta
máquina, mesma troca do segredo do código temporário).

Ensaiado só com um router Telnet falso (`faketelnet_test.go`), nunca o router real: login certo/errado, as 3
operações de leitura/escrita, `EnableAllowListMode` a aceitar e a recusar, erros nunca com a senha. **Por confirmar
antes de ligar a um router verdadeiro**: a sintaxe exata dos comandos e o formato das respostas (prompts,
cabeçalhos) — o que se tem vem da sessão partilhada por `screen` acima, não de uma captura completa; os parsers
(`huawei/parse.go`) são o melhor palpite a partir disso. Rotas do painel e frontend ainda por fazer — combinado para
depois do conector passar nos ensaios.

## Guião para confirmar a sintaxe Huawei antes de ligar a um router real (2026-12-31)

O conector (`internal/routerconn/huawei`) só foi ensaiado contra um router Telnet falso; os textos exatos
(prompts, cabeçalhos, mensagens de erro) vêm de uma sessão partilhada por `screen` vista uma vez, não de uma
captura completa (ver secção acima). Isto é o que falta pedir ao utilizador para capturar, numa sessão `screen`
nova, antes de ligar isto a sério. **Nada disto é para eu correr** — é o utilizador a fazer, com o coordenador a
combinar a sessão; eu não tenho acesso ao router e não devo ter (rede real de casa).

**Antes de começar**: avisar que os passos de escrita (acrescentar/retirar um MAC do filtro, cortar/repor um IP)
mudam o router a sério, mesmo que revertidos a seguir — e que **nunca se deve correr `lan mac filter enable`
nesta sessão de captura**: o WORKSTATE.md já regista que o filtro está desligado mas em modo "só permitidos" com
entradas antigas - ligá-lo cortaria aparelhos. Isso fica para quando o painel mostrar a lista exata e o
utilizador confirmar por ali (é para isso que `EnableAllowListMode` existe).

**Como capturar**: colar o texto tal como o terminal mostra (sem resumir, sem limpar espaços) para cada passo
abaixo. Só depois, trocar MACs e IPs reais por valores inventados **com o mesmo formato** (mesmos separadores,
mesmo número de dígitos, mesma posição na linha — ex.: `aa:bb:cc:dd:ee:ff` → `11:22:33:44:55:66`, `192.168.1.23`
→ `10.0.0.23`) antes de me devolver; o resto do texto (espaços, cabeçalhos, maiúsculas) tem de ficar exatamente
igual, é isso que os `parse*` em `huawei/parse.go` precisam de bater certo.

Passos, por ordem, cada um com o que capturar:

1. **Ligar por Telnet e autenticar** — capturar tudo desde a ligação até ao primeiro prompt de comando: o
   texto exato antes de pedir o utilizador (se houver banner), o pedido de utilizador (hoje assumido
   `"Username:"`), o pedido de senha (`"Password:"`), e o prompt depois de entrar bem (hoje assumido ser só
   `">"` — pode ter um nome de equipamento antes, ex. `"Home>"`).
2. **Senha errada de propósito** (reversível, não muda nada no router) — capturar a mensagem exata de recusa
   (hoje assumida `"Error: Bad username or password"`) e se o router fecha a ligação ou deixa tentar de novo.
3. `display dhcp server user all` — capturar a resposta inteira (cabeçalho de colunas, se houver, e pelo menos
   2-3 linhas de aparelhos reais, já com MAC/IP trocados como acima) e o prompt a seguir.
4. `display wifi associate` — mesma coisa.
5. `lan mac filter` — capturar a resposta inteira: a linha do modo (hoje assumida
   `"Mac filter mode : <permit|deny|disable>"`, mas pode ser outra palavra) e as linhas de MACs a seguir, com o
   formato exato de cada uma.
6. **Acrescentar um MAC de teste ao filtro** (reversível a seguir) — inventar um MAC que não esteja em uso, ex.
   algo fora da gama dos aparelhos reais, correr `add wifi filter mac <esse-MAC>` e capturar a resposta (hoje o
   código assume que não há nenhuma linha de confirmação, só o prompt — confirmar se é mesmo assim ou se há
   texto).
7. **Repetir o mesmo comando do passo 6 outra vez** (o mesmo MAC já lá está) — capturar a mensagem de erro
   exata (hoje assume-se que começa por `"Error:"` — `errorMarker` no código; confirmar a palavra exata e se
   todas as mensagens de erro do firmware começam assim, não só esta).
8. **Retirar esse MAC de teste**: `del wifi filter mac <mesmo-MAC>` — capturar a resposta.
9. **Repetir o mesmo comando do passo 8 outra vez** (já não está lá) — capturar a mensagem de erro (para
   confirmar se "remover o que não existe" dá erro ou responde como sucesso).
10. **Bloquear e repor o próprio aparelho do utilizador por IP** (reversível, mas corta a internet desse
    aparelho por breves segundos — avisar antes): `firewall rule add deny ip <IP do aparelho>`, capturar a
    resposta, confirmar que a internet caiu nesse aparelho, depois `firewall rule delete deny ip <mesmo-IP>`,
    capturar a resposta e confirmar que voltou.
11. **Um comando inválido de propósito**, ex. escrever algo que não existe no menu — capturar a resposta, só
    para ver se o firmware trata "comando desconhecido" com o mesmo `"Error:"` ou de outra forma (não é um dos
    comandos que este código usa, é só para validar o marcador de erro em geral).
12. **Sair da sessão** (`logout`/`quit`/fechar o terminal) — dizer qual foi usado e se o router aceitou mais
    uma ligação Telnet logo a seguir, ou se ficou "ocupado" por mais algum tempo (o código de cá só fecha o
    TCP, nunca manda um comando de saída — se o firmware precisar de um, falta acrescentá-lo).

Com isto dá para conferir cada palpite de `huawei/login.go`, `huawei/commands.go` e `huawei/parse.go` contra o
firmware real, e corrigir o que estiver diferente, antes de ligar o conector a um router verdadeiro pela
primeira vez.

## Funções novas pedidas (2026-12-30), por desenhar

Só registo da necessidade; antes de implementar, combinar o alcance com o utilizador.

- **Gravação de ecrã.**
- **Meet:** reuniões dentro do Bindnet.

## Consumo medido (2026-12-30, Guardião)

`BINDNET_SECONDS=20 python3 scripts/resources/check.py`: total 224 MB (limite 50 MB), processador 2,5 % de pico
(dentro do limite de 5 %, sem problema aí). Por item: programa Go 56,0 MB (**nunca medido antes, maior item**),
PostgreSQL 52,8 MB, backend 23,7 MB, nginx 16,4 MB, agente Rust 13,1 MB, os três `newt` juntos 31,9 MB
(12,3+11,6+8,0), dns-provider 10,9 MB, worker 9,7 MB, hotspot 5,4 MB, frontend 2,7 MB, gateway 1,4 MB.

Propostas por ordem de ganho, nenhuma implementada (mudam arquitetura ou pedem decisão): (1) perfilar o programa Go,
nunca medido, maior item sozinho; (2) terminar `wip/base-embutida` (SQLite em vez de PostgreSQL, ~35 MB, já
autorizado); (3) juntar os três `newt` num só (~20 MB, já pedido no WORKSTATE); backend/nginx já perto do esperado,
sem proposta nova.

## Cortes de imagem e som (2026-12-30): corrigido na bancada, por instalar e confirmar

Causa: Wi-Fi local (até 40 % de reenvios) e, por cabo, perdas na internet de casa (22,5 % numa amostra). O Guardião
baixou o limiar de reação a perdas do vídeo (de 20 % para um terço) e subiu a redundância do som quando há perdas (2
para 3 cópias). Na bancada, a 140 ms e 20 % de perdas: imagens/s de 13-16 para 46; atraso mediano de ~900 para 340 ms.
Rede boa fica igual. **Por instalar no Windows** (a imagem e o som vêm de lá) e confirmar com o utilizador.

Propostas ainda não implementadas: avisar na janela do ecrã quando a ligação está fraca; avisar quando o hotspot
partilha o rádio com a ligação à internet.

## Ciclo de entrega (co-dev → instalação)

**Sem esperar por pedido** (utilizador, 2026-12-30): tudo o que um co-dev ou o coordenador implementa vai logo para o
auxiliar, que instala em Docker, Linux, Windows e Android, conforme o que a entrega tocar.

Regra do utilizador (2026-12-30). Repete-se enquanto houver pendentes:

1. **Entrega:** quando um co-dev acaba, o coordenador confere (diff, testes), grava no `main` sem push e
   **passa-lhe logo a tarefa seguinte** deste ficheiro, num território que ninguém esteja a alterar.
2. **Instalar o que foi entregue**, uma compilação de cada vez, nos quatro destinos que a entrega tocar:

| Destino | Quando | Como |
|---|---|---|
| **Docker** (aqui) | backend, painel, migration, worker | etiquetar a imagem em uso (`docker tag … bindnet-previous-<serviço>:<data>`), `docker compose build <serviço>`, `docker compose up -d --no-deps <serviço>`; vigiar 45 s (painel 200, registo do backend sem «religado automaticamente»). Nunca o hotspot nem o DNS sem pedir |
| **Linux** | agente ou programa | `kaxf bin build remote-agent`, depois `kaxf bin install desktop --build --reinstall`; reabrir com `gtk-launch kxf-bindnet-desktop` |
| **Windows** | agente, programa, painel, backend | `git bundle` de cada repositório mudado numa pasta nova da partilha, com os sha256, e **pedido ao nosso Claude do Windows** pelo Remote Control, que instala pelo instalador; o coordenador não instala lá |
| **Android** | app | **quem instala é o auxiliar** (Haiku), aqui, por **adb via Wi-Fi** no TCL que aparecer em `adb devices`: `./release.sh` no `services/bindnet-android` (antes, `kaxf bin build phone-direct` se mudou a biblioteca; substitui o APK que o backend distribui), `adb -s <o TCL por Wi-Fi> install -r`; repor o estado do telefone. Design e animações não mudam |

**Antes de fechar o Bindnet do Windows** (2026-12-30): perguntar ao utilizador se pode confirmar o UAC naquele
ecrã. O computador está noutro sítio; fechado o programa e sem ninguém para confirmar, perde-se o acesso a ele.
Sem essa confirmação, compila-se e deixa-se o instalador pronto, sem o lançar.

3. **Registar** no «Estado» o que ficou instalado onde, e o que só se prova em máquinas reais.

## Como trabalhar

- **Outro computador:** `git pull --recurse-submodules`, `git submodule update --init --recursive` e
  `make deploy` (compila tudo; interrompe a rede por momentos) e `kaxf bin install desktop --build --reinstall`. O app vem do QR do painel.
- **Instalar aqui:** um serviço de cada vez, com a imagem anterior etiquetada. Vigiar pelo menos 45 s: o DNS responde, o
  painel abre, o contentor do hotspot não recomeça e o registo do backend não diz «religado automaticamente».
  Se falhar, voltar à imagem anterior.
- **Antes de instalar:** ver se outra sessão está a instalar, juntar o `main` e conferir que nada se perde.
- **Não compilar em paralelo:** chegou-se a carga 34 e as medições ficaram falseadas.
- **Consumo:** `python3 scripts/resources/check.py` (reprova acima de 50 MB ou 5 %).
- **Latência:** só vale com o computador calmo (carga abaixo de 4). Medir antes e depois.
- **Não publicar** endereços MAC, nomes de redes, IP, senhas nem dados pessoais em código, testes ou documentos.

## Mapa completo no telefone (2026-12-30, corrigido)

Causa: `Ver tudo` exigia `OfferAll` ("Tudo o que este computador resolve"), e o painel nunca disse que essa opção
também dava o mapa — quem escolhia só alguns nomes (prudência normal) perdia o mapa sem perceber porquê.

Corrigido nos dois lados combinados: (a) campo novo `OfferMesh` em `Pairing` (migração
`20261230231500_mesh_pairing_offer_mesh`, coluna `offer_mesh` opcional), `mesh.UsesMesh` passa a olhar para
`ShowsMeshMap()` (`OfferMesh` se definido, senão `OfferAll` — quem já tinha "Tudo" continua a ver o mapa sem fazer
nada); interruptor próprio «Este celular vê o Mapa completo da malha» em `MobileShareDialog.tsx`, por trás da rota
já existente `PUT /api/mesh/pairings/{id}/offer` (campo novo `offerMesh`, opcional). (b) Texto em
`MobileServicesFields.tsx` ("Tudo...") a avisar que também dá o mapa por omissão. Nada mudou no app Android (nem
rota nem design): o `GET /{id}/map` já existia e já estava bem encaminhado pelo nginx; a app só lê o resultado.

Testes (sem base de dados; `model.ShowsMeshMap`, `mesh.UsesMesh`) e o teste de ponta a ponta já existente
(`engine/mobile_test.go`, precisa de `BINDNET_TEST_DATABASE_URL_A`) passaram. `npm run build` do frontend falhou só
pelos módulos `@xterm/*` em falta (pré-existente, nada a ver com isto). `MIN_COMPATIBLE` mantido em `v1.0.1.0`: nada
muda nas mensagens entre nós.

## Router do cliente: rotas do painel e interface (2026-12-30)

Fase 2 de `docs/SoT/router.md` ganhou as rotas e a interface que faltavam depois do conector Huawei em si. Backend:
pacote novo `internal/routerconn/panel` (`GET`/`PUT /api/router/credentials`, `GET /api/router/clients`,
`GET /api/router/mac-filter`, `POST /api/router/mac-filter/entries`, `POST /api/router/mac-filter/enable-allow`,
`POST /api/router/block`), ligado em `cmd/backend/features.go`. `PUT /api/router/credentials` aceita cada campo em
separado (`host`, `port`, `username`, `password`) — ausente mantém o atual, só a senha vazia é que mantinha antes;
na primeira configuração todos são obrigatórios. `huawei.Client`/`FilterState` ganharam tags JSON (minúsculas) para
a rota os servir.

Frontend: página «Router» no espaço Rede (`src/pages/network/Router.tsx`), `src/lib/router/*` (tipos e
consultas/mutações TanStack Query) e `src/components/router/*` — cartão de credenciais com diálogo, tabela de
clientes ao vivo (corte/reposição por IP com `ConfirmDialog`, acrescentar ao filtro) e o cartão do filtro por MAC,
que mostra a lista exata de MACs antes de pedir confirmação visual para ligar "só os permitidos" — o backend ainda
relê o router e recusa se a lista já não bater (nunca às cegas, dos dois lados).

Testado: `go build`/`go vet`/`go test ./...` no backend (testes novos: `mergeCredentials` e o mapeamento de erros
HTTP, sem base de dados nem Telnet real); `gofmt` limpo; limites do `AGENTS.md` conferidos. `npm run build` do
frontend sem erros nos ficheiros tocados (falha só nos módulos `@xterm/*` em falta, pré-existente). Não usado contra
um router real — só a família Huawei, com a sintaxe de comandos ainda por confirmar (ver `router.md`).
`MIN_COMPATIBLE` mantido em `v1.0.1.0`: rotas só painel↔backend, nunca mensagens entre nós.

## Rasto auditável: controle remoto e ecrãs ligados (2026-12-31)

Primeiro buraco da lista anterior fechado: o pacote `internal/remotecontrol` (controle, ecrã externo, câmara/micro
do telefone) não tinha nenhuma chamada a `trace.Report`/`audit.Record`; agora regista, sem nunca gravar o que se fez
na sessão (rato, teclado, imagem, som):

- `internal/remotecontrol/trace.go` (novo): `reportAgreement` (mudança de estado do acordo de controle/ecrã externo
  - pedido, aceite, recusado, acabado) e `reportAccess` (senha ou PIN confirmado/falhado) - chamadas de
  `service.go` (`update`) e `password.go` (`checkPassword`). Canal `control`/`display` (`Kind.peer`; nunca
  `Kind.api`, que tem hífen e o rasto recusa).
- `internal/remotecontrol/phonedevices/service.go`: `reportDevice` (câmara/micro do telefone em uso -
  `camera_used`/`mic_used`/`session_ended`), chamado de `update`. Canal `phone_devices`.
- `internal/remotecontrol/history/ledger.go`: início e fim de sessão em uso (`session_started`/`session_ended`),
  nos dois pontos já existentes onde uma sessão nasce e acaba (`Observe`, `finish`) - sem tocar na lógica de
  juntar/separar sessões, só a acrescentar o registo.
- Cuidado encontrado a tempo com testes: a chave `byPin` nos detalhes seria descartada pelo próprio
  `internal/trace` (`clean.go`, a expressão `pin$` apanha qualquer chave a acabar em "pin") - trocada por
  `method: "code"/"password"`. E o canal não pode ter hífen (`clean.go` só aceita `[a-z][a-z0-9_]*`): usei
  `Kind.peer` ("control"/"display") em vez de `Kind.api` ("remote-control").
- Testes novos, sem base de dados (`trace.SetSink` a capturar em memória): `internal/remotecontrol/trace_test.go`,
  `internal/remotecontrol/history/trace_test.go`, e um caso em
  `internal/remotecontrol/phonedevices/model_test.go`.
- Por fazer a seguir (aprovado, ainda não feito): backup (restauros e remoções manuais, que hoje só aparecem via
  `Collector.Watch` quando concluídos). VPN/DNS/hotspot ficam para depois.

`go build`/`go vet`/`go test ./...` sem falhas; `gofmt` limpo nos ficheiros tocados (a única falha do `gofmt -l` em
`internal/remotecontrol/service.go` é um desalinhamento de campos do struct já existente antes desta tarefa, não
mexido). `MIN_COMPATIBLE` mantido em `v1.0.1.0`: é só o rasto interno deste computador, nada que viaje entre nós.

## Rasto auditável: cópias de segurança (2026-12-31)

Segundo item da lista anterior revisto - a descrição ("restauros e remoções manuais não aparecem") estava só
meia certa, corrigida aqui:

- **Restauro já estava coberto**: `restoreHandler` (`internal/backup/routes_restore.go`) já chama
  `record(r, "backup_restored", ...)` desde sempre (não é desta tarefa), e esse `record` é literalmente
  `audit.Client.Record` (`routes.go`) - que já entra no rasto sozinho via `tracecapture.Collector.Audit`. Nada
  a fazer aqui; não dupliquei o registo.
- **"Remoção manual" não existe como funcionalidade**: não há nenhuma rota `DELETE` nem botão de apagar uma
  cópia local ou remota no painel - só a pessoa escolhe `restaurar` ou `descarregar`. A única coisa que apaga
  cópias é a retenção automática (`Service.prune`, `internal/backup/run.go`), a seguir a cada cópia nova, e
  essa não tinha nenhum registo em lado nenhum (nem `audit.Record`, nem `trace.Report`).
- Acrescentado `reportPrune` (`internal/backup/run.go`, chamado do fim de `prune`): regista `backup_pruned`
  (canal `backup`, local, com o destino e quantas cópias saíram) só quando apaga alguma - senão enchia o
  rasto a cada cópia agendada sem nunca apagar nada.
- Teste novo, sem base de dados (`trace.SetSink`), acrescentado ao ficheiro já existente
  `internal/backup/routes_test.go` (a pasta `internal/backup` já tinha os 10 ficheiros do limite do
  `AGENTS.md`; evitei criar um 11.º).
- Se quiser mesmo uma "remoção manual" como funcionalidade nova (rota + confirmação no painel para apagar uma
  cópia local/remota à mão), isso é um pedido novo, por desenhar à parte - não a fiz sem confirmar, para não
  inventar uma rota que tira cópias do disco sem ter sido pedida.

`go build`/`go vet`/`go test ./...` sem falhas; `gofmt` limpo. `MIN_COMPATIBLE` mantido em `v1.0.1.0`: rasto
interno, nada entre nós.

## Android: "Partilhar" ficava preso dentro do Bindnet (2026-12-31, corrigido)

Pedido pelo utilizador: ao partilhar algo de outra app com o Bindnet, deveria abrir como popup/diálogo e, ao
submeter, voltar à app de origem - em vez disso ficava preso dentro do Bindnet depois de submeter.

**Causa:** o `<intent-filter>` de `ACTION_SEND`/`ACTION_SEND_MULTIPLE` (`services/bindnet-android/app/src/main/AndroidManifest.xml`)
estava na própria `MainActivity` (`singleTask`, o app inteiro) - partilhar trazia toda a app Bindnet para a
frente, ocupando a tarefa de quem partilhou. A folha de escolha (`ShareSheet.kt`, já um `ModalBottomSheet`)
abria dentro do ecrã principal (`NodeScreen`), e ao enviar (`sendShared()`) só fechava a folha e abria a aba
"Ficheiros" do próprio Bindnet - nunca devolvia o ecrã a quem partilhou.

**Correção:** novo `ShareTargetActivity` (`app/src/main/kotlin/com/bindnet/node/ShareTargetActivity.kt`), só
para isto, com o mesmo padrão já usado por `ConsentActivity`/`SwitchActivity`/`DebugAskActivity` (tarefa
própria: `taskAffinity=""`, `excludeFromRecents`, tema translúcido) - o intent-filter de partilha saiu da
`MainActivity` e passou para aqui. Mostra só a `ShareSheet` já existente (reutilizada sem alterações - nada do
fluxo de partilha em si mudou, como pedido) e fecha-se sozinha (`finish()`) assim que a folha fecha
(`model.share(null)`, seja por enviar ou cancelar), devolvendo o ecrã a quem partilhou. `IncomingIntents.kt`
perdeu o ramo `ACTION_SEND`/`ACTION_SEND_MULTIPLE` (já não chega à `MainActivity`) e ganhou `sharedFrom(intent)`
pública, a mesma conversão que já havia, só exposta para o novo ecrã a usar.

**Testado:** `./gradlew :core:test :app:lintDebug :app:assembleDebug` - BUILD SUCCESSFUL, sem avisos novos.
**Por experimentar num aparelho real** (só aí se vê de facto a app de origem reaparecer) - não instalei nem
abri nada num telemóvel ligado, por regra do `AGENTS.md` deste serviço.

**Compatibilidade:** só roteamento de intent e UI dentro do aparelho - não toca em `core/`, em
`/api/mesh/pairing/*`, na porta 8532, nem no formato do QR. `MIN_COMPATIBLE` mantido, sem impacto no protocolo
entre nós.

## Regressão nos scripts de build após a poupança de memória (2026-12-31, corrigido) + regra para todos os agentes

Depois do refactor que separou o agente Rust embutido em `internal/remote/binaries/` (ver secção acima), **quatro
sítios** ainda apontavam para o caminho antigo `internal/remote/bin`, não para o novo `internal/remote/binaries/bin`:
`kaxf.yml` (linha da âncora `&remote-agent`, usada tanto pelo alvo `desktop` como pelo `native`),
`scripts/windows-payload.ps1` (cópia do `.exe` do agente), e `scripts/native-payload.sh`/`windows-payload.sh`/
`darwin-payload.sh` (todos com o mesmo `docker build --output internal/remote/bin`). Sobrava também um ficheiro
`internal/remote/binaries_windows.go` esquecido do refactor, a declarar a mesma `binaries` que o novo pacote
`internal/remote/binaries` já importa - dois "binaries" diferentes com o mesmo nome, erro de compilação
("binaries already declared"). Os dois problemas juntos impediram o build do `bindnet-desktop` (local e no
Windows "Daniel Financas") depois da poupança de memória, e pararam a pilha Docker local a meio de uma
reinstalação. Corrigidos: os quatro caminhos apontam agora para `internal/remote/binaries/bin`, e
`binaries_windows.go` foi removido. Commits: `45818e9`/`fcaa87c` (bindnet-desktop), `321f90e` (principal,
`kaxf.yml` + ponteiro).

**Importante, confirmado nesta investigação:** não há dois sistemas de build paralelos - os quatro scripts
(`*-payload.sh`/`.ps1`) **são** parte do pipeline do `kaxf.yml`, chamados por ele (`prepare_os.windows` do alvo
`native`, e os alvos avulsos `native-payload`/`windows-payload`/`darwin-payload`, cada um só `kaxf bin build
<nome>`). O alvo `desktop` (o programa de bandeja) e o alvo `native` (Bindnet completo sem Docker) partilham a
mesma âncora YAML `&remote-agent` para compilar o agente Rust - um só sítio, já corrigido.

**Regra para todos os agentes e sessões (Linux, Windows ou macOS), a partir de agora:** compilar e instalar
qualquer binário do Bindnet **sempre por `kaxf`** (`kaxf bin build|install|installer <alvo>`), nunca por
`go build`/`cargo build`/`docker build` soltos nem por um script copiado à mão - é a única fonte de verdade dos
caminhos e dos alvos, e foi precisamente dois sítios por fora do `kaxf.yml` ficarem por atualizar que causou esta
regressão. Antes de dar uma instalação por concluída, confirmar que o `kaxf` usado é a mesma versão em todas as
máquinas (`kaxf --version`; aqui, `1.17.0`) - uma versão diferente pode interpretar `kaxf.yml` de outro jeito.

## Pedido do utilizador (2026-12-31, por implementar): visor remoto - projetar, som e barra flutuante

Registado sem implementar ainda (cota semanal perto do limite que o utilizador pediu para parar). Tudo relativo
ao "Ver ecrã"/"Projetar" do controlo remoto (`bindnet-remote` + barra flutuante `viewer.html` + tray do
computador de origem):

1. **Alternar para "modo projetar" na própria aba "Ver ecrã"**: hoje a barra superior tem "Interagir",
   "Controlar", "Som", "Monitor extra", "Ecrã inteiro" - falta uma opção ali para ligar o projetar sem ter de
   passar por outro caminho.
2. **Estética dos botões da barra superior**: mais modernos/elegantes, com ícones, ligeiramente maiores quando
   visíveis/ativos, e outros retoques (a barra flutuante já teve uma passada de estética em `edc9030` - isto é
   mais um passo, nos botões de cima da janela "Ver ecrã" em si, que parecem ser outro componente).
3. **Som ativo por padrão** (hoje parece vir desligado e a pessoa tem de ligar).
4. **Projetar já vem com o som ativado**, e enquanto estiver a projetar, o tray-icon do computador de **origem**
   (quem está a ser projetado, não quem vê) ganha ações próprias:
   - 4.1 Encerrar a projeção
   - 4.2 Cortar o som
   - 4.3 Avaliar que outras ações fazem sentido nesse modo (o pedido deixou em aberto; decidir ao desenhar)
5. **Revisão do "safe-guard" de um só ecrã**: hoje há uma proteção que impede projetar para a própria pessoa
   quando só há um ecrã (ver AGENTS.md/SoT do porquê). Com o "4.1 Encerrar projeção" a dar à pessoa controlo
   direto para parar, o utilizador pede para permitir projetar para si mesmo mesmo com um só ecrã - e, se a
   ligação cair (em vez de um encerrar explícito), mostrar um popup com contagem decrescente de 5 minutos e um
   botão "Encerrar agora"; sem reencontrar a ligação nem clique em 5 minutos, a projeção encerra sozinha. **Isto
   muda uma proteção de segurança existente** (SoT "Segurança máxima em todos os canais" e o próprio
   "two biggest challenges" do `bindnet-remote/AGENTS.md") - confirmar bem o desenho antes de tocar, e medir
   latência/qualidade antes e depois como manda o AGENTS.md desse serviço.

Nenhum destes cinco pontos tem desenho fechado ainda; é só o registo do pedido, para retomar na próxima sessão.

**Feito nesta sessão, dos cinco:** o 2 (ícones e destaque nos botões) e o 3 (som ligado por padrão) - commit
`e999a58` (bindnet-remote), `34f22c1` (principal). Também o 4.1 (encerrar a projeção pelo tray do computador de
origem) - reaproveitado o acordo "ecrã externo" já existente (`internal/bindnet/sessions.go`'s `DisplayAction`,
ação "end"), com um novo submenu "A projetar para" em `internal/tray/display.go`, filtrando pelos mesmos
critérios do `controllable()` já usado para o controlo remoto (`State == "active" && Mode != "receive"`); testado
nas três plataformas (`go vet` Linux/Windows/Darwin, `go test ./...`). **4.2 (cortar som) e 4.3 ficam por fazer**
- não há ainda uma ação para silenciar uma sessão de ecrã externo em curso, só para a encerrar. Commit `dff2c8a`
(bindnet-desktop). O ponto 1 continua por implementar; o 5 (um só ecrã) está feito e confirmado pelo utilizador.

## Bugs novos reportados pelo utilizador (2026-12-31, por investigar - cota semanal no limite)

1. **Gates de arrastar ficheiros/janelas não funcionam durante uma projeção**: do lado de origem (quem projeta)
   o gate ativa mas o ficheiro não sai para o destino; do lado que recebe a projeção, o gate ativa na margem
   errada - como se o ecrã projetado não estivesse "alugado" por outro computador (a lógica da margem não conta
   que aquele lado do ecrã já está ocupado pela projeção). Provavelmente em `bindnet-remote` (a lógica de gates
   em si) e/ou no lado que decide os limites do ecrã durante uma sessão de ecrã externo.
2. **Quem recebe uma projeção só consegue enviar ficheiros avulsos pelo gate, não pastas inteiras** - falta
   suportar arrastar uma pasta/diretório como as outras vias de envio já suportam.

**Início de investigação do ponto 2 (2026-12-31):** `services/bindnet-remote/src/clipboard/files/scan.rs`'s `scan()`
já percorre pastas de forma recursiva sem nenhum problema (`data.is_dir()`, `std::fs::read_dir`, profundidade e
limites já tratados) - o Rust em si **já suporta pastas**. Não encontrei nenhum filtro a excluir diretórios em
`hub/edgedrop/*.rs` nem em `dropzone/*.rs` (`label()` em `frame.rs` até já trata o caso de pasta, só para o
texto). Ou seja, o bug não está aqui: está provavelmente em como cada plataforma entrega a lista de caminhos
arrastados ao agente - o arrasto nativo do sistema operativo (GTK no Linux, WPF no Windows, ou o painel web) pode
estar a filtrar só para ficheiros antes de chegar a este código, ou a enumerar só o que o evento de arrasto expõe
como "ficheiro" (por exemplo, um `webkitGetAsEntry()`/`CF_HDROP` que não soma pastas). **Por confirmar em
`appwindow/windows/drag.rs`, no lado Linux (GTK) e em `internal/panel/static` do `bindnet-desktop`** - fica para a
próxima sessão, com mais cota disponível: tocar no caminho de arrasto sem perceber exatamente onde a lista se
forma arrisca piorar outra coisa.

Os pontos 1 (gates com a margem errada durante uma projeção) e o 2 continuam por implementar.

## Mais bugs reportados pelo utilizador (2026-12-31, por investigar - sessão a fechar por cota)

Com screenshot do painel "Ecrãs" (`/displays`):

1. **Não consegue controlar o "Homex"** depois de um novo emparelhamento - o cartão mostra "Homex - à espera do
   outro computador" mesmo com "Eu controlo Homex" escolhido no sentido do controle.
2. **Não consegue reposicionar os ecrãs na grelha** ("Arraste para onde está cada ecrã"): queria pôr o "Homex"
   entre o ecrã principal (`zootakuxy-pc1`) e o "Daniel Financas" (uma projeção HDMI local), e o arrasto não
   deixa.
3. **Falta um destaque visual diferente, na grelha de ecrãs, para o ecrã que está em projeção ativa** (ideia de
   UI, mais pequena que as outras duas).

O utilizador pediu para continuar sem parar até aos 90% de cota semanal (substituiu o limite de 87%). Feito
nesta continuação:

- **Ponto 3 (destaque da projeção ativa na grelha) - corrigido.** `GridCell.tsx`'s `slotStatus()` tratava
  qualquer sessão de ecrã externo pronta como "pronto a projetar" (tom `on`), igual ao que está só
  emparelhado e parado - sem distinguir de quem está mesmo a mandar imagem agora. Passa a olhar para
  `agent.nodes[id].links` e, se algum link tiver `carries` com `"image"`, mostra "a projetar agora" com tom
  `active`. Esse tom `active` tinha ainda a mesma cor de fundo que `on` em `looks` (bug a mais, "destaque sem
  destaque") - corrigido para `border-2 border-tone-blue bg-tone-blue/15`, igual à cor do ponto que já
  distinguia os dois tons. Sem mudança de protocolo (só lê campos já existentes).
- **Botão «Monitor extra» na barra do visor: não é decorativo.** Confirmado no código
  (`bindnet-remote/src/screen/viewer.html`): o clique já liga `extend=true`, pede ao backend
  (`ask()`→`VIEW`) e já fica com o destaque azul de "ativo" (igual a Controlar/Som). Falta confirmar com o
  utilizador, numa sessão com as duas máquinas aviadas, se o pedido chega a ativar mesmo o monitor extra do
  outro lado (pode estar a esbarrar no safe-guard de "só uma tela" referido no pedido anterior, item 5) -
  não removido nem alterado, por não ser código morto.
- **Pontos 1 (Homex não controlável) e 2 (reposicionar na grelha): início de investigação, não resolvidos.**
  Ponto 1: `docker logs bindnet-backend-1` mostra `canal pelo gateway com Homex: agente=true conhecido=true
  ligado=false ponte=false gateway=false direta=false aberta=false dados=false` - o Homex está emparelhado
  mas sem NENHUM canal aberto (nem ponte, nem gateway, nem direto). Isto não parece bug de código: parece que
  o próprio computador/processo do Homex não está acessível agora (desligado, programa fechado, ou sem
  caminho de rede). Por confirmar se o Homex está mesmo ligado e com o Bindnet aberto.
  Ponto 2: o arrasto (`GridCell.tsx`) e a troca de posições (`src/lib/displays/moves.ts`'s `swap()`) parecem
  corretos no código - arrastar um nó para cima de outro já ocupado troca os dois de posição (não há
  "inserir no meio" com uma célula vazia a abrir espaço: para pôr o Homex ao lado do computador principal é
  preciso arrastá-lo para cima do "Daniel Financas", que o empurra uma célula para lá). Não consegui testar
  ao vivo (o painel pede sessão da pessoa, que esta sessão não tem). Por confirmar se arrastar para cima do
  nó (não para uma célula vazia) já resolve, ou se há mesmo um bug a reproduzir com o DevTools aberto.
- **Relatório do co-dev sobre os gates e as pastas (2026-12-31), causas-raiz confirmadas sem implementar:**
  - **Gate com a margem errada / ficheiro não chega durante uma projeção**: `self.projected` (em
    `bindnet-remote/src/hub/mod.rs`, só mexido em `hub/screens/project.rs`) é completamente ignorado por
    tudo o que decide por onde os gates abrem (`hub/pilot/targets.rs`'s `borders()`/`neighbours()`,
    `hub/edgedrop/mod.rs`'s `drop_sides()`, `hub/appwindow/gate.rs`/`mirror.rs`). "Projetar num monitor" só
    troca o que aparece fisicamente nesse monitor (uma janela em ecrã inteiro); não mexe na grelha de
    KVM/controlo que os gates seguem - por isso a margem continua a tratar esse monitor como território
    normal (gate morto, ou a abrir para outro nó qualquer da grelha, nunca para quem está projetado). A
    confirmação de que um arrasto "atravessou" (`hub/edgedrop/out.rs`'s `carried_over()`) também depende só
    da grelha de KVM (`Pilot::target()`), que também não sabe nada da projeção. **Correção**: média-alta,
    pede desenho prévio - fazer `borders()`/`neighbours()`/`drop_sides()`/`window_sides()`/`mirror_sides()`
    consultarem `self.projected` para tratar o nó projetado como vizinho desse lado, e decidir se
    `carried_over()` precisa de um caminho de confirmação próprio para esse caso. Não implementado.
  - **Só ficheiros avulsos, não pastas, para quem recebe a projeção**: causa confirmada, concreta e
    diferente do que se pensava - não é um filtro de SO nem do painel Go. Uma projeção abre a mesma página
    "janela solta" (`screen/viewer/mod.rs`'s `open_projected`, via `screen/page/drop.html`), e
    `drop.html:37` **recusa deliberadamente** qualquer arrasto com uma pasta, com uma mensagem já pronta
    ("Pastas não se enviam por aqui"). O lado Rust (`screen/viewer/upload.rs`'s `receive`/`store`) só sabe
    receber um ficheiro plano por `POST /drop/<key>`, sem noção de caminho relativo. **Isto é independente**
    do `scan.rs`/`edgedrop`/`dropzone` já confirmados sem filtro (essa via serve o arrasto entre duas
    sessões lado a lado na grelha, não o arrastar-para-dentro-do-visor da projeção). Ao investigar a
    correção (não implementada ainda): o `name` de um ficheiro largado segue por `Event::Dropped` até ao
    "centro", que entrega ao nó do outro lado - não confirmei ainda **nesse** caminho (o que recria a
    estrutura de pastas na máquina de destino) se é só mais um campo opcional (sem quebra) ou se exige mudar
    a moldura do protocolo entre nós (então pede subir `MIN_COMPATIBLE`, por `AGENTS.md` do
    `bindnet-remote`, por tocar em `src/wire`/transferência de ficheiros, com o outro lado podendo ser um
    app Android mais antigo) - isto é maior do que um ficheiro de UI mais uma função Rust, e fica para a
    próxima sessão com mais tempo para seguir esse caminho até ao fim antes de mexer em código.

## Bug novo: reposicionar na grelha não reflete logo na navegação do rato (2026-12-31)

O utilizador reposicionou o "Homex" na grelha (ficou junto deste computador) e disse que a navegação do rato
entre ecrãs não acompanhou de imediato. Investiguei o caminho inteiro sem conseguir reproduzir nem confirmar
um bug concreto:

- `PUT /api/remote-control/nodes/{id}` (`bindnet-backend/internal/remotecontrol/layout.go`'s `SetLayout`) chama
  `s.update(...)`, que já termina com `s.wake()` (`service.go:179`) - não falta nenhuma chamada, ao contrário
  do que pensei a meio da investigação.
- `WaitAgentNodes` (`agent.go`) acorda logo com `s.changed`, recalcula `tagOf(...)` (que inclui as posições) e
  responde de imediato se mudou - não há um temporizador de 2s a atrasar por omissão (`agentRecheck` é só uma
  rede de segurança).
- O lado Go do `bindnet-desktop` (`internal/remote/agent.go`'s `Run`) já faz *long-poll* com o mesmo mecanismo,
  e `setNodes`/`setMachine` já chamam `a.wake()` para acordar o envio ao agente Rust por IPC.
- No agente Rust, `Hub::configure()` já atualiza `peer.node` com `peer.update(node)` e chama `self.arrange()`
  logo a seguir, que chama `self.pilot.arrange(&mut self.peers, ...)`.
- Em `Pilot::arrange()`, `announce()` só fica adiado (`later`) se já se estiver a controlar outro nó **e** os
  **lados** (`edges.sides`) não tiverem mudado - mas mesmo saltando `announce()`, a navegação real em
  `Pilot::travel()`/`leave_home()` chama `cells(peers)` **de novo, a cada movimento**, lendo sempre os dados
  mais recentes de `peers` - não parece haver cache a apontar para o nó errado.

**Não encontrei o bug no código lido.** Hipóteses por confirmar só com reprodução ao vivo (duas máquinas, uma
projeção ou grelha ativa, e os `eprintln!` de depuração já existentes - `pilot/mod.rs:111` imprime as bordas
sempre que mudam):
- Pode ser só a demora normal do *long-poll* (até ~1-2s, não "imediato" mas também não "nunca").
- Pode ser específico de quando o rato já está a controlar outro nó no momento da troca (`later=true`) e o
  "aviso" de bordas fica mesmo adiado até o rato voltar a casa - o que seria esperado, mas talvez não óbvio
  para quem está a testar.
- Pode ser algo fora deste caminho (captura ao nível do sistema - X11/GNOME/Windows - com posições de borda
  cacheadas lá, não aqui).

Fica para a próxima sessão com acesso às duas máquinas ao vivo.

## Decisão: Firewall do Windows não se abre em "Pública" para o controlo remoto (2026-12-31)

O Daniel (noutra máquina) teve o controlo remoto bloqueado em "Pública" e pediu que o instalador abrisse
automaticamente aí também. Confirmei no código (`bindnet-desktop/internal/winserver/setup/network.go`'s
`openFirewall()`) que a porta 8533 está **deliberadamente** limitada a `profile=domain` (as outras portas já
cobrem `profile=any`), com um comentário próprio a explicar que a pergunta do Windows não cobre essa rede -
parece ser mesmo uma escolha de segurança, para não aceitar automaticamente controlo remoto numa rede não
confiável. Perguntei ao utilizador: **decidiu manter como está** (não alargar a "Pública"). Para o Daniel, a
solução é manual: apagar as regras Block locais em `wf.msc` ou clicar "Permitir acesso" da próxima vez que o
Windows perguntar. Não implementado nenhum código para isto, por decisão explícita.

## Correção: arrastar uma pasta para a janela de projeção (2026-12-31)

Implementada, testada e commitada (bindnet-remote `e7125bf`, bindnet-desktop `50e4358`, raiz `fe9b815`
com ponteiros+docs). `drop.html` já não recusa pastas (percorre-as com `webkitGetAsEntry`, manda cada
ficheiro com `X-Relative-Path` novo); `upload.rs`/`hub/files.rs` sanitizam cada nível do caminho (sem
`..`, 12 níveis no máximo); `bindnet-desktop`'s `reserve(..., tree bool)` recria a estrutura só no
caminho de aceitar ficheiro (`Keep`), nunca em `Fetch`/colar da área de transferência, que ficam como
sempre. Sem campo novo na moldura (`FileNotice.name` continua `String`); aditivo nos dois sentidos.
`MIN_COMPATIBLE` mantido em `v1.0.1.0`. `cargo fmt/clippy/test` e `go build/vet/test` limpos.

## Correção: gate e navegação do rato passam a seguir o nó projetado (2026-12-31)

Implementada e testada (bindnet-remote `7e0f866`, raiz `027baf1` - **push bloqueado pelo classificador,
por decidir**). `Pilot` ganhou `projected: BTreeMap<Cell, String>` (célula → nó); `neighbours()`/
`borders()` consultam-no primeiro, em qualquer lado, e a projeção ganha sempre a um vizinho real de KVM
na mesma direção. A travessia real do rato (`leave_home()`, em `travel.rs`) também foi corrigida - sem
isso o gate mostrava-se no lado certo mas o cursor ia para o nó errado da grelha. `carried_over()` ficou
certo sozinho, por depender de `Pilot::target()` já corrigido na origem. Ficou de fora, por decisão
explícita (caso mais raro, pede ensaio ao vivo): cruzar diretamente de um nó remoto para outro através de
um monitor projetado "no meio", sem passar por "casa" - é o `travel()`'s caso `beyond`. Sem impacto no
protocolo entre nós (só lógica local de bordas); `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

## Desenho (sem implementar): "modo projetar" a partir da aba Ver ecrã (2026-12-31)

Confirmado: a inversão já existe como funcionalidade separada ("Estender", acordo `Display`), só não
está acessível de dentro da janela "Ver ecrã" (`viewer.html`) - exige voltar à grelha do painel. Pôr
um botão dentro de `viewer.html` pediria uma constante nova em `src/wire/frames.rs` (só local, nunca
sai para a rede, mas é o ficheiro mais sensível à compatibilidade e à latência do repositório) e
decidir o UX para quando não existir um acordo `Display` com esse nó - fica para sessão com tempo
dedicado e medição (`link/bench.rs`). Implementei em vez disso o passo seguro que o co-dev propôs:
uma dica (`title`) em "Ver ecrã" e "Estender" a explicar que são a mesma função ao contrário -
`bindnet-frontend` `7ce48cf`, sem impacto no protocolo entre nós, `MIN_COMPATIBLE` mantido.

## Correção: silenciar o som enviado durante a projeção, na bandeja (2026-12-31)

Implementada e testada (bindnet-desktop `d78666b`). Decisão: "silenciar o som deste computador"
significa mutar o que é **enviado** a quem vê a projeção (`Sound.Enabled`), nunca o volume local
(a pessoa continua a ouvir-se normalmente aqui) - reutiliza a API `/remote-control/sound` já
existente, sem campo nem rota nova. Ficou de fora, por decisão explícita: silenciar só o nó da
sessão clicada (em vez de todos os que recebem som agora) - exigiria um campo novo calculado pelo
`hub` Rust, com medição de latência/qualidade do som, como manda o AGENTS.md; o interruptor global
cobre o pedido central (mutar sem abrir painel) com código já testado. Sem impacto no protocolo
entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

## Rasto auditável: VPN (2026-12-31)

Terceiro e último item da lista "por fazer a seguir". DNS e hotspot já estavam cobertos ponta a
ponta (confirmado por investigação, nada a fazer). Só faltava o liga/desliga automático dos
contentores `vpn-egress`/`vpn-snx` por demanda (`internal/vpn/ondemand/service.go`'s `Ensure`,
`reaper.go`'s `Reap`) - nunca tinha registo. `trace.go` novo: `reportStart`/`reportStop`, canal
`vpn`, só a transição real de estado (nunca o ciclo de reconciliação do Steerer, que é uso normal,
já coberto por `hotspot`/`vpn_server_used`). `go build/vet/test` e `gofmt` limpos. Rasto interno
deste computador; `MIN_COMPATIBLE` mantido em `v1.0.1.0`. Fecha a lista de 2026-12-31.

## Investigação: ramo "security" do bindnet-android (2026-12-31)

O ramo `security` (com a correção do fornecedor BouncyCastle, `bf3e9ec`) diverge do `main` atual
há muito tempo - 368 ficheiros, +2085/-12220 linhas. A correção vive em `SystemCrypto.kt`, dentro
de `core/peer/sealed/`, um pacote inteiro que só existe nesse ramo, como parte da funcionalidade
"serviços pelo gateway cifrados até ao computador" - explicitamente marcada "por acabar" no
próprio commit anterior (`5c1f2b0`). Não há como isolar só a correção do BouncyCastle: fundir
exige primeiro terminar essa funcionalidade e reconciliá-la com o `main` atual. Decisão do
utilizador: deixar para mais tarde, não abrir sessão dedicada agora.

## Regressão causada por mim: autorização direta ao GNOME revogada (2026-12-31)

Ao correr `kaxf bin uninstall` sem indicar um alvo (para limpar um lançador duplicado), isso correu
a desinstalação completa no Linux, incluindo o alvo "native" - e `internal/installer/linux/payload.go`'s
`Uninstall` chama **sempre** `gnome.RevokeHomes(homes)`, não só com `--purge`, para todas as contas da
máquina. Isso apagou o ficheiro `gnome-direct-access` e a extensão do GNOME Shell, fazendo os portais
voltarem a perguntar sempre (o que a correção de 2026-12-28, `062477a`, tinha resolvido). Corrigido
relançando `kxf-setup` no binário instalado (`gnome.Offer`), que voltou a escrever o ficheiro e a
reinstalar a extensão - exige terminar e voltar a iniciar sessão para a extensão contar.

**Lição para o futuro: nunca correr `kaxf bin uninstall` sem indicar o alvo exato** - sem alvo, desinstala
tudo, incluindo o "native", que revoga esta autorização para todas as contas da máquina, mesmo que o
objetivo fosse só limpar um lançador de um alvo diferente.

## Investigação: controle assimétrico com Homex (2026-12-31, em curso)

Relatado pelo utilizador: o acordo zootakuxy-pc1 <-> Homex está "Bidirecional", mas na prática
só o Homex consegue controlar o zootakuxy-pc1; o contrário falha. Também suspeita de que o rato
não atravessa corretamente a grelha (zootakuxy-pc1 -> Homex -> HDMI-1 -> Daniel Financas).

Confirmado na base de dados daqui (`mesh_remote_control` para a parelha com Homex,
`pairing_id = d564b514-...`): `mode=both`, `enabled=true`, `side=right`, `near=true` - o acordo
em si está correto e simétrico; não é um bug de configuração.

Pedi ao agente Windows de casa ("Agente auxiliar Window Casa") para medir do lado do Homex (log
`agent.log`). Achado: entre 02:38 e 08:02 o Homex repetia "à espera de o sistema dar a permissão
para este computador ser controlado" - mensagem interna de `src/hub/pilot/notes.rs`, que só
aparece quando o PRÓPRIO nó ainda não deu ao sistema operativo a permissão para ser controlado
por outro (ver `arrange()` em `src/hub/mod.rs`: "uma pergunta do sistema de cada vez: a de
captar espera pela de ser controlado"). Ou seja, o problema não é do acordo nem do código de
direção (`is_mine_to_control`/`controls_me`), mas de uma permissão do sistema (Windows) pendente
do lado do Homex para aceitar ser controlado.

Às 08:02:48 os canais mudaram ("a configuração retirou um nó ou mudou-lhe a chave" - coincide
com a reinstalação do Bindnet feita aqui no zootakuxy-pc1 essa manhã, que troca a chave do
emparelhamento e obriga o Homex a voltar a apresentar-se); por instantes o rato passou para o
Homex, depois os canais voltaram a fechar.

**Por confirmar com o Daniel**: se há um pedido do Windows pendente no Homex para autorizar "ser
controlado" e se, ao aprová-lo, o controle e a travessia da grelha passam a funcionar nos dois
sentidos. Sem resposta ainda - investigação em curso.

## Fecho: controle assimétrico com Homex (2026-12-31)

Sem bug de travessia. Entre as 08:48 e as 08:50 o `agent.log` mostra o rato a passar sete vezes
para o Homex, sempre escolhido como vizinho mais próximo, e o Daniel confirmou que o ponteiro
mexeu normalmente no Homex. O bloqueio anterior coincidia com a permissão para ser controlado
ainda pendente do lado do Homex. O diagnóstico temporário da borda em `travel.rs` foi retirado;
ficou o registo das apresentações perdidas em `links.rs`.

Por confirmar: se o painel do Homex mostra o botão «Posicionar cada um dos ecrãs» para este
computador. Desde as 09:06 o Homex não voltava a apresentar-se (última leitura às 09:12).

Falha anterior, não corrigida aqui: `quic::rhythm::tests::a_full_network_keeps_a_short_queue`
(`p2p/`) falhava com 8,8 ms de fila; corrigido no mesmo dia (`075a1d4`) e a passar.

## Testes do utilizador (2026-12-31, depois de instalar o 31c)

**Confirmado a funcionar** (retirado dos pendentes):

- Projetar num computador com um só ecrã e sair da projeção.
- Copiar e colar **texto** entre os nós, em cadeia.

**Por experimentar, da mesma entrega:** o aviso com contagem de 5 minutos quando a ligação cai e a retoma
automática; sair pela bandeja da origem, pelo painel web e pelo painel nativo.

**Defeito 1: a captura de ecrã nem sempre chega aos outros.** Receber capturas vindas de fora funciona sempre
(projeção e «Ver ecrã»); o problema é a **saída**:

| Onde se captura | Ferramenta nativa do sistema | Ferramenta de terceiros (ex.: Flameshot) |
| --- | --- | --- |
| Projeção | chega aos outros | não chega |
| «Ver ecrã» | não chega | não chega |

Falta saber em que sistema foi cada caso. Ponto de partida: como a mudança da área de transferência é detetada
(`bindnet-remote`, `src/hub/clipboard/` e os vigias de cada sistema).

**Defeito 2: na projeção, teclas especiais não chegam à origem**, mesmo com o foco no monitor projetado: Print
Screen, Início e outras teclas ou combinações. O sistema do computador que mostra a projeção fica com elas.
Relacionado: o «Print Screen» da lista de correções de 2026-12-29.

**Defeitos 1 e 2 corrigidos no código (2026-12-31), por instalar e experimentar.** Experimentar: captura com a
ferramenta nativa e com o Flameshot, em projeção e em «Ver ecrã», nos dois sentidos; na projeção, Print Screen,
tecla Windows/Super e Alt+Tab (no GNOME, aceitar a pergunta dos atalhos), e sair com Esc 3 s e Alt+F4. Ver
«Teclas do sistema na projeção» em `docs/SoT/remote-control.md`.

**Aviso «A ligação caiu»** redesenhado ao centro (visor nativo e página); por ver em máquina real.

**Linux não atravessa para o Daniel Financas** (2026-12-31): na grelha gravada o Homex está em (1,0) e o Daniel em
(3,0), portanto a borda direita deste computador dá sempre no Homex; ao Daniel só se chega empurrando depois a borda
direita do Homex. O `HDMI-1` está gravado na mesma célula (1,0) do Homex (só conta com o monitor ligado). Para ir
direto, mudar o Daniel no painel (a esquerda está livre). Ao chegar ao Daniel, as 4 vezes desde as 12:36 o rato voltou
em menos de 1 s porque o Daniel entrou neste computador nesse instante: **causa por provar**, falta o `agent.log` do
Daniel às 13:17:26, 13:20:07, 13:20:13 e 13:20:51.

**Arrastar ficheiros pelo gate:** em 2026-12-31 às 11:03–11:04, cerca de um terço das faixas fechou sem apanhar o
arrasto e sem linha no registo. As linhas novas do registo dizem porquê; repetir com os dois agentes atualizados.

Também pendente: ligar dois Windows em redes diferentes, a testar com o «Endereço P2P».

## Registo: instalação das 12:32 no Daniel Financas veio do 31b (2026-12-31)

A pedido do agente Windows do Daniel Financas, confirmo por SHA-256: o `bindnet-native.exe`
instalado às 12:31:57 (`9B7495886E9F75DDCE8AF33505AEE431F9FD0FB973729F4C42087C1DB2A271BE`) é
byte a byte o `bindnet-native-v1.0.1.0-windows-amd64.exe` já em
`~/kaxf-apps/releases/bindnet/v1.0.1.0` (mesmo SHA-256, `.kxf.json` local). O instalador que o
gerou é o "31b": `bindnet-native-v1.0.1.0-windows-amd64-installer.exe` tem SHA-256
`C47A6392814164CA84F26114965E221E10BE19D6D9E772C41A73FB719070B18D` - exatamente o SHA-256 que o
Daniel Financas confirmou para o pacote "instalador-31b". O "31a" não corresponde a nenhum
ficheiro aqui gerado; não instalou do lado dele (sem processo nem log), consistente com não ser
este build. Checkout do `.kxf.json`: `11113908f6908eac`.

## Segunda ronda de testes do utilizador (2026-12-31, tarde)

**Funciona:** aviso de 5 minutos ao cair a ligação e saída manual; painel de parar e voltar a iniciar; desfazer o
espelho de janelas; proporção da janela espelhada; o «Daniel Financas» leva e traz o seu ecrã e o do Linux; som.

**Falha ou a melhorar:**

- Do Linux para o «Daniel Financas» não se atravessa: nem o rato passa (causa por provar; o Homex está na grelha
  entre os dois).
- Arrastar ficheiros pelo gate é instável: umas vezes resulta, outras não, com comportamentos estranhos.
- O aviso de queda da projeção é feio e fica em baixo: pô-lo ao centro, com letra maior e mais forte e desenho moderno.

**Adiado pelo utilizador:** a saída automática no fim dos 5 minutos.

**Por testar, ele vai informar:** silenciar o som da projeção pela bandeja; recuperação da captura no Windows quando a
placa gráfica reinicia; router Huawei num aparelho real; partilha a partir do Android; e os restantes pontos.

## Painel de testes na web (pedido a 2026-12-31; só registado, o utilizador inicia-o na próxima sessão)

Página no painel web (`bindnet-frontend` + `bindnet-backend`):

- Lista **todos** os pontos deste ficheiro, cada um com o estado; o estado é atualizado à medida que se implementa.
- Ao testar, o utilizador regista o resultado: **Funciona**, **Parcial** ou **Não funciona**.
- Parcial e Não funciona permitem descrever o problema em texto e anexar ficheiros por colar, arrastar e largar ou
  seletor de ficheiros.
- Gera um Markdown do estado para entregar ao coordenador.

Sugestões do coordenador, por confirmar com o utilizador: catálogo num ficheiro versionado; resultados e anexos em
ficheiros em `DATA_DIR/testboard/` (sem tabelas novas enquanto durar a migração para SQLite); só administrador;
desligado por omissão (`BINDNET_TESTBOARD=on`), por ser ferramenta interna.

## Saída do PostgreSQL: ponto de situação e o que ficou para depois (2026-12-31)

**Regra do utilizador:** a migração tem de melhorar; se degradar, mantém-se o PostgreSQL.

- Feito e desligado por omissão: `snx`, listas de bloqueio em ficheiro, configuração do hotspot em ficheiro e uma
  primeira versão do `bindnet-migrate` (só recupera o `snx`). **Não ligar o SQLite** antes de a migração estar completa.
- Por fazer: DNS (`dns.db` e instantâneo), restantes áreas do `backend` (cerca de 600 chamadas), retirada do CloverDB
  e do PostgreSQL, e a remoção opcional do cluster antigo no `bindnet-migrate`.
- **Adiado pelo utilizador:** melhorar a consulta DNS (sufixos sem alocar e um filtro de bits comum). No protótipo fica
  cerca de 3 vezes mais rápida, e serve igualmente com PostgreSQL.
- Antes de avançar: medir as escritas em simultâneo com carga real; nos ensaios antigos o SQLite era pior (3,2 contra
  0,76 ms com 4 escritores).

**macOS suspenso (2026-12-31, pedido do utilizador):** não há Mac para testar; os alvos `darwin-*` estão comentados em
`kaxf.yml`. O código continua no repositório.

## Travessia pelo gate: confirmação e pedido novo (2026-12-31)

**Confirmado pelo utilizador:** atravessar a barreira é fluido com a carga a sair do **Linux** (vazio, janelas ou
ficheiros). Com a carga a sair do **Windows** continua instável (correção do próprio utilizador ao que tinha dito).

**Por fazer:**

- Voltar pelo mesmo gate sem soltar o botão continua a levar o que se levava: hoje a origem perde o ícone do ficheiro ou
  larga a janela. Ida e volta as vezes que for, até soltar o botão.
- O gate mostra a direção: um efeito para sair e outro, claramente diferente, para voltar.

## Arrastar ficheiros pelo gate: evidência do teste com o 31g (2026-12-31)

Utilizador: as janelas passam sem grande problema; os ficheiros continuam difíceis, a partir do Windows e
quando o Linux os vai buscar; no Linux viu uma regressão ligeira e passageira.

- [ ] Homex: a faixa abre e está debaixo do ponteiro, mas o arrasto não lhe entra (falhou 15:25, 15:27:21, 15:31;
      entrou 15:26:55 e 15:27:13). Causa por provar.
- [ ] Homex: ao voltar com o ficheiro, «não foi possível começá-lo aqui» / «o clique injetado não chegou à
      janela própria» (15:26:57 e 15:27:00).
- [ ] Linux: «o rato não passou em 5 s» (15:26:19) e «o sítio mudou a meio: arrasto cancelado» (15:26:43);
      ver se é a regressão que se notou.
- [ ] Próximo instalador e Linux: levar a numeração das travessias no registo.

## Travessia pelo gate: rever tudo, em todas as combinações (2026-12-31)

Utilizador: rever para todos os sistemas, em todos os sentidos, iguais ou diferentes (OSa ↔ OSb), e todos os
tipos de ficheiro. Falhou com um `.db`; imagens e texto correm melhor. Janelas e ficheiros nem sempre voltam.

- [ ] Matriz auditada no código (sistemas × quem leva × ida/volta × carga) e posta no painel de testes.
- [ ] Qualquer tipo de ficheiro atravessa; cada recusa fica no registo com o motivo.
- [ ] Janelas e ficheiros voltam pela borda sem largar, nos dois sentidos.
- [ ] Efeito de retorno no Linux: confirmar depois de terminar e reiniciar a sessão do GNOME.

### Registo do Homex às 16:00–16:02 (31h)

- A faixa abre mas fecha ~1,8 s depois sem o arrasto lhe entrar, e o círculo continua visível: no vídeo, o
  ficheiro fica sobre ele e quem o recebe é o ícone do ambiente de trabalho.
- O clique que recomeça o arrasto cai no ambiente de trabalho (`SysListView32`), não na janela do Bindnet.
- Às 16:01 o ponteiro voltou a casa por «alguém mexe neste computador» (provável AnyDesk, por provar).

### Medição do SQLite (2026-12-31): pela regra, mantém-se o PostgreSQL

Consulta DNS 2 a 4 vezes mais rápida (vale também com PostgreSQL), mas as escritas em simultâneo pioram com
SQLite (4 escritores: 725 contra 5132 op/s; 32 escritores: p95 74,8 contra 3,14 ms).
**Decidido pelo utilizador (2026-12-31): manter o PostgreSQL.** A migração fica parada; o que já existe continua
desligado por omissão.
- [ ] Instalação limpa em Windows com o pacote reduzido (`initdb` e arranque).

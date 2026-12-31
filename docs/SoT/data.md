# Banco de dados e armazenamento (`postgres`, CloverDB embutida, volume de ficheiros, `migration`)

- **Postgres é o banco de dados principal** do stack. Hoje guarda a CA
  local e os certificados emitidos (`services/bindnet-backend/certificates.go`)
  e o mapeamento hostname → IP de loopback do `dns-provider`
  (`services/bindnet-worker/dns/db.go`); disponível para uso por futuras
  funcionalidades. Tanto `backend` quanto `dns-provider` acessam via
  `database/sql` + driver `pgx` puro — nunca via Prisma Client (que é
  Node-only). `postgres` tem **IP fixo** na rede `proxy`
  (`docker-compose.yml`, bloco `networks`) porque `dns-provider` roda
  em `network_mode: host` e não enxerga a DNS interna do Docker para
  resolvê-lo pelo nome do serviço.
- O schema do Postgres é criado/atualizado só pelo serviço
  `migration` (`services/bindnet-migration/`, Node.js + Prisma), que roda
  `prisma migrate deploy` uma vez no boot e encerra (`restart: "no"`).
  O `backend` só sobe depois dele terminar com sucesso
  (`depends_on: migration: condition: service_completed_successfully`
  no `docker-compose.yml`) — nunca cria/altera tabelas sozinho.
- A CloverDB é aberta por `internal/platform/leanclover`, com o badger
  afinado (memtables de 8 MB em vez de 64 MB, cache de 8 MB). Os ficheiros no
  volume são os mesmos. Cada transação fica limitada a cerca de 14 mil
  registos, por isso apagar muitos faz-se por partes.
- **A CloverDB (embutida no `backend`, volume `clover_data` em `/clover`) guarda a trilha de auditoria do painel** (coleção
  `audit_log`) — eventos discretos de ações administrativas: `login`,
  `logout`, `config_changed` (hotspot/DNS), `certificate_issued`,
  `certificate_revoked`, `hotspot_started`, `hotspot_stopped`,
  `dns_applied`. **Não** persiste logs de containers — isso continua
  sendo só streaming ao vivo via `worker` (`LogsPanel.tsx`,
  `worker.streamLogs`). Falha ao gravar auditoria nunca derruba a ação
  principal do usuário (só loga o erro). A CloverDB também guarda o **trace
  bruto de consumo do hotspot** (coleção `hotspot_credit_debits`,
  `services/bindnet-backend/hotspot_credit_trace.go`) — uma linha por ciclo de
  reconciliação (a cada 15s) com o tráfego do dispositivo naquele
  ciclo, gravada pra **todo dispositivo conectado**, com ou sem crédito
  habilitado (só quando habilitado é que o mesmo valor também desconta
  `hotspot_device_credit.balance_bytes`, ver `reconcileDeviceCredit`)
  — é esse trace que alimenta o detalhe de consumo ao clicar numa
  sessão (`GET .../sessions/{id}/consumption`). É o item de maior
  volume da conta corrente, por isso não mora no Postgres: expira
  sozinho via índice TTL em `createdAt`, com a retenção controlada por
  `HOTSPOT_CREDIT_TRACE_RETENTION_DAYS` (padrão 180 dias/6 meses).
- **Postgres consolida o consumo por sessão de conexão**
  (`hotspot_device_sessions`, `services/bindnet-backend/hotspot_sessions.go`)
  em vez de guardar um trace por ciclo de reconciliação: uma sessão
  nasce quando o MAC aparece na lista de clientes ao vivo do hotspot e
  fecha (`ended_at`) quando some dela (ou quando o hotspot para). A
  cada ciclo de reconciliação, o tráfego real do dispositivo
  (`deltaDown+deltaUp`, o mesmo delta de `recordDeviceUsage`)
  incrementa `total_bytes` da sessão aberta daquele MAC — **sempre**,
  independente de o dispositivo ter crédito habilitado (débito de
  saldo é uma consequência separada, só para quem tem crédito, ver
  `reconcileDeviceCredit`). Isso mantém o total consolidado disponível
  mesmo depois do TTL apagar o trace bruto de débito de crédito no
  CloverDB, servindo de conferência posterior.
- **A conta corrente de crédito é uma única lista, toda em Postgres**
  (`GET /api/hotspot/devices/{mac}/credit/history`,
  `services/bindnet-backend/hotspot_credit_history.go`; aba "Movimentações" no
  detalhe do dispositivo): mescla recarga manual/automática/resgate de
  voucher (`hotspot_device_credit_history`, sem TTL — eventos raros,
  ligados a ação humana ou dinheiro) com **toda sessão** de conexão
  (`hotspot_device_sessions`, ativa ou encerrada, com ou sem consumo
  ainda) como linha de débito `session_active`/`session_closed`. Essa
  lista nunca consulta a CloverDB diretamente — só ao clicar numa linha de
  sessão específica é que `GET .../sessions/{id}/consumption` busca lá
  o trace bruto daquela janela de tempo (`started_at`–`ended_at`), que
  pode já ter sido apagado pela retenção (a CloverDB não tem TTL: o `backend` limpa o que passou de `HOTSPOT_CREDIT_TRACE_RETENTION_DAYS` ao arrancar e de 6 em 6 h; sem índices, as consultas por MAC percorrem a coleção). A UI permite filtrar por tipo (crédito/
  débito ou o `entryType` específico).
- **Ficheiros em disco, sem MinIO:** os ficheiros partilhados e as cópias de segurança locais ficam no volume Docker `blob_data` (`/blobs` no `backend`, pacote `internal/blobstore`).
- **VPN:** `vpn_settings` (linha única) e `hotspot_device_vpn` (política por MAC)
  vivem no Postgres e entram nas cópias de segurança. Os perfis `.ovpn` e o
  catálogo de servidores ficam no volume `vpn_egress_data` do `vpn-egress`, que
  **não** entra nas cópias de segurança (ver [vpn.md](vpn.md)).
- **Rede interna (SNX):** `snx_settings` e `snx_access` (quem tem acesso) vivem no
  Postgres. O gateway e as credenciais ficam no volume `vpn_snx_data`, fora das
  cópias de segurança.
- **Base embutida (em transição, desligada por omissão):** o `backend` pode guardar
  áreas inteiras em SQLite (sem cgo), no ficheiro `bindnet.db` da sua pasta privada
  (`DATA_DIR`; em Docker, o volume `admin_data`). Hoje só a área `snx` (`snx_settings`,
  `snx_access`) está convertida. `BINDNET_EMBEDDED_STORE=on` importa-a uma vez, confirma
  linha a linha antes de fechar a transação e nunca escreve no PostgreSQL; `return`
  devolve-a, também confirmada. Passar de `on` a `off` sem `return` é recusado. As cópias
  `.bnbk` têm o mesmo formato nos dois casos e leem cada base num instante fixo, sem parar
  as escritas. Uma base escrita por uma versão mais nova é recusada.
- **Listas de bloqueio em ficheiro (com a base embutida ligada):** as categorias com lista
  pública (`source_urls`) deixam de se gravar na base e passam a um ficheiro por categoria
  (`<categoria>.bnbl`) no volume `dns_blocklists` (`BINDNET_BLOCKLIST_DIR`), que o `backend`
  escreve e o `dns-provider` só lê. O sal é sorteado uma vez por pasta (ficheiro `salt`) e é o mesmo em todos, para o DNS calcular um só
  hash por nome. Formato: `BNBL\x02`, sal de 16 bytes, bits do índice,
  número de entradas, índice de baldes e 4 bytes por domínio (do SipHash-1-3, com o sal por chave, do
  domínio), trocado por `rename`. É reconstruível: não entra nas cópias de segurança. As
  categorias manuais e semeadas ficam na base. Um ficheiro danificado conta como lista em
  falta: o `backend` volta a descarregá-la e o `dns-provider` mantém a que tinha (ou usa a
  base). O `dns-provider` nunca troca uma lista lida de ficheiro por uma base vazia. Ao
  desligar, os ficheiros ficam e cada um só se apaga depois de a lista da categoria estar
  gravada na base. Só há ficheiros com `BINDNET_BLOCKLIST_DIR` declarada e com escrita; sem
  isso as listas ficam na base e o arranque segue. **O `backend` e o `dns-provider` recriam-se
  sempre juntos**: um `dns-provider` sem o volume continuaria a ler a base, que deixa de se
  atualizar. Limite: um `dns-provider` que **arranque** com o ficheiro de uma categoria
  danificado ou em falta, e sem os domínios dela na base, fica sem essa categoria até haver
  nova descarga (sem internet, até ela voltar).
- **Avisos com o painel fechado:** `push_config` (chave VAPID) e `push_subscriptions` (browsers inscritos,
  ligados a uma sessão do painel) vivem no Postgres e ficam fora das cópias de segurança.
- **Meios de cada sessão:** `mesh_session_media`; a coluna `p2p_seeded` marca as linhas a que a internet direta
  já foi juntada (migração `20261228000000_mesh_media_p2p`), para correr de novo não a voltar a ligar a quem a
  desligou. Uma cópia de segurança anterior, ao ser reposta, não a ganha. O servidor STUN é
  `panel_config.remote_control_stun`.
- **Não há Redis.** O `dns-provider` guarda em memória o mapa hostname → offset
  de loopback (carregado do Postgres em cada arranque) e as respostas do DNS
  público. O volume `redis_data` de instalações antigas fica sem uso.
- Nenhum dos serviços de dados publica porta no host por padrão —
  ficam só na rede interna `proxy`, mesma postura de exposição mínima
  do resto do stack.

### Hotspot sem base

Com a base embutida ligada o `backend` publica em `hotspot_state` (que o `hotspot` só lê) o
`hotspot.conf`, trocado por `rename`, com a configuração e a senha do Wi-Fi (modo 0600): a
cada 2 s se mudou, e antes de cada arranque ou aplicação. O histórico de canais passa a um
ficheiro no volume `hotspot_history`, semeado uma vez com o que havia na base. Sem o ficheiro
publicado o `hotspot` espera, como esperava pela base. Ao voltar (`off` ou `return`) o
`backend` apaga o publicado e o `hotspot` apaga o seu histórico, para o voltar a semear da
base quando se religar; o que aprendeu em `on` não volta à base (só acelera a escolha do
canal). O `backend` e o `hotspot` recriam-se sempre juntos.

### Recuperar os dados noutro ambiente (`bindnet-migrate`)

Programa separado (`services/bindnet-backend/cmd/bindnet-migrate`, sem cgo) que liga a um
PostgreSQL do Bindnet, **só em leitura**, e cria um `bindnet.db` com a mesma importação que o
`backend` faz em `on`, conferida linha a linha e com verificação de integridade.

```
cd services/bindnet-backend
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bindnet-migrate ./cmd/bindnet-migrate
./bindnet-migrate --dsn-file ligacao.txt --out ./recuperado --dry-run
./bindnet-migrate --dsn-file ligacao.txt --out ./recuperado
```

A ligação vem de `--dsn-file` ou de `BINDNET_MIGRATE_DSN`, nunca da linha de comando. A pasta
e o ficheiro ficam só para quem corre o programa (no Windows, também SYSTEM e Administradores).
Não escreve por cima de um `bindnet.db` sem `--overwrite`. Para o usar, com o `backend`
parado, copie o ficheiro para a pasta de dados dele e arranque com `BINDNET_EMBEDDED_STORE=on`.

**Limite atual:** só traz as áreas já convertidas (hoje, `snx`). O relatório lista como
`DE FORA` cada tabela com dados que não passou; enquanto houver alguma, o PostgreSQL não se
pode dispensar.

**Remover o PostgreSQL legado (por fazer).** Será um passo à parte, nunca automático, que só
aceita correr sem nenhuma tabela de fora e depois de verificação sem erros: primeiro guarda um
dump e confere que se restaura, mostra o que vai apagar, exige confirmação escrita, avisa que
não se desfaz e, num PostgreSQL partilhado, só oferece apagar a base e o utilizador do Bindnet.

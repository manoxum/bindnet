# Base embutida em vez do PostgreSQL: medições e desenho (por acabar)

Recomendação: **SQLite sem cgo** (`modernc.org/sqlite`, já no `go.mod`). O utilizador tinha
reservas ao SQLite: **falta o sim dele**. A alternativa é a bbolt.

## Inventário

- `backend`: 429 instruções SQL completas em 163 ficheiros; 21 ficheiros com transações; 13 instruções com JOIN,
  69 com ON CONFLICT, 40 com RETURNING; 16 chaves estrangeiras; nenhum trigger nem função na base.
- `dns-provider`: 30 instruções em 14 ficheiros. Lê configuração, emparelhamentos (com chaves), rotas, túneis,
  planos e categorias; **escreve** identidade do nó, rotas, registo de consultas, offsets e importação do ambiente.
- `hotspot` (bash, `psql`): lê `hotspot_config`, `dns_config` e `hotspot_channel_history`, e escreve esta última.
- `worker`: não se liga à base (só tem as variáveis e «postgres» na lista de contentores).
- Instalação sem Docker (`bindnet-desktop/internal/native`): também leva PostgreSQL. Por analisar.

## Medido (dados inventados: 90 tabelas de 40 linhas e 40 mil registos)

Tempos em µs, p50/p95, com a máquina em carga 5 a 11: **servem para comparar ordens de grandeza, por repetir
com carga abaixo de 4** (o PostgreSQL correu no fim, com menos carga).

| | bbolt | Pebble | Badger | SQLite puro | SQLite cgo | PostgreSQL |
|---|---|---|---|---|---|---|
| ler por chave | 2/4 | 14/29 | 3/6 | 9/24 | 7/18 | 94/214 |
| gravar 1 linha (fsync) | 814/1108 | 1577/4282 | 460/1361 | 998/1562 | 991/1918 | 573/926 |
| gravar 500 registos | 2981/4061 | 1551/3512 | 1888/2809 | 14499/18640 | 12007/18154 | 3011/4475 |
| memória anónima em repouso, MB | 3,0 | 6,9 | 15,1 | 5,9 | 5,0 | 4,1 só o cliente |
| binário de ensaio, MB (vazio: 2,6) | 3,3 | 23,7 | 14,3 | 9,7 | 7,3 | 13,1 só o cliente |
| falhas em 40 `kill -9` | 0 | 0 | 0 | 0 | 0 | não ensaiado |

- Contentor sem o registo DNS na base: bbolt 5,0 a 5,2 MB; SQLite puro 5,9 a 6,1 MB. PostgreSQL de ensaio 38 MB; o
  instalado 40 MB. O ficheiro mapeado da bbolt conta como memória, mas o sistema pode recuperá-la.
- `kill -9` não simula falta de corrente. Alguns cortes caíram antes da primeira confirmação e não contam.
- O SQLite aceita 295 das 429 instruções do `backend` sem mudança e 365 (85 %) sem os `::tipo`; faltam rever 64.
  Isto prova a sintaxe, não o resultado. Numa base chave/valor reescrevem-se as 429.
- Binário do `backend`: 32,8 para 38,3 MB (o `pgx` só sai no fim).
- Manutenção (commits em 6 meses, até 100): bbolt 85, Pebble 19, Badger 17, mattn 100; CloverDB parada (0).
- As opções instaladas (cache de 256 KB, `wal_autocheckpoint(128)`) deram p95 de 13,7 ms numa gravação, sob
  carga. **Por confirmar com calma**; se se mantiver, voltar ao intervalo normal (1000 páginas).

## Domínios de bloqueio (3 milhões)

Um ficheiro por categoria: sal aleatório, índice de baldes e 5 bytes por domínio (HMAC-SHA256 cortado), trocado por
`rename`. Medido: 16,4 MB para 3,0 milhões (hoje 699 MB na base), criado em 3,8 s, sem falsos positivos em 22 mil
consultas. Consulta 1,5/2,4 µs com o ficheiro em cache e 64/147 µs a frio: tem de ser lido ao arrancar. O DNS usa hoje
2,78 milhões. Um filtro pequeno em memória à frente do ficheiro pode poupar perto de 10 MB (estimado).
As categorias manuais ficam na base, porque a cópia de segurança precisa dos nomes.

## Desenho

- `internal/platform/embedded`: `store` (abertura, esquema), `rows` (cópia, verificação, JSON) e a escolha por área.
  Ficheiro `/data/bindnet.db` em `admin_data`, modo 0600, WAL com `synchronous=FULL`.
- `BINDNET_EMBEDDED_STORE`: `off` (padrão), `on` (importa uma vez, verifica linha a linha, não escreve no PostgreSQL)
  e `return` (devolve, verificado). `on` para `off` direto é recusado.
- Cópias: cada base é lida num instante fixo sem parar as escritas. Uma `.bnbk` antiga restaura-se na base nova.
  As linhas já passam em fluxo, mas o `Seal`/`Open` do `.bnbk` ainda junta tudo em memória: pede um formato novo,
  com cifra por blocos de biblioteca auditada, a acertar com o ramo `kxf-backup`.
- DNS e hotspot: volumes novos e separados, só de leitura para eles (`dns_state` com as chaves dos pares,
  `hotspot_state` sem segredos), ficheiros trocados por `rename`, última cópia válida mantida. As escritas do DNS vão
  por socket próprio, com fila. **Nunca montar `worker_ipc` neles**: dá acesso ao `worker`. Hoje nenhum dos dois monta
  volumes do `backend` (só `nginx_config` no DNS).
- Armadilhas: `now()` em vez de `CURRENT_TIMESTAMP`; datas em UTC; `COALESCE` de uma data volta como texto.

## Etapas (MB e tamanho estimados)

1. Área SNX: feita, desligada. 0 MB.
2. Domínios em ficheiro. 0 a 10 MB no DNS; risco médio (bloqueio).
3. Estado do DNS e do hotspot por ficheiros. Grande; risco alto (rede).
4. Restantes áreas, por grupos; CA, certificados e emparelhamentos por último. Grande; risco alto.
5. Auditoria e crédito da CloverDB para a mesma base. Cerca de 5 MB; risco médio.
6. Retirar `postgres`, `migration` e `pgx`, com o volume guardado. Cerca de 35 MB; só aqui se ganha o grosso.

Antes da CA: cópia `.bnbk` testada, comparação da impressão digital da CA nas duas bases e o sim do utilizador.

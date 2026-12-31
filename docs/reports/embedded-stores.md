# Bases embebidas contra o PostgreSQL: chave-valor e SQLite

Data: 2026-12-31. Só ensaio, em bases descartáveis: nada foi integrado no produto. Continuação de
`bindnet-persistence-evaluation.md`.

## Recomendação

**Fica o PostgreSQL** (regra: «tem de melhorar, senão fica o PostgreSQL»). Todas as candidatas leem muito mais
depressa, mas nenhuma melhora o conjunto:

- **Vários processos:** `backend`, `dns-provider` e `hotspot` são processos e contentores separados. bbolt, Badger e
  Pebble recusam um segundo processo enquanto o primeiro escreve, mesmo só para ler. Seria preciso um processo dono
  dos dados e uma interface para os outros, ou seja, voltar a fazer um servidor de base.
- **Escrita concorrente:** com 4 escritores, todas ficam em 2 a 4 vezes a latência do PostgreSQL.
- **Sem SQL:** ver «O que se perde».

O que ganham: leitura por chave 7 a 60 vezes mais rápida, sem servidor. A persistência não está no caminho crítico.

## Ensaio chave-valor

p50 / p95 em ms · operações por segundo. Medianas de 3 rondas, 0 falhas.

| Carga | PostgreSQL | SQLite | bbolt | bbolt `Batch` | Badger | Pebble |
| --- | --- | --- | --- | --- | --- | --- |
| 1 escritor | 0,55/0,73 · 1767 | 1,50/1,95 · 786 | 0,76/1,18 · 1191 | 1,88/2,38 · 506 | 0,45/0,58 · 2054 | 0,91/1,15 · 844 |
| 4 escritores | 0,75/1,15 · 4854 | 1,54/1,85 · 652 | 3,07/3,92 · 1224 | 1,92/2,67 · 1930 | 1,75/2,02 · 2240 | 1,63/2,11 · 2154 |
| 32 escritores | 1,87/3,38 · 13758 | 25,2/119 · 671 | 25,7/29,5 · 1225 | 2,69/3,27 · 11763 | 12,8/14,5 · 2471 | 1,74/3,05 · 16599 |
| 4 débitos (ler + 2 escritas) | 1,12/1,23 · 3659 | 1,56/2,22 · 606 | 3,10/4,36 · 1223 | 1,95/2,77 · 1909 | 1,73/2,98 · 2268 | 1,70/3,07 · 1886 |
| 4 no mesmo contador | 2,33/2,96 · 1693 | 1,54/1,80 · 676 | 3,05/3,30 · 1298 | 1,89/2,15 · 2083 | 0,45/7,54 · 2134 | 3,73/6,74 · 830 |
| Lote de 50 aparelhos | 8,5/15,5 · 116 | 3,17/17,9 · 129 | 0,79/1,04 · 1164 | 1,92/2,19 · 514 | 0,54/1,01 · 1707 | 1,02/1,83 · 616 |

Leitura (p50 / p95 em microssegundos, 100 mil registos):

| Leitura | PostgreSQL | SQLite | bbolt | Badger | Pebble |
| --- | --- | --- | --- | --- | --- |
| Por chave | 73 / 139 | 10,7 / 19 | 1,2 / 1,8 | 3,8 / 8,9 | 10,5 / 22 |
| Intervalo de 100 chaves | 133 / 215 | 92 / 191 | 2,8 / 3,8 | 84 / 118 | 30 / 42 |

Recursos (limite do serviço: 50 MB de memória, CPU abaixo de 5 % no pico):

| Medida | PostgreSQL | SQLite | bbolt | Badger | Pebble |
| --- | --- | --- | --- | --- | --- |
| Memória residente depois da carga (MB) | 14 (só o cliente) | 13 | 9 | 56 | 33 |
| Memória residente de pico (MB) | 17 + servidor | 15 | 28 | **95** | 45 |
| CPU do processo nas cargas de escrita (% de um núcleo) | 23 a 254 (só o cliente) | 10 a 19 | 13 a 19 | 15 a 50 | 6 a 22 |
| CPU parado (ms por segundo) | 0,06 | 0,03 | 0,04 | 4,8 | 1,7 |
| Disco depois do ensaio (MB ocupados) | 14 + 48 a 96 de WAL | 10 | 20 (ficheiro de 33) | 2 | 20 |
| Acréscimo ao binário (MB, sem símbolos) | 7,6 (cliente pgx) | 4,6 | 0,3 | 8,3 | 15,2 |

- Servidor PostgreSQL: memória anónima 3 MB e partilhada 23 a 25 MB; 10 a 11 s de CPU em cada ronda de 15 a 18 s.
- O pico de CPU de um segundo não foi amostrado; a percentagem é a média de cada carga, sob esforço máximo, e passa
  os 5 % em todas. Não representa o consumo com a carga real.

Processos e recuperação:

| | PostgreSQL | SQLite | bbolt | Badger | Pebble |
| --- | --- | --- | --- | --- | --- |
| Segundo processo com um a escrever | sim | sim | não | não | não |
| `kill -9` a meio, 3 vezes: confirmados perdidos | 0 | 0 | 0 | 0 | 0 |
| Contadores incoerentes depois de reabrir | 0 | 0 | 0 | 0 | 0 |
| Transações com leitura e escrita | sim | sim | sim (um escritor) | sim (repetir em conflito) | não |

No PostgreSQL matou-se o contentor do servidor. O bbolt aceita vários processos só de leitura quando ninguém escreve.
No Pebble, o débito e o contador dependem de trancas por chave feitas pela aplicação.

## Ensaio relacional anterior (mesmo dia): PostgreSQL contra SQLite

Esquema com tabelas e índice, uma instrução por escrita. p50 / p95 em ms · operações por segundo.

| Carga | PostgreSQL | SQLite | SQLite agrupado (um escritor, até 64 por transação) |
| --- | --- | --- | --- |
| 1 escritor | 0,50/0,69 · 1915 | 0,92/1,51 · 1089 | 0,92/1,60 · 1092 |
| 4 escritores | 0,74/0,89 · 5132 | 0,94/1,97 · 725 | 1,85/3,55 · 1984 |
| 4 débitos | 1,11/1,19 · 3855 | 0,94/1,90 · 884 | 2,29/4,12 · 1537 |
| 32 escritores | 1,21/3,14 · 18078 | 15,7/74,8 · 1019 | 3,34/19,2 · 4496 |
| 4 no mesmo contador | 1,78/3,47 · 1917 | 0,87/1,34 · 1038 | 1,65/2,84 · 2370 |
| Lote de 50 aparelhos | 3,94/6,13 · 264 | 1,57/5,72 · 380 | 1,48/3,47 · 578 |

Os dois ensaios não se comparam linha a linha: no chave-valor o PostgreSQL e o SQLite fazem um `SELECT` e um
`INSERT ... ON CONFLICT` por chave (no lote são 100 instruções).

## O que se perde sem SQL

O `backend` tem centenas de chamadas à base (ordem das 600), 104 modelos Prisma e 123 migrações.

- **Junções e agregações** (`JOIN`, `GROUP BY`, somas por período): passam a ciclos no código ou a dados duplicados.
- **Restrições:** chaves estrangeiras (19 `REFERENCES` nas migrações), índices únicos (16), valores por omissão e
  verificações deixam de ser garantidos pela base; cada um passa a código dentro da transação.
- **Índices secundários** (44, além dos únicos): mantidos à mão em cada escrita.
- **`ON CONFLICT`, `RETURNING`, arrays e datas** (cerca de 100 `ON CONFLICT` no código): reescritos.
- **Migrações:** não há `ALTER TABLE` nem ferramenta; cada mudança de formato é um programa próprio, com versão.
- **Ferramentas:** sem consola de consulta, `pg_dump` ou Prisma; refazer cópias, reposição e ferramenta de migração.
- Na prática é reescrever a camada de dados dos três serviços e os 48 testes com base.

## Condições, para repetir

- Computador de desenvolvimento, Linux, disco NVMe com ext4 (95 % cheio), Go 1.26.2, sem cgo. Carga do sistema 1 a 3.
- Durabilidade: `fsync` em cada confirmação. PostgreSQL 16 `alpine` por omissão (`fsync`, `synchronous_commit`), com
  `shared_buffers=32MB` e `jit=off`, volume em disco, ligado pelo IP do contentor (rede `bridge`).
- SQLite `modernc` 1.53: WAL, `synchronous=FULL`, `_txlock=immediate`, 4 ligações, cache de 256 KB.
- bbolt 1.5.1 (`Batch` com espera de 1 ms). Badger 4.9.6: `SyncWrites`, memtable 8 MB, duas, caches de 4 MB.
  Pebble 2.1.7: `Sync`, memtable 4 MB, cache 4 MB.
- Registos de 64 bytes; carga inicial de 100 mil em lotes de 1000; 20 mil leituras por chave, 2 mil intervalos.
- Escritas por escritor: 600 (1), 400 (4), 100 (32); 200 lotes de 50.
- Um binário por motor (`-trimpath -ldflags="-s -w"`); o acréscimo é a diferença para o mesmo binário sem motor.
- Fontes do ensaio na pasta temporária da sessão (`scratchpad/kv`), que pode ser apagada.

## Fiabilidade dos números e o que não foi medido

- Houve duas séries de 3 rondas; a tabela é a segunda (a primeira ficou perto do início de uma compilação).
  As latências de SQLite, lote no PostgreSQL e Pebble variaram até 2 vezes (SQLite com 1 escritor: 786 aqui,
  962 na primeira). Diferenças abaixo de 2 vezes entre motores não são conclusivas.
- Não medidos: corte de corrente (só morte do processo), Windows, bases grandes (mais de 100 mil registos),
  compactação prolongada, escrita com vários processos ao mesmo tempo, carga real do Bindnet, pico de CPU por
  segundo, LMDB (precisa de cgo).

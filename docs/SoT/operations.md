# Operação do Bindnet

O Bindnet controla recursos físicos da máquina. Subir, parar, reiniciar ou
recriar o Compose pode interromper conectividade, o hotspot e a resolução DNS
para utilizadores ativos. Não execute essas ações sem autorização explícita do
operador.

O ponto de entrada operacional para imagens é `bin/promote`; consulte
[bin/SoT/promote.md](../../bin/SoT/promote.md) para o contrato de build,
publicação e promoção. A topologia Compose e as configurações de ambiente são
definidas no repositório raiz.

Antes de testar alterações de rede ou hotspot, prefira validação estática,
testes unitários e revisão de configuração. Teste no host real apenas com
consentimento explícito e janela de manutenção.

## Launcher de desenvolvimento

`make install-dev` instala um atalho por utilizador Linux em
`~/.local/share/applications/bindnet-dev.desktop`, um ícone do Bindnet e
`~/.local/bin/bindnet-dev`, ligado ao checkout atual. Não precisa de sudo
e não inicia serviços. Reinstalar atualiza o mesmo atalho, preservando dados
e ambientes. A localização do menu é a do host, mesmo em terminais de IDEs
que exportam caminhos XDG privados.

O atalho e `make start-dev` usam `scripts/desktop/launcher.py`. A tela nativa
Python/Tk aparece antes das verificações e mostra versão, progresso e os
registos desta execução. Valida Linux, ferramentas, acesso ao daemon Docker,
configuração Compose e credenciais de bootstrap. Não inicia o daemon nem
altera permissões do Docker. Ausência de ambiente impede o arranque e indica
como usar `scripts/gen-secrets.sh`; um arquivo existente nunca é sobrescrito.

Antes de qualquer build/arranque, o operador precisa clicar em **Iniciar
Bindnet**, após o aviso de possível interrupção de DNS/Wi-Fi e de reativação
do hotspot pela configuração persistida. Cancelar antes dessa confirmação
não altera serviços. Uma trava impede dois arranques simultâneos pelo launcher.

O launcher usa os manifests Compose existentes, projeto `bindnet` e
`.env.<current_stage>` definido em `promote.yml` (fallback `.env`), inclusive
para `BINDNET_ENV_FILE`, mantendo o mesmo ambiente que o worker utiliza.
Compila todas as imagens com os Dockerfiles normais e o cache do Docker;
uma falha de build impede o `up`. Só então cria as redes externas
`wnet`/`dbnet`, se ausentes, e executa `up --detach --no-build`.
Este fluxo usa diretamente o Compose para separar build e arranque;
Sem alvo, `make` executa `docker compose --env-file .env.main up --build -d`;
`make up` é equivalente. `bin/promote` continua sendo o entrypoint dos restantes
comandos operacionais do Makefile.
Não executa `down`, remove volumes, reescreve configurações do nginx de borda nem
modifica o DNS/CA do host por fora dos serviços existentes. `make dev` e
`make watch` conservam o fluxo de recarregamento de código do `promote.yml`.

Após o arranque, aguarda até 180 segundos pelo HTML Bindnet e a resposta de
autenticação da API em `https://admin.bindnet.local.com`, com validação TLS
normal e sem proxies HTTP do ambiente. Só depois abre essa URL no navegador
padrão por `xdg-open`. O domínio deve resolver localmente, o nginx de borda deve
ter o site/certificado configurado e a CA deve estar confiada. Falhas de
DNS/TLS apresentam instruções para aceder ao painel por IP/porta e concluir
essa configuração; não instalam certificados nem alteram `/etc/hosts`.

Uma falha mantém a tela e os detalhes disponíveis. Registos privados ficam
em `.harness/logs/launcher.log`, substituídos a cada execução; capturas de
`compose config` e `docker info` não são impressas. Fechar a tela após erro
não para serviços que já tenham iniciado. `make check-launcher` verifica
esses contratos com dependências simuladas, sem operar hardware.

## Monitor e notificações

- **Serviços → Monitor** (`services/bindnet-backend/internal/monitor`): alvos HTTP(S)
  ou TCP (`host:porta`) verificados a cada 30–3600 s (ciclo de 15 s). Em
  HTTP, qualquer resposta abaixo de 500 conta como «no ar» (um 401/404
  ainda prova que o serviço responde); redirecionamentos não são seguidos.
  O HTTPS confia nas raízes do sistema e na CA local. Um alvo passa a «em
  baixo» depois de duas falhas seguidas (ou logo na primeira verificação).
  Só as mudanças de estado ficam em `monitor_events` e são notificadas;
  a passagem inicial de «a verificar» para «no ar» não gera aviso.
  Migração `20261222196000_monitor_notify`.
- **Notificações** (`services/bindnet-backend/internal/notify`, `notify_config`):
  tópico ntfy (URL) e/ou bot do Telegram (token + chat ID), com botão de
  teste. Também enviam:
  - **dispositivo novo**: um MAC nunca visto entra no inventário da rede
    local. A primeira leitura de um inventário vazio não avisa, para
    não disparar uma rajada na instalação;
  - **consumo alto**: um dispositivo do hotspot passa o limite diário em
    MB (verificado a cada gravação por minuto, no máximo um aviso por
    dispositivo por dia, memória perdida ao reiniciar o backend).
- Um envio falhado só fica no log; nunca interrompe a verificação ou a
  amostragem que o pediu.

## Históricos para os gráficos do painel

Tabelas criadas pela migração `20261227230000_panel_history`, fora do ficheiro de
cópia: `hotspot_hourly_usage` (total por hora, 90 dias), `dns_query_buckets`
(contagens por 5 min, sem cliente nem domínio, 8 dias; só há dados com o registo de
consultas ligado), `monitor_check_buckets` (por alvo e 5 min, 8 dias) e
`backup_results` (uma linha por cópia, 90 dias). Rotas só de leitura, com sessão:
`/api/hotspot/usage/weekly`, `/api/dns/query-log/series`, `/api/monitor/history`,
`/api/backup/history`, `/api/http-log/series` e `/api/hotspot/clients/speed-history`.
Nada foi acrescentado ao caminho do tráfego nem do DNS.

## Centro de notificações do painel

- **Sino no cabeçalho** (`notify/feed.go`, tabela `panel_notifications`, migração
  `20261223230000`): lista os últimos 30 dias (máx. 500) e o total por ler;
  `GET /api/notifications`, `POST /api/notifications/read`, `DELETE /api/notifications`.
  O painel consulta de 4 em 4 s, mostra um aviso no ecrã para cada novidade e,
  com a permissão do browser (botão no sino), uma notificação do sistema quando a
  aba está em segundo plano. Clicar leva à página do evento.
- `notify.Publish(kind, título, mensagem, link, external)` regista no sino e, com
  `external`, envia também a ntfy/Telegram. `notify.Send` (monitor, consumo alto,
  cópias de segurança) passou a registar sempre no sino.
- Eventos: malha/emparelhamento (pedido recebido, ativo, terminado, serviços
  oferecidos/retirados, par sem resposta/de volta — externos), ficheiros (recebido
  numa caixa, descarregado por relay, ficheiro de um par à espera — só no sino, para
  não inundar o Telegram).

## Avisos com o painel fechado (Web Push)

Pacote `services/bindnet-backend/internal/notify/push`, migração
`20261227150000_web_push`. Cada evento guardado no sino segue também para os
browsers inscritos.

- **Liga-se em cada dispositivo**, em Monitor, com as categorias do sino (malha,
  emparelhamento, ficheiros, sistema; os ficheiros começam desligados). Exige
  contexto seguro (HTTPS com a CA confiada); sem ele, com as notificações
  bloqueadas ou, no iPhone, sem o painel no ecrã principal, a página diz porquê.
- **Passa pela internet**, pelo serviço de push do navegador (Google, Mozilla,
  Apple ou Microsoft), e a página di-lo antes de ligar. A mensagem vai cifrada
  (RFC 8291) e com tamanho fixo. Leva o número do evento, o tipo, a página a abrir
  e um **título geral escolhido em `push/public.go`**, nunca o do sino, que tem
  nomes de ficheiros e de aparelhos. Um evento novo sem título próprio ali sai como
  «Novidade…» da sua categoria.
- **Rotas** (sessão do painel): `GET /api/push`, `PUT /api/push/subscription`,
  `DELETE /api/push/subscriptions/{id}`, `POST /api/push/test`.
- **Uma inscrição por sessão, no máximo 10 por utilizador.** Sair do painel apaga-a;
  mudar a senha invalida todas; retirá-la da lista noutro dispositivo também. A
  sessão é conferida outra vez em cada envio. Um 404 ou 410 do serviço apaga-a, tal
  como 400 dias sem visita ao painel.
- **Quem gera o evento nunca espera**: fila de 64 eventos e 200 entregas, três envios
  ao mesmo tempo, 10 s por envio. Erros de rede, 429 e 5xx repetem-se até três vezes
  (30 s, 5 min, 30 min, ou o `Retry-After` se for maior). Um aviso vale 12 h; um
  pedido SSH, que expira, vale 1 min. Com a fila cheia o aviso fica só no sino. A fila
  está em memória: reiniciar o `backend` perde o que faltava entregar.
- As cópias de segurança não levam a chave nem as inscrições: depois de restaurar
  noutra máquina, volta-se a ligar em cada dispositivo.

## Cópias de segurança da configuração (`services/bindnet-backend/internal/backup`)

- **Sistema → Cópias de segurança.** Uma cópia é o conteúdo das tabelas de
  configuração, segredos e saldos (lista explícita em `backup/tables.go`,
  por ordem pai→filho): CA e certificados, DNS local, identidade e peers
  configurados da malha, `panel_config`, `dns_config`, hotspot (config,
  perfis, planos, regras, categorias, horários, vouchers, créditos e
  limites, mensagens), Pangolin, túneis/exposições/pareamentos,
  integrações, inventário da LAN, filtro global, notificações e monitor.
- As pastas partilhadas entre nós ficam fora da cópia, e as que uma cópia antiga traga não voltam: uma
  partilha revogada depois da cópia ficaria ativa outra vez. Depois de um restauro voltam a oferecer-se.
- **Fica de fora, de propósito:** tráfego, históricos, sessões, consultas
  DNS, eventos do monitor, consumo diário, simulações de rede, ligações
  IP→plano (republicadas a cada 15 s), ficheiros partilhados e a própria
  `backup_config`. Os domínios das categorias sincronizadas por URL também
  ficam de fora: voltam pelo sync, que o restauro força.
- **Formato `.bnbk`:** uma linha de cabeçalho JSON (sal, nonce, iterações)
  seguida do JSON comprimido com gzip e cifrado com AES-256-GCM. A chave
  vem de PBKDF2-SHA256 (600 000 iterações) sobre uma frase-passe de pelo
  menos 12 caracteres. O cabeçalho é autenticado. Inclui a versão do
  schema (última migração Prisma aplicada): uma cópia de um Bindnet mais
  novo é recusada.
- **Restauro:** numa transação única, faz `TRUNCATE` das tabelas da lista
  e insere com `json_populate_recordset`, só nas colunas que existem na
  cópia e na tabela (colunas novas ficam com o default), e acerta as
  sequências. Antes disso, guarda sempre uma cópia do estado atual no
  disco local (`antes-do-restauro-…`); se essa cópia falhar, não restaura.
  Exige o cabeçalho `X-Backup-Confirm: RESTAURAR` e fica no audit log.
  **Depois de restaurar, reinicie o backend**: a CA e outras
  configurações são carregadas no arranque. O painel avisa, mas não
  reinicia sozinho.
- **Cópias automáticas** (verificação a cada 5 min, intervalo de 1–720 h,
  retenção de 1–100 cópias por destino, registadas em `backup_runs`)
  usam a frase-passe guardada em `backup_config`. Destinos:
  - **Disco local**, pasta `bindnet-backups` do volume `blob_data`: protege de erros, não da
    perda do disco;
  - **WebDAV** (Nextcloud, ownCloud, NAS), por `PUT` com autenticação
    básica;
  - **Google Drive**, pelo fluxo OAuth de dispositivos com o scope
    `drive.file` (o único fluxo sem redirect para um domínio `.local`). O
    utilizador cria um cliente OAuth «TVs and Limited Input devices»,
    cola o client ID e o secret, e introduz o código mostrado em
    google.com/device. As cópias vão para a pasta «Bindnet». A app OAuth
    tem de estar publicada («In production»): em «Testing» os refresh
    tokens expiram em 7 dias. O scope `drive.file` não exige verificação
    do Google.
- **Cópias pelo KaxaFirme** (`backup/handover`, `apps/copies`): com a permissão dada em **Integrações** (ligada ao integrar, e
  desligável), o KaxaFirme cria sozinho uma regra diária e pede cada cópia ao Bindnet, que a cifra antes de a entregar.
  - As automáticas do Bindnet só ficam em espera depois de o KaxaFirme confirmar uma cópia guardada. Sem outra em 48 h (ou 24 h
    depois da próxima anunciada, no máximo 35 dias), voltam a contar e há aviso. Se estiverem desligadas, o aviso diz que
    ninguém as faz.
  - Sem frase-passe guardada, o Bindnet gera uma. O painel mostra-a até a pessoa confirmar que a guardou; sem ela não há restauro.
  - «Voltar atrás» lista também as cópias do KaxaFirme. O restauro começa sempre no painel do Bindnet.
  - Depois de um restauro, os tokens voltam aos da cópia: se o KaxaFirme deixar de responder, reintegre-o.
  - Uma integração feita antes desta versão fica sem a permissão até a ligar no cartão da aplicação.
- **Armazenamento local:** as cópias «neste servidor» e a cópia de segurança antes do restauro ficam em disco, no volume Docker `blob_data` (montado em `/blobs` no `backend`, pasta `bindnet-backups`). Não dependem de nenhum serviço externo.
- Uma falha num destino não impede os outros, fica em `last_error` e é
  notificada (ver «Monitor e notificações»). Migração
  `20261222198000_backups`. O location `/api/backup` do nginx do frontend
  aceita até 64 MB (restauro por ficheiro).

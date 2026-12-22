# Operação do Bindnet

O Bindnet controla recursos físicos da máquina. Subir, parar, reiniciar ou
recriar o Compose pode interromper conectividade, o hotspot e a resolução DNS
para utilizadores ativos. Não execute essas ações sem autorização explícita do
operador.

O ponto de entrada operacional para imagens é `bin/promote`; consulte
[bin/SoT/promote.md](../bin/SoT/promote.md) para o contrato de build,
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

- **Serviços → Monitor** (`services/backend/internal/monitor`): alvos HTTP(S)
  ou TCP (`host:porta`) verificados a cada 30–3600 s (ciclo de 15 s). Em
  HTTP, qualquer resposta abaixo de 500 conta como «no ar» (um 401/404
  ainda prova que o serviço responde); redirecionamentos não são seguidos.
  O HTTPS confia nas raízes do sistema e na CA local. Um alvo passa a «em
  baixo» depois de duas falhas seguidas (ou logo na primeira verificação).
  Só as mudanças de estado ficam em `monitor_events` e são notificadas;
  a passagem inicial de «a verificar» para «no ar» não gera aviso.
  Migração `20261222196000_monitor_notify`.
- **Notificações** (`services/backend/internal/notify`, `notify_config`):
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

## Cópias de segurança da configuração (`services/backend/internal/backup`)

- **Sistema → Cópias de segurança.** Uma cópia é o conteúdo das tabelas de
  configuração, segredos e saldos (lista explícita em `backup/tables.go`,
  por ordem pai→filho): CA e certificados, DNS local, identidade e peers
  configurados da malha, `panel_config`, `dns_config`, hotspot (config,
  perfis, planos, regras, categorias, horários, vouchers, créditos e
  limites, mensagens), Pangolin, túneis/exposições/pareamentos,
  integrações, inventário da LAN, filtro global, notificações e monitor.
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
  MinIO local (`antes-do-restauro-…`); se essa cópia falhar, não restaura.
  Exige o cabeçalho `X-Backup-Confirm: RESTAURAR` e fica no audit log.
  **Depois de restaurar, reinicie o backend**: a CA e outras
  configurações são carregadas no arranque. O painel avisa, mas não
  reinicia sozinho.
- **Cópias automáticas** (verificação a cada 5 min, intervalo de 1–720 h,
  retenção de 1–100 cópias por destino, registadas em `backup_runs`)
  usam a frase-passe guardada em `backup_config`. Destinos:
  - **MinIO local**, bucket `bindnet-backups`: protege de erros, não da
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
- **Limitação atual do MinIO do stack:** a imagem `quay.io/minio/aistor/minio`
  sem licença arranca em modo offline e recusa **todas** as operações S3
  (`AccessDenied ... No license is installed`). Enquanto não for instalada
  uma licença, ou trocada a imagem por um fork compatível (os outros
  projetos usam `pgsty/silo`), o destino «MinIO local», a cópia de
  segurança antes do restauro e a partilha de ficheiros falham. O cliente
  S3 (`internal/objstore`) foi validado contra `pgsty/silo` (bucket,
  PUT/GET/DELETE, credenciais erradas) com `OBJSTORE_TEST_ENDPOINT`.
- Uma falha num destino não impede os outros, fica em `last_error` e é
  notificada (ver «Monitor e notificações»). Migração
  `20261222198000_backups`. O location `/api/backup` do nginx do frontend
  aceita até 64 MB (restauro por ficheiro).

# Cópias do Bindnet feitas pelo KaxaFirme (por acabar)

Estado em 2026-12-27. Ramo `kxf-backup` em backend, migration e neste repositório. No KaxaFirme (KXF) o ramo existe
sem alterações. Nada disto está instalado. **A compilação e os testes não chegaram a ser confirmados**: começar por
`go build ./... && go vet ./... && go test ./internal/apps/... ./internal/backup/... ./internal/cert/... ./internal/notify/...`.

## Contrato

- `GET /api/integrations/v1/status`: `capabilities` inclui `backup` (o Bindnet sabe fazê-lo) e `permissions` inclui
  `backup` só se o token tiver essa permissão. `version` continua 2.
- `POST /api/integrations/v1/backup`: devolve o `.bnbk` cifrado, com `X-Backup-Id` e `X-Backup-Sha256`. 403 sem
  permissão, 409 ocupado, 429 acima de 6 por hora (os dois com `Retry-After`).
- `POST /api/integrations/v1/backup/{id}/result`: `{status: stored|failed, sha256, destinations, nextRunAt}`. Só uma cópia
  confirmada como `stored`, com a mesma soma, suspende o agendamento do Bindnet.
- Emparelhamento: o Bindnet envia também `permissions`. O KXF responde `{paired, backup: {state, key}}`; `key` tem o
  formato `kxfb_` + 43 caracteres. Um KXF antigo responde só `{paired}` e nada muda.
- No KXF: `GET /api/integrations/bindnet/backups` (`[{id, name, sizeBytes, createdAt}]`) e
  `GET /api/integrations/bindnet/backups/{id}/download` (com `X-Backup-Sha256`), com `Authorization: Bearer <key>`.

Prazo: 48 h depois da última cópia guardada, ou 24 h depois de `nextRunAt` se for mais tarde, com máximo de 35 dias.

## Escrito no Bindnet

- Migração `20261228100000_backup_handover`.
- Permissão de cópia separada por token; os antigos ficam sem ela até o dono a dar.
- Entrega, confirmação, suspensão e regresso do agendamento, com aviso (`backup/handover`).
- Frase-passe gerada quando falta, visível só até a pessoa confirmar que a guardou (`backup/settings/passphrase.go`).
- Lista e restauro a partir do KXF, com sessão e a confirmação existente (`apps/copies`, `backup/routes_restore.go`).

## Falta no Bindnet

1. Testes de `handover` e da frase-passe; ensaio da migração (duas vezes) e das rotas numa base descartável.
2. Painel: quem faz as cópias, última e resultado; aviso e confirmação da frase-passe; permissão no cartão da
   aplicação (enviar `backup: true` ao integrar) e nas chaves; cópias do KXF na janela «Voltar atrás».
   Sem o painel novo, integrar não pede a permissão de cópia.
3. Depois de restaurar, avisar que pode ser preciso reintegrar o KXF (os tokens voltam aos da cópia).
4. `docs/SoT/operations.md`, `docs/SoT/compatibility.md` e `CHANGELOG.md`. Avaliação feita: não toca no protocolo entre
   nós, por isso `MIN_COMPATIBLE` mantém-se.

## Falta no KXF (tudo)

1. Migração: tipo `BINDNET` em `TargetType` e, em `EdgeIntegration`, alvo, data de criação da regra, pausa, motivo e hash da
   chave. Uma versão anterior do KXF não lê alvos do tipo novo: voltar atrás exige apagar esse alvo ou repor a base.
2. Regra criada uma só vez, numa transação, ao emparelhar e numa verificação periódica: diária, 14 cópias, primeira cópia
   logo a seguir. Com a data de criação preenchida nunca se recria. Desligar pausa a regra; as cópias ficam.
3. O KXF não tem «armazenamento por omissão» e uma lista vazia significa **todos**, incluindo os de outros grupos. Escolher
   um só: o MinIO da instalação, senão o mais antigo do mesmo grupo. Sem nenhum, `state: no_storage` visível.
4. Executor: descarregar em fluxo, conferir soma e cabeçalho, comunicar o resultado. Teste da cópia só por soma e cabeçalho.
   Recusar o tipo `BINDNET` em todos os caminhos de restauro.
5. Rotas de leitura: rede privada, chave comparada pelo hash, só cópias da mesma CA (outra máquina da rede pode pedir o
   emparelhamento automático).
6. Interface, textos pt-PT e en-US, documentação e testes.

## Ficheiros partilhados e auditoria

Tamanhos nesta máquina: `blob_data` 244 kB, `clover_data` 153 MB. O KXF já copia volumes em `tar.gz`, com teste de
extração, mas pelo código lido **não cifra** o ficheiro. Proposta: oferecer regras desligadas, com esse aviso. Copiar o
`clover_data` com a base aberta não garante consistência.

# Cópias do Bindnet feitas pelo KaxaFirme

Estado em 2026-12-27: escrito, testado e no `main` dos dois projetos. **Por instalar** e por experimentar em produção.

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

## Verificado

- Migrações dos dois lados, duas vezes seguidas, em bases descartáveis.
- Entre os dois códigos reais, por HTTPS e com bases descartáveis: regra criada, cópia cifrada entregue, soma conferida, guardada,
  resultado comunicado, automáticas do Bindnet em espera, cópia lida de volta e aberta com a frase-passe.
- Baterias completas dos dois servidores; painéis compilados.

## Por verificar

- Com os dois instalados: emparelhar pelo painel, a fila de tarefas e a hora marcada, um armazenamento MinIO, e um restauro
  completo a partir do KaxaFirme.
- O painel novo do Bindnet não foi visto num navegador.
- Voltar a um KaxaFirme anterior exige apagar antes a regra do Bindnet: ele não conhece o tipo `BINDNET`.

## Ficheiros partilhados e auditoria

Tamanhos nesta máquina: `blob_data` 244 kB, `clover_data` 153 MB. O KXF já copia volumes em `tar.gz`, com teste de
extração, mas pelo código lido **não cifra** o ficheiro. Proposta: oferecer regras desligadas, com esse aviso. Copiar o
`clover_data` com a base aberta não garante consistência.

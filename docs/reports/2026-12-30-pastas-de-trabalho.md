# Pastas de trabalho extra (2026-12-30)

Leitura apenas: nada foi apagado, alterado ou enviado. Total: 91 pastas extra (`git worktree list`),
todas em `~/.claude/tmp/claude-1000/s/*/scratchpad/` (temporárias). "No main" = o ramo é ancestral de `main`
(`git merge-base --is-ancestor`), no repositório respetivo. "Por gravar" = ficheiros em `git status --porcelain`.

| Repositório | Pastas | Ramos fora do main | Por gravar |
|---|---|---|---|
| raiz (`bindnet`) | 10 | `database` | `final`: 4 ficheiros (ver abaixo) |
| android | 12 | `security` | 0 |
| backend | 14 | `database` | 0 |
| desktop | 10 | nenhum | 0 |
| frontend | 13 | nenhum | `phone-notices`: só `node_modules` por seguir (não versionado) |
| migration | 11 | nenhum | 0 |
| nginx | 2 | nenhum | 0 |
| remote | 11 | nenhum (`remote-base` é HEAD destacado) | 0 |
| worker | 5 | nenhum | 0 |
| gateway, vpn-egress, vpn-snx | 3 | nenhum | 0 |
| docker-host-config | 0 | nenhum | 0 |

Ramos com trabalho ainda fora do main:
- raiz `final`: `CHANGELOG.md`, `docs/SoT/compatibility.md`, `docs/SoT/mobile.md`, `docs/SoT/remote-control.md` (alterados por gravar).
- raiz `database` e backend `database`: `wip/base-embutida` (a decidir).
- android `security`: `wip/tunel-gateway` (a decidir).

Todos os restantes ramos de pastas de trabalho já estão no main.

Os ramos `kxf-backup`, `p2p`, `p2p-web`, `p2p-platforms`, `step1`, `ui-fix`, `ui-merge` e `ui-merge-nodes`
aparecem nas pastas e estão no main; podem ser retirados com a pasta, após confirmação.

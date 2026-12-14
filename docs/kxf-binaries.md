# Binários — KaxaFirme (KXF)

O manifesto canónico é `kaxf.yml`. `promote.yml` é uma ligação de compatibilidade
para os scripts antigos; editar sempre `kaxf.yml`. As definições de promoção,
ambientes, segredos e desenvolvimento foram preservadas.

The canonical manifest is `kaxf.yml`; `promote.yml` is a compatibility symlink.
All existing promotion, environment and development settings are preserved.

```sh
kaxf bin build '*' -p linux-amd64 -p windows-amd64
kaxf bin release '*'
kaxf bin publish '*' --platform linux-amd64,mac-arm64
kaxf bin installer '*' -p linux-amd64
kaxf bin install TARGET --build --reinstall
kaxf bin uninstall TARGET
kaxf bin clean '*'
```

`bin.release.repository: project` publica no repositório Git deste projeto;
sem a chave, o comportamento é igual. Para outro destino, usar `OWNER/REPO`.
Release uses this project's Git repository by default; set `OWNER/REPO` to override.
A release usa a tag `v<VERSION>` (sem duplicar `v`). Se faltar, é criada no commit
HEAD do projeto; num repositório de distribuição separado usa a branch padrão.

Os targets Go declaram `dir`, `main`, `platforms`, `ldflags` e `installer`.
Os serviços web/Node/contentores estão inventariados em `bin.services`; não são
executáveis nativos e exigem uma receita de empacotamento antes de entrar em
`bin.targets`. `command` é uma lista de argumentos sem shell, com `{output}`,
`{version}`, `{platform}`, `{os}` e `{arch}`. `prepare` contém listas de comandos
executados uma vez por target antes dos builds. `cgo: true` requer compilador C
para o destino. Dependências externas, assets e configurações de runtime têm
de estar disponíveis; gerar um binário não provisiona bases de dados ou serviços.

Go targets specify their entry point and supported platforms. Web, Node and
container services are inventoried separately and require native packaging.
Native dependencies, runtime assets and database provisioning remain prerequisites.

`installer.mode`: `application`, `service` ou `both`; `flexible: true` permite
escolher outro modo na instalação, `false` fixa-o. `service_args` configura os
argumentos do processo em serviço. Linux usa systemd de utilizador; macOS usa
LaunchAgents; Windows usa SCM (requer administrador), com um host de serviço KXF.
Os binários de serviço Windows ficam em Program Files/KXF, com a conta limitada
LocalService; aplicações Windows ficam em LOCALAPPDATA/Programs. Os atalhos
ficam no menu Iniciar. Em macOS usa ~/Applications e no Linux ~/.local/share.
Application launchers are installed for the current user. Service mode is per-user
on Linux/macOS and requires elevation on Windows. The generated installer accepts
`--mode`, `--reinstall`, `--uninstall` and `--help`; flexible mode prompts in a terminal.

Definir `KXF_URL` e `KXF_SIGN_TOKEN` no ambiente do comando, nunca no manifesto.
O produto em `bin.product` deve estar registado no KXF. Windows usa Authenticode;
Linux/macOS recebem assinatura destacada `.sig` (não substitui assinatura Apple).
Credentials stay in the command environment. All builds require KXF signing;
Linux/macOS detached signatures do not provide Apple notarization.

Artefactos: `dist/<VERSION>/<project>-<target>-<VERSION>-<os>-<arch>[.exe]`.
Só artefactos com recibos KXF são limpos, por target/plataforma. Builds com erro
preservam a versão anterior. Instaladores usam sufixo `-installer[.exe]`.
Only KXF-managed artifacts are cleaned; failed builds retain the previous version.

A estrutura completa e descritiva do manifesto, com todos os campos e os targets deste projeto, está no [guia do manifesto](kxf-manifest.md).
Full field reference and project-specific targets: [manifest guide](kxf-manifest.md).
